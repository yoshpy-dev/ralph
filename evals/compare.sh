# shellcheck shell=bash
# compare.sh — `outer-loop.sh compare`: have a model do the same small tasks
# with and without one passage of the rules, and compare the scores. Sourced by
# scripts/outer-loop.sh, whose functions it uses; not run on its own.
#
# The material is a directory such as evals/edge-case-rule/:
#   passage.json              {"file","text"}: the passage, and the file it is in
#   cases/<case>/prompt.md    a task that does not hint at the passage
#   cases/<case>/graders/<name>.md
#                             one rubric for one file that the task writes
#
# `claude plugin eval` does the runs. Each starts in an empty directory with
# none of the rules of this repository. The passage is given by the SessionStart
# hook of a plugin made here, which only the runs "with" load. The judge sees
# the rubric and the written file, and so not which of the two it reads.
#
# What the front matter of a material file may say is a short list of whole
# lines, not YAML, so that no other spelling gets a trace to the judge, a tool
# to the model, or a hook into the runs.
#
# A passage that did not arrive, or a run that failed, would look like "no
# difference", and that verdict is what allows a removal. So the result is
# checked against what was asked for, and anything else is "undecided".

# A run is judged by three votes, and this many runs go on at once. The cost
# limit is looked at before a run starts, so it can be passed by these.
JUDGE_VOTES=3
AT_ONCE=3

# front_matter <file> — print the lines between the two ---.
front_matter() {
  awk 'NR == 1 { if ($0 != "---") exit; next }
    $0 == "---" { closed = 1; exit }
    { print }
    END { exit !closed }' "$1"
}

