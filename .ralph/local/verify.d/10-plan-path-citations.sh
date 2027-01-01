#!/usr/bin/env bash
# 10-plan-path-citations.sh — fail when a change adds a line that names a plan
# of this repository by its path under docs/plans/active/. The PR of a plan
# moves it to docs/plans/archive/, and then the path leads nowhere.
#
# scripts/run-verify.sh runs it with the static checks (.ralph/local/verify.d/).
# It is for the ralph repository and is not shipped to scaffolded projects.
#
# What is read: the lines added since the merge base with the base branch, in
# the commits and in the working tree (not in untracked files). A line that was
# there before does not count, nor does one that was rewritten in place and had
# the path already; one that moved to another place does. Only a plan that
# exists in docs/plans/ counts, so a made-up name in a test passes. Not read:
# the records of their time (docs/plans/, docs/reports/, docs/insights/,
# docs/evidence/) and docs/tech-debt/README.md, whose links
# scripts/archive-plan.sh rewrites.
#
# The base branch is $GITHUB_BASE_REF in CI and else what detect_base_branch of
# scripts/xreview-helpers.sh says; origin's copy of it comes before the local
# one.
#
# Usage: 10-plan-path-citations.sh [--base <ref>] [--head <ref>]
#   --base <ref>  the base, instead of the base branch
#   --head <ref>  read the commits up to <ref>, and not the working tree
# For a merged PR: --base <merge>^1 --head <merge>^2
#
# Exit codes: 0 no such line, 1 there is one, 2 wrong arguments or the change
# could not be read.
set -euo pipefail

cd "$(dirname -- "$0")/../../.."

stop() {
  printf '10-plan-path-citations.sh: %s\n' "$1" >&2
  exit 2
}

base=""
head=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --base | --head)
      [ "$#" -ge 2 ] && [ -n "$2" ] || stop "$1 takes a ref"
      if [ "$1" = --base ]; then base="$2"; else head="$2"; fi
      shift 2
      ;;
    *) stop "unknown argument: $1 (usage: [--base <ref>] [--head <ref>])" ;;
  esac
done

if [ -z "$base" ]; then
  if [ -n "${GITHUB_BASE_REF:-}" ]; then
    name="$GITHUB_BASE_REF"
  else
    # shellcheck source=../../../scripts/xreview-helpers.sh
    . ./scripts/xreview-helpers.sh
    name="$(detect_base_branch)" || stop "the base branch could not be read (the lines above say why)"
  fi
  for base in "refs/remotes/origin/$name" "refs/heads/$name" ""; do
    if [ -n "$base" ] && git rev-parse --verify --quiet "$base" >/dev/null; then break; fi
  done
  [ -n "$base" ] || stop "there is no branch $name to compare with, here or in origin"
fi
merge_base="$(git merge-base "$base" "${head:-HEAD}")" ||
  stop "there is no merge base of $base and ${head:-HEAD} (a shallow clone?)"

# The names of the plans, without .md. A plan can also be a directory.
if [ -n "$head" ]; then
  plans="$(git -c core.quotePath=false ls-tree -r --name-only "$head" -- docs/plans/active docs/plans/archive)"
else
  plans="$(git -c core.quotePath=false ls-files --cached --others --exclude-standard -- docs/plans/active docs/plans/archive)"
fi
plans="$(sed -nE 's#^docs/plans/(active|archive)/([0-9]{4}-[0-9]{2}-[0-9]{2}-[^/]+).*#\2#p' <<<"$plans" | sed 's/\.md$//')"

# The hunks are read by the line counts in their headers, so that an added line
# that looks like a header is not taken for one.
found="$(
  git -c core.quotePath=false diff -U0 --inter-hunk-context=0 -M --no-color --no-ext-diff --no-textconv \
    --src-prefix=a/ --dst-prefix=b/ "$merge_base" ${head:+"$head"} -- . \
    ':(exclude)docs/plans' ':(exclude)docs/reports' ':(exclude)docs/insights' ':(exclude)docs/evidence' \
    ':(exclude)docs/tech-debt/README.md' |
    PLANS="$plans" LC_ALL=C awk '
      BEGIN {
        n = split(ENVIRON["PLANS"], list, "\n")
        for (i = 1; i <= n; i++) plan[list[i]] = 1
      }
      # Puts the plans that the line names by path into cited[1..n]; returns n.
      function read_citations(line,    n, name) {
        n = 0
        while (match(line, /plans\/active\/[A-Za-z0-9._-]+/)) {
          name = substr(line, RSTART + 13, RLENGTH - 13)
          line = substr(line, RSTART + RLENGTH)
          sub(/\.+$/, "", name)
          sub(/\.md$/, "", name)
          if (name in plan) cited[++n] = name
        }
        return n
      }
      removed > 0 || added > 0 {
        sign = substr($0, 1, 1)
        if (sign == "\\") next
        if (sign != "+") removed--
        if (sign != "-") added--
        n = (sign == " ") ? 0 : read_citations(substr($0, 2))
        for (i = 1; i <= n; i++) {
          if (sign == "-") had[cited[i]]++
          else if (had[cited[i]] > 0) had[cited[i]]--
          else {
            hit = "  " file ":" line "  docs/plans/active/" cited[i]
            if (hit != last) print hit
            last = hit
          }
        }
        if (sign != "-") line++
        next
      }
      /^\+\+\+ / { file = substr($0, 7); sub(/\t$/, "", file) }
      /^@@ / {
        removed = split($2, from, ",") > 1 ? from[2] : 1
        added = split($3, to, ",") > 1 ? to[2] : 1
        line = substr(to[1], 2)
        split("", had)
      }'
)" || stop "the change since $merge_base could not be read"

if [ -n "$found" ]; then
  printf '計画は PR で docs/plans/archive/ に移るので、次の行のパスは切れます。パスでなく計画の名前を書いてください(例: plan 2026-11-12-scaffold-version-notice)\n%s\n' "$found"
  exit 1
fi
printf '足した行に、docs/plans/active/ の計画をパスで指すものはありません(%s から)\n' "$(git rev-parse --short "$merge_base")"
