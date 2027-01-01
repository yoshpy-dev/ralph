# Sync-docs report: resume-new-screen

- Date: 2027-01-01
- Plan: docs/plans/active/2027-01-01-resume-new-screen.md
- Reviewed commit: 4a9481e44787c180ae347b181265d7ac4f5aa786(reviewer 座席の review-3。根拠は docs/reports/review-2027-01-01-resume-new-screen-reviewer.md)
- Base branch: origin/main
- Author: doc-maintainer

このブランチは計画の S5 で文書と写しを直してある。今回の検索で、直す所は `/org` skill の 1 文だけだった。`./scripts/run-checks.sh --status` は編集の前も後も終了コード 1(`no result: run ./scripts/run-checks.sh`)で、検査は走らせる必要がある。

## Searched words

| Word | What changed | Result |
| --- | --- | --- |
| `org resume`、`利用上限`、`usage limit` | 新しい画面を読み、選択画面を閉じて打つ | `/org` skill の `resume` の行を直した。README と tech-debt は follow-up |
| `∷`、`2.1.357` | エラーの行の頭 | all can stay |
| `Send a message to try again`、`案内`、`薄い`、`suggestion`、`sendWithoutSuggestion` | 薄い字の案内を下書きに数えない。`send` もフォーカスのある pane の候補を候補と読む | 文書は all can stay。役割 prompt の 1 件は「Stale, but not a doc」 |
| `retrying`、`Retrying`、`limit reached`、`waiting for the usage limit` | 小文字の `retrying in` の行と、上限の種類を言う再試行の行 | all can stay |
| `What do you want to do`、`Stop and wait`、`Esc`、`choice`、`選択の画面`、`選択画面`、`dialog open`、`waits for a person` | 選択画面だけは Esc を 1 回押して閉じる。`waiting`(`dialog open`)でも進む | 仕様、skill、rule、README は例外を書いてある |
| `10 秒`、`10 seconds`、`5 秒`、`5 seconds`、`defaultLimitMenuWait` | Esc のあとの待ちの上限 | 今の上限を言う所はどれも 10 秒。残る 5 秒は経緯か別の待ち |
| `usage_limited`、`UsageLimitScreen` | 選択画面と新しい再試行の行を数える | all can stay |
| `seat_screen`、`claude_limit_menu` | 新しいファイル | `AGENTS.md`、仕様、tech-debt に載っている |

## Changed docs

```text
.agents/skills/org/SKILL.md
.claude/skills/org/SKILL.md
templates/base/.agents/skills/org/SKILL.md
templates/base/.claude/skills/org/SKILL.md
```

直したのは `resume` の行の「もう一度打てば続けられる」で、条件を足して「上限の行で止まったまま残った座席は、もう一度打てば続けられる」にした。Esc のあとに別の画面へ変わった座席は、もう一度打っても飛ばされる。仕様の FR-5b と `/director` skill は、初めからこの条件を書いている。

直したあとの検査は次のとおり。

- `./scripts/check-skill-sync.sh`: 終了コード 0(14 skill が一致)
- `./scripts/check-sync.sh`: 終了コード 0(DRIFTED 0、ROOT_ONLY 0)

静的検査とテストは、指示により走らせていない。

## Left as they are

| Place | Why it can stay |
| --- | --- |
| `.claude/skills/director/SKILL.md`(と写し)の `API Error:` で始まる行、`Retrying in` のような待ちの文 | `∷` は行の頭の印で、文は今も `API Error:` で始まる。待ちの文は例として挙げている |
| `.claude/rules/ralph/agent-messaging.md`(と templates/base の写し) | 新しい再試行の行、選択画面、Esc の例外はこのブランチで書いてある。入力欄の残り文の手順は、案内の一覧を持たない |
| `.claude/skills/org/SKILL.md`(と写し)の `send` の行と folder trust の段落の「選択の画面には打たない」 | `send` と起動時の画面の話で、Esc の例外は `resume` の利用上限の画面だけにある |
| `docs/specs/2026-11-07-org-seat-resume.md` の FR-2、FR-3 の元の文 | 2027-01-01 の改訂が、読み替える所を言っている |
| `docs/specs/2026-08-01-org-runtime.md` の前の改訂の文(192 行目の未確認の記述を含む) | その時点の改訂の記録で、2027-01-01 の改訂が後に続く |
| `internal/upgrade/notes/` の 8.2.0.md と 9.0.0.md | 前の版の release ノート |

## Stale, but not a doc

| Place | What is stale |
| --- | --- |
| `internal/org/prompts/leader.md:197-199` | 立て直した leader が座席の入力欄を見るとき、残った文に数えない薄い案内文の一覧に、codex の 2 つと claude の `Try "…"` しかない。Claude Code 2.1.357 以降が API エラーのあとに出す `Send a message to try again` がなく、leader は text の読みでこれを残った文と数えるおそれがある |

## 予約外の文書の follow-up

- `README.md:312`: 選択画面で `failed` になった座席は、無条件にもう一度の `ralph org resume` で続けられるように読める。続けられるのは、上限の行で止まったまま残った座席である(同じ段落の終了コード 1 の条件も、打てずに `failed` になった場合を言っていない)
- `docs/tech-debt/README.md:579`: feat/seat-claude-state の (c) は、API エラーで止まった `busy` の座席への `ralph org resume` を実機で打っていないと書く。`docs/evidence/claude-error-screens-live-2027-01-01.md` の 2 と 4 で、利用上限で止まった `busy` の座席に打っている(偽の API サーバーの 429。通信断で止まった `busy` の座席は今も見ていない)