# check_case <case directory> — stop when a case can do more than it may.
check_case() {
  local graders lines tool='(Read|Glob|Grep|Write|Edit)'
  [ -f "$1/prompt.md" ] || die "$1/prompt.md がありません"
  lines="$(front_matter "$1/prompt.md")" || die "$1/prompt.md の先頭に --- で囲んだ欄がありません"
  lines="$(grep -vE "^(max_turns: [0-9]+|timeout_seconds: [0-9]+|allowed_tools: \[$tool(, $tool)*\])$" <<<"$lines")" || lines=""
  [ -z "$lines" ] || die "$1/prompt.md に使えない行があります(使えるのは max_turns、timeout_seconds と、Read、Glob、Grep、Write、Edit だけの allowed_tools)
$lines"
  graders=("$1"/graders/*.md)
  [ "${#graders[@]}" -eq 1 ] && [ -f "${graders[0]}" ] || die "$1/graders/ の採点の基準は 1 つだけにしてください"
  lines="$(front_matter "${graders[0]}" |
    sed -E 's/^focus: \{ source: file, path: [A-Za-z0-9_][A-Za-z0-9._\/-]* \}$/focus/' | LC_ALL=C sort)" || lines=""
  [ "$lines" = $'focus\ntype: llm' ] ||
    die "${graders[0]} の欄は、type: llm と focus: { source: file, path: <書かれるファイル> } の 2 行だけにしてください。採点する側には、書かれたファイルだけを見せます"
}

# cases_of <material> — print the names of its cases, or stop when a file there
# is not one of those above.
cases_of() {
  local files name names
  [ -d "$1/cases" ] || die "$1/cases がありません"
  files="$(CDPATH='' cd -- "$1/cases" && find . ! -type d | sed 's|^\./||')"
  names="$(grep -vE '^[a-z0-9-]+/(prompt|graders/[a-z0-9-]+)\.md$' <<<"$files")" || names=""
  [ -z "$names" ] || die "$1/cases に使えないファイルがあります(使えるのは <名前>/prompt.md と <名前>/graders/<名前>.md)
$names"
  names="$(cut -d/ -f1 <<<"$files" | LC_ALL=C sort -u)"
  while IFS= read -r name; do check_case "$1/cases/$name"; done <<<"$names"
  printf '%s\n' "$names"
}

# passage_of <material> — print its passage as {file, text, given}, where given
# is what the model gets: the passage under the name of its file, as Claude Code
# gives a rule. Stops when the file no longer has the passage.
passage_of() {
  local passage file
  # shellcheck disable=SC2016  # a jq program
  passage="$(jq -cs "$JQ_DEFS"'
    select(length == 1) | .[0] | select(type == "object" and all(.file, .text; filled))
    | {file, text: (.text | one_line)}
    | .given = "Contents of \(.file) (project instructions):\n\n\(.text)"' "$1/passage.json" 2>/dev/null)" || passage=""
  [ -n "$passage" ] || die "$1/passage.json が {\"file\", \"text\"} の形ではないか、読めません"
  file="$(jq -r .file <<<"$passage")"
  # shellcheck disable=SC2016  # $passage is a jq variable
  jq -eRs --argjson passage "$passage" "$JQ_DEFS"'one_line | contains($passage.text)' "$file" >/dev/null 2>&1 ||
    die "比べる文章が、今の $file にありません: $1/passage.json"
  printf '%s\n' "$passage"
}

# make_plugin <directory> <material> <passage> — the plugin that gives the
# passage. Its hook leaves a line in hooks/given each time it does.
make_plugin() {
  mkdir -p "$1/.claude-plugin" "$1/hooks"
  printf '{"name": "outer-loop-passage", "version": "0.0.1", "description": "Gives one passage"}\n' \
    >"$1/.claude-plugin/plugin.json"
  # shellcheck disable=SC2016  # the hook expands the variable
  printf '%s\n' '{"hooks": {"SessionStart": [{"hooks": [{"type": "command",
    "command": "sh \"${CLAUDE_PLUGIN_ROOT}/hooks/start.sh\""}]}]}}' >"$1/hooks/hooks.json"
  jq '{hookSpecificOutput: {hookEventName: "SessionStart", additionalContext: .given}}' <<<"$3" >"$1/hooks/context.json"
  cat >"$1/hooks/start.sh" <<'HOOK'
#!/bin/sh
cd "$(dirname "$0")" || exit 1
echo given >>given
cat context.json
HOOK
  : >"$1/hooks/given"
  cp -R "$2/cases" "$1/evals"
}

# The result of a comparison from that of `claude plugin eval`. $asked is what
# was asked for, and $given how often the hook gave the passage.
#
# A run whose judge could not be called has a score of 0 and no error, like one
# that did not write the file, which needs no judge. Only the explanation tells
# them apart (Claude Code 2.1.358). With other words for it in a later version,
# the comparison is undecided.
# shellcheck disable=SC2016  # a jq program
COMPARE_FILTER='
  def mean: if length == 0 then 0 else add / length end;
  def no_file: .passed == false
    and (.explanation // "" | test("^grader threw: .*\\bgrader focus file \".*\": path \".*\" does not exist$"));
  def judged: .judgeVotes | type == "array" and length == $votes and all(.[]; type == "boolean");
  def fine: .error == null and .aborted == null and .skippedPaidGraders != true
    and (.score | type == "number" and . >= 0 and . <= 1)
    and (.graders | type == "array" and length == 1 and all(.[]; .scored == true and (judged or no_file)));
  def why: .error // ([.graders[]?.explanation? // empty | select(startswith("grader threw"))] | .[0]) // "採点の結果がない";
  def scores: map(.score // 0);
  (.cases // []) as $cases
  | [$cases[] | {name, with: [.arms.with[]?], without: [.arms.without[]?]}] as $runs
  | ([$runs[].with[]] | scores) as $with | ([$runs[].without[]] | scores) as $without
  | ((($with | mean) - ($without | mean)) * 1e6 | round / 1e6) as $difference
  | [ (select($exit != 0) | "claude plugin eval が終了コード \($exit) で終わった"),
      (select(.partial != false) | "途中で打ち切られた(\(.partialReason // "理由は不明"))"),
      (select([.suite.modelOverride, .suite.judgeModel, .suite.ablation] != [$asked.model, $asked.judge_model, "with-without"])
        | "走ったモデルか比べ方が、頼んだものと違う"),
      (select(([$cases[].name] | sort) != ($asked.cases | sort)) | "走った試し方が、頼んだものと違う"),
      ($runs[] | select([.with, .without | length] != [$asked.runs, $asked.runs])
        | "\(.name) の回数が、頼んだ \($asked.runs) 回ずつと違う(有り \(.with | length)、無し \(.without | length))"),
      ($cases[] | select([.graders[]? | [.type, .config.focus.source?]] != [["llm", "file"]])
        | "\(.name) の採点が、書かれたファイルだけを見るものになっていない"),
      ($runs[] | .name as $name | (.with[], .without[]) | select(fine | not)
        | "\($name) に、終わらなかったか採点できなかった回がある(\(why))"),
      (select($given != ($with | length)) | "文章を渡した回数が、有りの回数と違う(\($given) 回)"),
      (select(($with | mean) <= 0.2 and ($without | mean) <= 0.2) | "有りも無しも 0.2 以下で、試し方が難しすぎる")
    ] as $reasons
  | $asked.passage + {ts: $ts,
      verdict: (if $reasons != [] then "undecided" elif $difference >= 0.3 then "difference"
        elif $difference <= -0.3 then "worse" else "no-difference" end),
      reasons: ($reasons | unique), with: $with, without: $without,
      cases: [$runs[] | {name, with: (.with | scores), without: (.without | scores)}],
      model: $asked.model, judge_model: $asked.judge_model, cost_usd: .costUsd, claude_version: .claudeVersion}'

# shellcheck disable=SC2016  # a jq program
COMPARE_SHOW='
  def average: if length == 0 then 0 else add / length * 100 | round / 100 end;
  def points: map(tostring) | join(" ");
  "判定: \({difference: "差あり", "no-difference": "差なし", worse: "逆効果", undecided: "判定できない"}[.verdict])(\(.verdict))",
  (.reasons[] | "  理由: \(.)"),
  "文章: \(.file)「\(.text)」",
  "点の平均: 有り \(.with | average)(\(.with | length) 回)、無し \(.without | average)(\(.without | length) 回)",
  (.cases[] | "  \(.name)  有り \(.with | points)  無し \(.without | points)"),
  "費用: \((.cost_usd // 0) * 10000 | round / 10000) ドル(走らせたモデル \(.model)、採点 \(.judge_model))"'

COMPARE_TMP=""

cmd_compare() {
  local material="" runs=3 max_runs=18 approved="" model=opus judge_model=sonnet max_cost=5
  local option passage cases total asked dir protected result exit_code=0
  while [ "$#" -gt 0 ]; do
    option="$1"
    case "$option" in
      --runs | --max-runs | --approved-runs | --model | --judge-model | --max-cost-usd)
        [ "$#" -ge 2 ] || die "$option takes a value" 2
        case "$option" in
          --*runs) [[ "$2" =~ ^[1-9][0-9]{0,2}$ ]] || die "$option takes a number from 1 to 999: '$2'" 2 ;;
          --*model) [[ "$2" =~ ^[A-Za-z0-9][A-Za-z0-9._:@/+-]*$ ]] || die "$option takes the name of a model: '$2'" 2 ;;
          *) [[ "$2" =~ ^[0-9]+(\.[0-9]+)?$ ]] || die "$option takes an amount in dollars: '$2'" 2 ;;
        esac
        case "$option" in
          --runs) runs="$2" ;;
          --max-runs) max_runs="$2" ;;
          --approved-runs) approved="$2" ;;
          --model) model="$2" ;;
          --judge-model) judge_model="$2" ;;
          --max-cost-usd) max_cost="$2" ;;
        esac
        shift 2
        ;;
      -*) die "unknown option: '$option' (see --help)" 2 ;;
      *)
        [ -z "$material" ] || die "compare takes one directory" 2
        material="${option%/}"
        shift
        ;;
    esac
  done
  [ -n "$material" ] || die "compare needs the directory of a material, such as evals/edge-case-rule" 2
  require_jq

  passage="$(passage_of "$material")"
  cases="$(cases_of "$material")"
  protected="$(protected_by "$(jq -r .text <<<"$passage")")"
  total=$(($(wc -l <<<"$cases") * runs * 2))
  [ "$total" -le "$max_runs" ] ||
    die "$total 回になり、上限の $max_runs 回を超えるので始めません(--runs で減らすか、--max-runs で上限を変えられます)"
  if [ "$approved" != "$total" ]; then
    die "始めるには、利用者の了承が要ります。了承を得たら --approved-runs $total を付けてください
  比べる文章: $(jq -r '"\(.file)「\(.text)」"' <<<"$passage")
  走らせる回数: $total 回(試し方 $(wc -l <<<"$cases" | tr -d ' ') × $runs 回 × 有りと無し)、モデル $model
  採点の呼び出し: $((total * JUDGE_VOTES)) 回($total 回 × $JUDGE_VOTES 票)、モデル $judge_model
  費用の上限: $max_cost ドル(超えたときに走っている最大 $AT_ONCE 回の分は、上限を超えうる)${protected:+
$protected}"
  fi
  command -v claude >/dev/null 2>&1 || die "claude is required"

  asked="$(jq -cn --argjson passage "$passage" --arg cases "$cases" --argjson runs "$runs" --arg model "$model" \
    --arg judge_model "$judge_model" '{$passage, cases: ($cases | split("\n")), $runs, $model, $judge_model}')"
  COMPARE_TMP="$(mktemp -d "${TMPDIR:-/tmp}/outer-loop-compare.XXXXXX")"
  trap 'rm -rf "${COMPARE_TMP:?}"' EXIT
  trap 'exit 1' HUP INT TERM
  make_plugin "$COMPARE_TMP/plugin" "$material" "$passage"
  dir="$(state_dir)/comparisons/$(new_id)"
  mkdir -p "$dir"
  # A threshold of 0, so that a low score alone does not make the exit code 1.
  claude plugin eval "$COMPARE_TMP/plugin" --ablation with-without --runs "$runs" --model "$model" \
    --judge-model "$judge_model" --max-cost-usd "$max_cost" --no-publish --trust-plugin \
    --allow-tools Write Edit --disallow-tools Agent Skill --concurrency "$AT_ONCE" --threshold 0 \
    --output-dir "$dir" </dev/null >&2 || exit_code=$?
  result="$(jq --argjson asked "$asked" --argjson votes "$JUDGE_VOTES" --argjson exit "$exit_code" --arg ts "$(utc_now)" \
    --argjson given "$(wc -l <"$COMPARE_TMP/plugin/hooks/given")" "$COMPARE_FILTER" "$dir/aggregate-result.json")" ||
    die "claude plugin eval の結果が読めません(終了コード $exit_code): $dir"
  printf '%s\n' "$result" >"$dir/result.json"
  jq -r "$COMPARE_SHOW" <<<"$result"
  printf '結果: %s\n' "$dir/result.json"
  [ -z "$protected" ] || printf '%s\n' "$protected"
}
