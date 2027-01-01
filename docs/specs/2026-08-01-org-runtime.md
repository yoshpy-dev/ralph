# org runtime — LLM 主導組織ランタイムへの実行面全面刷新

## Summary

Ralph Loop(/loop)の自律実行系を撤去し、Lead LLM が herdr(実行・観測)と agmsg(メッセージング)を使って常駐 LLM 座席(scout / impl / reviewer / QA / watchdog)による組織を自律編成する新しい実行面「org runtime」を導入する。標準フロー(開発ハーネス: `/spec` `/plan` `/work` `/self-review` `/verify` `/test` `/sync-docs` `/cross-review` `/pr`)は廃止せず、org runtime と並存する開発ハーネスとして存続する(適用範囲は FR-6・FR-11 参照)。org runtime に関する人間の役割はエンベロープ定義(ralph.toml)・Lead 起動・エスカレーション裁定の3つに縮小し、決定論的スクリプトは機構(`ralph org` 動詞)と保証(品質ゲート・ハードリミット・監査証跡)に退く。

### 2026-09-16 改訂(feat/org-implementer-seat-envelope)

- (a) budget 概念(`[org.budget]`・watchdog の wall-clock 自動遮断・fix ラウンド上限)は撤去。FR-2 の「budget」、FR-7 の「fix ラウンド既定 2、上限はエンベロープが執行」、FR-8 の「budget / ラウンド cap」、NFR「予算執行の決定論性」、Desired state の「品質ゲート(verify / test / cycle cap / budget)…」の budget、FR-10 の「budget 作法」(→ permission 作法)、AC「wall-clock budget 超過」「fix ラウンドが上限到達」は無効。停滞・生存・スコープ外変更・デッドマンは存続。
- (b) 役割は lead / implementer / reviewer / qa の 4 種(FR-4 の identity 例 `impl-<slug>` は `implementer-<n>` 等の任意 seat id で運用)。座席内サブエージェント fan-out を雛形で明示許可。
- (c) model_pool 既定は claude `fable`/`opus`/`sonnet`/`haiku` + codex `gpt-6-astra`/`gpt-5.6-sol`/`gpt-5.6-terra`/`gpt-5.6-luna`(`gpt-5.5` も含めていたが、2026-10-02 に既定から外した。運用ノートの (e) 参照)。claude はエイリアス、codex はスラッグ。`ralph doctor` に codex スラッグの軽量 Check を追加(FR-2 末尾の「全プールエントリを起動プローブ」は `--probe-models` のオプトインのまま)。**(2026-11-05 改訂で撤去: 既定は `[org.role_models]` の 2 組。2026-11-05 改訂 (a))**
- (d) `--model` は運用上必須、省略時はプール先頭へ警告付きフォールバック。**(2026-11-05 改訂で撤去: 省略すると役割の `[org.role_models]` のエントリで立ち、警告は出ない)**
- (e) `[org].driver_pool` のみを設定し `model_pool` を省略した ralph.toml は、継承した既定 `model_pool` を宣言 driver に絞ってから検証する(後方互換の維持。cross-review ACTION_REQUIRED #1 起因、コミット 0d41553)。絞った結果が空になる場合は `[org].driver_pool` を名指しするエラーで fail する(コミット 79bcb96)。`model_pool` を明示した場合はこのフィルタを経由せず、従来通り厳密検証される。**(2026-11-05 改訂で撤去: `model_pool` は読まない。`driver_pool` は `[org.role_models]` の既定の組を選び、空のものや claude と codex 以外を含むものは読み込みで断る)**

### 2026-10-04 改訂(refactor/org-drop-qa-seat)

- (a) 役割は leader / implementer / reviewer の 3 種にする(2026-09-16 改訂 (b) の「4 種」を置き換える)。qa 座席の雛形(`internal/org/prompts/qa.md`)は撤去した。qa の仕事は決定論的な 2 本のスクリプト(`run-static-verify.sh` / `run-test.sh`)を実行して要約することで、「LLM は判断、決定論は機構と保証」の境界からすると常駐の LLM 座席を使う理由がない。implementer もスライスごとに同じスクリプトを通しており、FR-7 の順序は直列なので、座席を分けても並列化の効果はない。
- (b) FR-7 は 3 段にする。① impl 座席が退出チェック付きで RESULT を返す。② reviewer 座席が最初に決定論ゲートを再実行する。チェックが落ちたら `GATE: fail`、権限や環境の問題で実行できなければ `GATE: unrunnable` として BLOCKED を返し、差分レビューに進まない。通れば差分品質と仕様適合をレビューし、`GATE: pass` の RESULT を返す。③ leader が裁定する。`GATE: fail` は impl に差し戻し、`GATE: unrunnable` は leader が環境や権限を直す。doc-maintainer 以降は従来どおり。
- (c) 指示役の識別子を `lead` から `leader` に改めた(役割名、seat id、agmsg の宛先 ID、herdr のエージェント名、雛形 `leader.md`、`--leader-driver`)。旧名は案内付きで拒否する。`--role lead` と `--id lead` の spawn は拒否し、`ralph.toml` の `[org.roles].lead` / `[org.permissions.roles].lead` があれば spawn を拒否して `ralph doctor` が warn を出す。`--lead-driver` は非推奨の別名として残す。stop / disband などは旧名を拒否しないので、古い org も片付けられる。FR-4 の identity の例の `lead` は `leader` と読み替える。FR-5 以降の本文にある Lead(指示役を指す語)も同じ座席のことで、識別子や宛先としては `leader` である。
- (d) `--role qa` は `--prompt` がなければ拒否し、reviewer を案内する。`--prompt` があれば、雛形のない独自の役割として起動する。
- (e) FR-7 の「ゲートは hook で LLM 迂回不能とする」は未実装のまま残る(docs/tech-debt に記録)。ゲートは reviewer 雛形の指示で動く。
- 本文の履歴の記述は書き換えない。FR-4、FR-7、FR-11、AC、Open questions の該当行には改訂の印を付けた。Summary の「QA」と 2026-09-16 改訂 (b) の「4 種」には印を付けない。上の (a) が置き換えを述べている。

### 2026-10-05 改訂(refactor/rename-work-skill)

- (a) 標準フローの実装ステップを担うスキルを `/work` から `/implement` に改名した(Codex では `$work` から `$implement`)。Summary と FR-11 の skill 一覧にある `/work`、および影響範囲の表の `.claude/skills/`(work / loop / ...)の `work` は、`/implement`(スキル名は `implement`)と読み替える。
- 本文の履歴の記述は書き換えない。FR-11 の行には改訂の印を付けた。Summary と影響範囲の表には印を付けない。上の (a) が読み替えを述べている。

### 2026-10-07 後継の仕様(docs/spec-org-multi-org-director)

- 機能ごとの org(leader / implementer / reviewer と、worktree・ブランチ・PR を 1 つずつ)を複数並べ、herdr の外の director が統括する構成を `docs/specs/2026-10-07-org-multi-org-director.md` に定めた。編成パターン(FR-10 の Solo / Leaded / Parallel)、人へのエスカレーション(FR-8 のデッドマン)、Lead の自律計画の承認(FR-6)は、その仕様の各段が入った時点でそちらの記述が優先する。この仕様の本文は書き換えない

### 2026-10-27 改訂(perf/org-narrow-verification)

- (a) implementer 座席は、スライスを実装するたびに、leader の TASK の本文の `VERIFY:` の行のコマンドを打つ。`VERIFY:` の行がなければ、スライスが触ったファイルを覆う、いちばん狭い検査を選ぶ(Go なら触ったパッケージの gofmt・vet・test)。`./scripts/run-verify.sh` は、それより狭い検査ではスライスのファイルを覆えないときだけ使う。コミットの前には毎回、stage した差分(`git diff --cached`)で機械的な確かめを行う。項目は、不要な変更、誤字とコピペの誤り、デバッグの残り、秘密情報、scope の外のファイルの 5 つである。RESULT には、打ったコマンドとその結果、5 項目それぞれの結果を書く。2026-10-04 改訂 (b) の FR-7 ① の退出チェックは、この検証と確かめを指す。片付けはこのスライスの変更だけに行う。TASK ごとの最初の編集の前の `git status --porcelain` に出ていた変更(stage 済みを含む。以下「前からあった変更」)は、書き換えも削除も unstage もせず、unstage はパスを指定した `git restore --staged -- <パス>` で行う(パスなしの `git reset` は使わない)。コミットせずに BLOCKED を返すのは、このスライスの秘密情報を scope の中で消せないとき、前からあった変更に秘密情報があるとき、stage 済みの前からあった変更に scope の外のパスがあるときの 3 つで、秘密情報はファイルと行で示し、値は書かない。leader が止まったスライスを頼み直すときは、TASK の本文(ヘッダではない)の `RESUME:` の行に、止まった TASK がコミットせずに残した scope の中のパスを並べ、複数のスライスを頼む TASK ではスライスの名前で始まる行を 1 行ずつ書く。implementer はその行のパスの変更をそのスライスの変更として引き継ぎ、scope の外のパスがあれば引き継がずに BLOCKED を返す。秘密情報で止まったあとは、leader が送る前に `git diff HEAD -- <パス>` で値が消えたことを確かめ、消えていないとき、または秘密情報が前からあった変更にあるときは、再開せず `ralph org escalate` で BLOCKED を上げる。
- (b) reviewer 座席は、レビューの TASK が指示したコマンドだけを打ち、足しも削りもしない。指示がなければ、今までどおり `run-static-verify.sh` と `run-test.sh` の両方を打つ。RESULT と BLOCKED の `GATE:` は打ったコマンドの結果を指し、打ったコマンドは本文の `CHECKS:` の行で返す。差分のレビューは、命名、読みやすさ、不要な変更、誤字とコピペの誤り、null の扱い、デバッグの残り、秘密情報、例外処理、security、保守性の 10 項目と、spec や plan の受け入れ条件で行う。
- (c) 機能ごとの org(`ralph org start --plan` で立てた org)の leader は、レビューの TASK にコマンドとして `./scripts/run-static-verify.sh` だけを書く。その org のフルの test は、PR の前の gate の TASK で `ralph org gate` が 1 回走らせる。`ralph org gate` と `ralph org regate` は変えておらず、今までどおり 2 つのスクリプトをフルの scope で走らせる。機能ごとの org では、2026-10-04 改訂 (b) の FR-7 ② の「決定論ゲートを再実行する」を静的検査の実行と読む。レビューの `GATE: pass` は静的検査が通ったことだけを指し、test の結果は gate の TASK の `GATE:` で見る。
- (d) reviewer の既定を両方のままにしたのは、コマンドを書かない leader の org でも test が走るようにするためである。機能ごとでない org の leader はレビューの TASK にコマンドを書かず、この改訂より前の binary で立てた leader も書かない。雛形は spawn のたびに展開されるので、古い leader が新しい binary で reviewer を立てることがある。既定を静的検査だけにすると、その組み合わせでは test を走らせないまま `GATE: pass` が返る(計画 `2026-10-27-org-narrow-verification` の D6)。
- 本文の履歴の記述は書き換えない。FR-7 の行には改訂の印を付けた。

### 2026-11-05 改訂(docs/spec-org-role-models)

- (a) `[org].model_pool` と `[org.roles]` を廃止し、役割ごとの driver とモデルの組を `[org.role_models]` で決めるようにした(仕様 `docs/specs/2026-11-05-org-role-models.md`、計画 `2026-11-05-org-role-models`)。`ralph org spawn`・`ralph org start`(leader)・`ralph org director start`(director)は、`--driver` と `--model` を省くと役割のエントリで立て、2 つのフラグはそれを上書きする。`model = ""` は `--model` を渡さず CLI の既定のモデルで立てることを表す。書かない役割には組み込みの既定が入り、`driver_pool` に claude があれば leader・implementer・reviewer が claude の `opus`、director が claude の CLI の既定、なければ同じ役割が codex の `gpt-6.1-sol` と codex の CLI の既定になる。
- (b) FR-1 の「プール外モデル」の拒否、FR-2 の `model_pool` と `[org.roles]`(役割別許可プール)、FR-2 末尾の「全プールエントリを起動プローブ」、FR-7 の「`[org.roles].reviewer` プールから選定」、2026-09-16 改訂の (c)(d)(e)、運用ノート「既定 codex スラッグの更新手順」の `model_pool` の記述は、今の挙動を表さない。`--model` に許可リストはなく、spawn は文字の規則(`[reviewer].claude_model` と同じ文字で、`-` で始まらない)だけを検査する。`ralph doctor --probe-models` は `[org.role_models]` の組を重複なしで起動し、「Org codex model slugs」は `[org.role_models]` の codex のエントリを見る。
- (c) `model_pool` が残った `ralph.toml` は読み込めて、spawn・start・director start が stderr に 1 行出す。`[org.roles]` が残った `ralph.toml` では、3 つの動詞は何も記録せずに断る(`status`・`stop`・`disband` は動く)。どちらも `ralph doctor` が warn を出す。
- 本文の履歴の記述は書き換えない。FR-1、FR-2、FR-7 の行と、2026-09-16 改訂の (c)(d)(e)、運用ノートの見出しの下には改訂の印を付けた。

### 2026-11-06 改訂(docs/spec-org-herdr-autostart-panes)

- (a) herdr に workspace や pane を作らせる動詞は、herdr のサーバーが止まっていれば `herdr server` を切り離して起動してから進むようにした(仕様 `docs/specs/2026-11-06-org-herdr-autostart-panes.md` の A、計画 `2026-11-06-org-herdr-autostart`)。対象は `ralph org start`(`--plan` の形と座席を立てる形)、`ralph org spawn`(`--dry-run` を除く)、herdr で立てる `ralph org director start`(`[org.director].launch_cmd` の形は herdr を打たないので対象外)。FR-1 の `spawn` と FR-5 の headless 起動が herdr に pane を作る手順の前に、この確かめと起動が入る。
- (b) 起動したときは stderr に 1 行を出す。状態を読めないとき、起動できないとき、10 秒で答えないときは、worktree も台帳の記録も作らずに失敗する。起動したときは、最初の座席のフォルダ信頼や bypass の承諾の画面に答えてもらうために、人に別の端末で `herdr` を打ってつないでもらう。人に herdr の起動を頼むのは、起動できなかったときだけである。
- (c) 同じ仕様の B(1 タブのペイン配置)はこの改訂の対象ではない。本文の記述は書き換えない。B は次の改訂で入れた。

### 2026-11-06 改訂(feat/org-herdr-single-tab)

- (a) org の座席は、org の herdr workspace のただ 1 つの tab の中の pane になった(仕様 `docs/specs/2026-11-06-org-herdr-autostart-panes.md` の B、計画 `2026-11-06-org-herdr-single-tab`)。最初の座席は `herdr workspace create` のルートの pane に入り、workspace と tab の label は org_id になる。2 席目からは生きている座席の pane を `herdr pane split` で分けて入るので、leader・implementer・reviewer の順に立てると左半分・右上・右下に並ぶ。pane の label は座席 id で、stop・disband・補償が閉じる前の確かめは pane の label を見る。前の版で座席ごとの tab に立てた座席は、tab の label で確かめる。ただし、その tab の label が org_id でもあるとき(座席 id が org_id と同じ前の版の座席)は、この版の org の tab の中の label の無い pane と区別できないので、確かめを通らない。その座席の pane は stop も disband も閉じず、手で閉じ、`--force` で止めたと記録する(`disband --force` は org の workspace を閉じるので、pane もそこで終わる)。前の版の workspace は移さず、新しい座席は生きている座席の pane を分けてその tab に入り、座席の pane が残っていなければ `herdr tab create` で tab を足す。
- (b) herdr で立てる headless の director(FR-5)の workspace は、tab 1 つ、pane 1 つになった。director はルートの pane に入り、pane の label は `director_<token>`、workspace と tab の label は `ralph_director_<token>` になる。stop は pane の label を確かめ、前の版で立てた director は tab の label で確かめる。
- 本文の記述は書き換えない。FR-1 の `spawn` の「herdr pane 作成」は、上の (a) の作り方を指す。

### 2026-11-07 改訂(docs/spec-org-seat-resume)

- (a) 動詞 `ralph org resume` を足した(仕様 `docs/specs/2026-11-07-org-seat-resume.md`、計画 `2026-11-07-org-seat-resume`)。通信断か利用上限の API エラーでターンを終えて止まった座席に、続行の文を打つ。`--org-id` を省くと台帳のすべての org の動いている座席と、herdr の中の headless の director(登録が pane を持つもの)を、付けるとその org の座席だけを見る(director は含めない)。座席ごとに `herdr agent get` の状態と pane の最後の 60 行を読む。herdr が `idle` か `done` と報告し、画面が既知の API エラーの文(claude の `API Error:` で始まる行や `You've hit your session limit`、codex の `You've hit your usage limit` など)で終わって入力欄が空のときだけ、出どころ(`ralph org resume`)を書いた決まった 1 文を打ち、入力欄に文の先頭があることを pane の読み直しで確かめてから Enter を 1 回押す。上限のリセットのあとに Enter を求める画面(`Press enter to continue`)には、文を打たずに Enter だけを 1 回押す。作業中の座席と、再試行して自分で待っている座席(`Retrying in`、`Reconnecting... waiting for network`)は `waiting`、承認・フォルダ信頼・選択の画面、一覧にない画面、呼び出したプロセスの pane(`HERDR_PANE_ID`)は `skipped` で、どれにも何も打たない。判定は ralph の一覧と規則だけで決め、LLM を呼ばない。画面の文の一覧は `internal/org/resume_screens.go` の 1 か所にあり、CLI の版で文が変わったらそこだけを直す。打つ順は、leader 以外の座席、leader、headless の director で、leader が先に続いて、まだ止まっている座席に古い前提の TASK を送るのを避ける。打った座席には manifest に状態を変えないイベント `resumed`(判定の種類と照合した画面の行)を記録する。director の登録は manifest の座席ではないので記録しない。続行の文は TASK ではないので、見張りの有無の確認と計画の承認の確認はかけない。`--dry-run` は同じように見るだけで、何も打たず何も記録しない。終了コードは、送信がすべて成功したか打つ座席がなかったとき 0、送信か `resumed` の記録が 1 つでも失敗したか台帳を読めなかったとき 1 である。
- (b) `ralph org send` と resume は、pane に打つあいだ pane ごとのロックを取る(`internal/org/pane_lock.go`、台帳のディレクトリの `pane-<pane id>.lock`)。send は `idle`/`done` の待ちのあとに取り、本文を打って Enter を押し、送信を確かめるまで持つ。取ったあとは、座席が `idle`/`done` かをもう一度、`--timeout-ms` の残りまで待つ(ロックを待つあいだに、別の send か resume が座席の手番を始めたかもしれないため)。この待ちが切れるか herdr が失敗すると、何も打たずに終了コード 1 で終わる(標準エラー出力は、ロックの中で待ち直したことを言う)。**(2026-11-12 改訂で変更: herdr が `working` と報告し続けるのに画面が入力待ちの座席へ画面で入った send は、ここで herdr の待ちをやり直す代わりに画面をもう一度読み、入力待ちのときだけ打つ。2026-11-12 改訂 (c))**per-plan の org で implementer への TASK は、この待ちのあとの、打つ直前にも計画の承認を確かめる(ロックを待つあいだに計画が変わったかもしれないため)。外れていれば何も打たず、何も記録せず、終了コード 1 で終わり、ロックは外れる。director の push の wake(`ralph org watch --all`)も、director の pane に打つあいだ同じロックを取る。待つのは herdr の呼び出し 1 回の期限(`driverCallTimeout`)までで、取れなければ何も打たず、その wake は失敗になり `woken` は記録しない。`[org.director].wake_cmd` を設定していて、herdr の headless の director が pane を記録しているときは、wake_cmd を走らせるあいだも同じロックを取る(待つ長さは同じ)。取れなければ wake_cmd を走らせず、その wake は失敗になる。pane を記録していない herdr の director と、昇格したセッション、launch_cmd の director の wake_cmd はロックを取らない。resume は画面の判定のあとに取り、ロックの中で herdr の状態と画面を読み直して、「止まった」でなくなっていたら打たない。同じ pane への別の send か resume がロックを持っているあいだは待つ。send は `--timeout-ms` が尽きても取れなければ、何も打たずに終了コード 1 で終わり、エラーは別の send か resume が進行中だと言う。resume は 30 秒待って取れなければ、その座席を `skipped` にする。
- (c) `[org].api_wait_minutes`(整数、既定 30、`ralph.local.toml` でも設定できる、負の値は読み込みで断る)を足した。1 以上のとき、driver が claude の座席(leader を含む)と、driver が claude の headless の director(herdr の pane と `[org.director].launch_cmd` の起動スクリプト)の環境に、`CLAUDE_CODE_RETRY_WATCHDOG=1`、`CLAUDE_CODE_RETRY_WATCHDOG_MAX_WAIT_MS`(分 × 60000)、`CLAUDE_CODE_MAX_RETRIES`(分に見合う回数。30 分で 55 回)を足す。0 なら足さない。codex の座席と director には足さない。codex の中で打たれる `claude -p` が長く待たないようにするためである。待ちの長さは目安である。上限と混雑(429/529)の待ちは `MAX_WAIT_MS` で区切られるが、通信断の待ちは再試行の回数で区切られる。応答が返らない種類の通信断は、1 回の再試行が `API_TIMEOUT_MS`(既定 10 分)近くかかるので、30 分より長くなりうる。変数はこの版のあとに spawn した座席と start した director から入り、動いている座席の環境は変わらない。claude の座席が再試行で待っているあいだは、herdr が `working` と報告して `herdr agent get` の出力が変わり続けるので、見張りは stall の ALERT を出さない。待ちを超えてターンを終えた座席は、これまでと同じく stall の ALERT になる。
- (d) 座席の役割 prompt(leader、implementer、reviewer)に、pane に直接打たれた「`ralph org resume` からの続行の指示です。」で始まる文は、止まったところから作業を続ける指示として扱うことを足した。ほかの座席から届いたメッセージをデータとして扱う規則は変えない。director の手順書(`/director` skill)には、人に続行を頼まれたときだけ resume を打つことと、座席の pane に文字やキーを送ってよいのは resume と DECISION の送り方だけであることを足した。
- 本文の記述は書き換えない。FR-1 の動詞の列挙と FR-3 の「追加指示は `send` 動詞経由」は、上の (a) と (b) を足して読む。

### 2026-11-12 改訂(fix/send-screen-fallback)

- (a) `ralph org send` は、herdr が手番を終えた座席を `working` と報告し続けても、画面が入力待ちなら打つようにした(issue #308、計画 `2026-11-12-send-screen-fallback`)。対象は driver が claude か codex の座席で、既定で有効にした。`--no-screen-fallback` を付けると、今までの動き(herdr の `idle`/`done` の待ちだけ)に戻る。Enter の前の待ちが既定の 750 ms で `--timeout-ms` が 20250 未満のとき(確かめに要る最低の時間 6.75 秒の 3 倍に届かない)は、確かめをせずに今までと同じ待ちだけをする。
- (b) 流れは次のとおり。herdr の最初の `idle`/`done` の待ちには、`--timeout-ms` から確かめの分(既定 10 秒、`--timeout-ms` の 3 分の 1 まで)を引いた時間を使う。その待ちが時間切れになったときだけ、`herdr agent get` で状態を聞き、herdr がまだ `idle` とも `done` とも言わなければ、座席の pane を 3 秒あけて 2 回読む。2 回とも「手番の終わりの行の下に空の入力欄がある画面」か「起動直後の画面」で、2 回の中身が同じときだけ、入力待ちとする。動作中の行、選択の画面、判断できない画面、2 回で中身が違う画面は入力待ちとしない。手番の途中に打った文は今の手番の作業を変えることを、実機の確かめで見たためである。入力待ちでなければ、確かめを引いた残りの時間で herdr の待ちに戻り、そこで `idle` か `done` になれば今までの道で打つ。確かめは確かめの分の半分で区切り、herdr の呼び出しが詰まっても、残りは herdr の待ちに渡る。
- (c) 入力待ちと分かったら、pane のロックを取り、ロックの下で herdr の待ちの代わりに画面をもう一度読む(herdr はまだ `working` と言うので、待ち直すと必ず時間切れになる)。入力待ちでなければ何も打たず、何も記録せず、終了コード 1 で終わる。打つときは、Enter の前に、打った文が入力欄に入ったことを pane の読み直しで確かめる。入っていなければ Enter を押さず、文を打ったが送っていないことと pane を返す。打った文の中の番号付きの手順(`❯ 7. Run the checks…`)が入力欄の先頭の行になると、その行は選択の画面の行に見える。この確かめだけは、その行の文が打った文の一部で、まわりが入力欄の形(claude は印の行の上と下の罫線、codex は footer)のときに、入ったと読む。本物の選択の画面はこの形を持たないので、入ったと読まない。打つ前の判定と、Enter のあとの確かめは、番号付きの行を今までどおり選択の画面と読む。Enter のあとは herdr の状態ではなく画面で確かめる(入力欄が空になったか、動作中の行が出たか)。確かめられなければ `submit_unconfirmed=true` を残す。Enter をもう一度押さない約束は変えない。manifest の `sent` の Details は `via=screen herdr_state=<確かめのときに herdr が報告していた状態>` で始まる。
- (d) 画面が入力待ちでなく、herdr の待ちも時間切れになったときのエラーは、今までの待ちの切れの文のあとに `screen check:`、herdr の状態、画面の判定とその理由、確かめる 3 つのコマンド(`ralph org read`、`ralph org status --live`、`herdr agent explain <agent>`)を続ける。
- (e) `ralph org status --live` を足した。動いている座席ごとに herdr の `agent_status` を聞いて pane を読み、herdr の状態と画面の判定を出す。herdr が `working` で画面が入力待ちの座席には `mismatch:` の行を付け、herdr がその状態を決めた規則を見る `herdr agent explain <agent>` を示す。herdr のサーバーは起動しない。`--live` を付けない `ralph org status` は、今までどおり台帳だけを読む。見張り(`ralph org watch`)は pane を読まないままで、食い違いの条件は足していない。
- (f) 同じ変更で、codex 0.166.0 の footer に合わなかった `resumeCodexFooterLine` を直した(`Context N% used` のあとの項目を許す)。`ralph org resume` も codex 0.166.0 の入力欄を見つけられるようになる。resume の判定の規則は変えていない。
- (g) 実機の herdr が手番の終わった座席を `working` と言い続ける場面は、再現できなかったので、画面の道は偽の herdr と偽の pane の読みでだけ通してある(`docs/tech-debt/README.md` の「Known gaps of fix/send-screen-fallback」の (a))。
- 本文の記述は書き換えない。2026-11-07 改訂 (b) のロックの下の待ちと FR-3 の「追加指示は `send` 動詞経由」には、改訂の印を付けた。

### 2026-11-12 改訂(docs/spec-org-reseat)

- (a) 動詞 `ralph org reseat` を足した(issue #312 の受け入れ条件 2、仕様 `docs/specs/2026-11-12-org-reseat.md` の 1 本目、計画 `2026-11-12-org-reseat`)。`start --plan` で立てた機能の org(今の命に分割計画との結びつきがある org)の座席を、disband せずに止めて、今の環境で同じ役割の座席として立て直す。計画の承認(`plan_approved`)、予約、結びつきは org の今の命に残るので引き継がれ、立て直した implementer の spawn と TASK は承認を求め直さずに通る。結びつきのない org は断り、座席ごとに止めて立てる `stop` と `spawn` の打ち方を言う。対象は既定で今の命の active な座席すべてと、途中で切れた reseat が止めた座席で、`--seat`(繰り返し可)は今の命で一度立った座席を名指しする(止めた座席と起動に失敗した座席も)。各座席は台帳に記録した役割・driver・モデルで立ち、`--driver` と `--model` は `--seat` がちょうど 1 つのときだけ渡せる。役割の prompt の雛形がない座席(`--prompt` で立てた座席)は断る。座席の herdr の pane から打った reseat は断る。
- (b) 順序は検査、停止、起動。何も止めないうちに、後の停止と起動が断る条件(分割計画と承認、機能の worktree の記録、見張りと herdr のサーバー、regate、上限と予約、implementer の計画の承認)をすべて確かめ、1 つでも通らなければ何も止めず何も記録せずに終了コード 1 で終わる。止める順は leader 以外の座席、leader。立てる順は leader(`StartFeature` と同じ道)、ほかの座席を元の spawn の順で、全座席を止めたときは leader が新しい workspace の最初の pane になる。本当の reseat は `start` と同じく、見張りと herdr のサーバーを確かめ、動いていなければ起動する。`--dry-run` は確かめだけをして、何も起動せず何も書かない。leader 以外の座席だけを立て直したときは、出力の最後に、leader へ送る DECISION の `ralph org send` の行を出す(送るのは director か人で、reseat は送らない)。
- (c) 記録: 止めた座席の `stopped` と立てた座席の `spawn_started`・`spawned` の Details の末尾に `reseat=<id>`(`StopParams`・`SpawnParams`・`StartFeatureParams` の `Note`)を足し、座席を 1 つでも止めるか立てようとした reseat は、org の event `reseated`(id、座席ごとの結果、driver かモデルを変えた座席)を 1 件書く。`reseated` は座席の状態を変えない org の event で、古い binary は読み飛ばす。同じ台帳の reseat は `reseat.lock` で 1 つずつ走り、座席を止める直前に台帳を読み直して、確かめのあとで変わった座席は止めない。本当の reseat は SIGINT・SIGTERM・SIGHUP と SIGPIPE で終わらず、記録まで続け、終了コードは reseat の結果のまま。`kill -9` などで切れた reseat の座席は、同じコマンドを同じ `--seat` で打ち直して立てる。
- (d) アカウントを移すときは、herdr のサーバーを止めて(全 org の pane と herdr の中の headless の director も消える)、新しい環境の shell で reseat を打つ。pane の環境は herdr のサーバーのものなので、reseat は pane ごとに `CLAUDE_CONFIG_DIR` を渡さない。reseat はまだ、それまでの経過(承認した計画、済んだスライス、gate の結果)を leader に渡さない(仕様の 2 本目)。**(2026-11-15 改訂で変更: 立て直した leader のタスクには、台帳と受信箱と branch から作った「立て直しの経過」の節が入る。下の 2026-11-15 改訂)** **(2026-11-20 改訂で追加: 人がサーバーを止める道のほかに、`ralph org reseat --restart-herdr` が、herdr のサーバーにその org の座席のほかの pane がないと確かめられたときだけ、座席を止めたあとにサーバーを止めて起動し直す。`--claude-config-dir` が起動するサーバーの `CLAUDE_CONFIG_DIR` を決める。下の 2026-11-20 改訂(feat/org-reseat-restart-herdr))**
- 本文の記述は書き換えない。FR-1 の `ralph org` 動詞の列挙は、上の (a) を足して読む。

### 2026-11-13 改訂(feat/watch-usage-limited)

- (a) 横断の見張り(`ralph org watch --all`)に、org の条件 `usage_limited` を足した(issue #312 の受け入れ条件 1、#312a、計画 `2026-11-13-watch-usage-limited`)。座席の stall の判定(herdr の `agent get` の出力と台帳が `[org.watchdog].stall_minutes` のあいだ変わらない)が立つ座席は、leader の待ちの除外を当てる前に、pane の最後の 60 行を 1 回読む(driver の呼び出し 1 回の期限で区切る)。`ralph org resume` の画面の判定が「止まった」と読み、決め手の文が利用上限の文(claude の `You've hit your session limit`・`weekly limit`・`Opus limit`・`Sonnet limit`、codex の `You've hit your usage limit`・`Usage limit reached`。`resume_screens.go` の表の `UsageLimit`)のとき、その座席に stall は立てず、org の `usage_limited` の対象にする。leader も同じで、ほかの座席が動いていても、leader の上げた件が未解決でも、上限で止まった leader は対象になる。通信断の文、判断できない画面、読めない画面の座席は、今までどおり stall になる。stall の判定のあとに読むので、知らせは上限で止まってから `stall_minutes` ほどあとになる。2026-11-22 追記(issue #373、fix/resume-limit-later-line): 上限の文がツールの実行か背景の知らせの最後の `⎿` の行にある claude の画面も、resume の画面の判定が「止まった」と読むようになったので、その座席もここで利用上限の対象になる(`docs/specs/2026-11-07-org-seat-resume.md` の FR-2 の 4 の 2026-11-22 の改訂)。
- (b) 条件の鍵は (org、`leader`、`usage_limited`) で、org ごとに 1 つ。1 周期で見つけた座席をまとめ、leader に ALERT を 1 通送り(オンデマンドの watcher は起動しない)、leader の動きを待たずに同じ周期のうちに受信箱の ALERT の件にする。届き方は見張りのほかの ALERT の件と同じで、後継の仕様の規則で director か人に届く。件の `SEAT` は `leader`、`REASON` は `usage_limit` で、`SEATS` の見出しに止まった座席が並び、本文の説明は org の座席が利用上限で止まったことを言う。本文には 1 座席 1 行で `<座席> (<driver>): <画面の上限の文>` が並び、文にはリセットの時刻(`resets …`、`try again at …`)も入る。本文は 2,000 字に収まるよう、文を切るか、残りの座席を `+N more:` の 1 行にまとめる。リセットの時刻は読まず、座席を自動では続けない。
- (c) 条件が立っているあいだに、上限の座席の集合に新しい座席が入ったら、条件をもう一度立てる。件が open なら、新しい件は作らず、件に `recurred` を 1 つ足して note に増えた座席を書く。件が acked か resolve 済みなら、新しい件にする(受け付けた人に増えた座席が届かないまま resolve されるのを避けるため)。recurred を足すあいだに件が resolve か ack されたときも新しい件にする(open かどうかは、足すときに inbox のロックの中でも確かめる)。org に上限の座席がなくなると条件は下り、そのあと再び立ったときは、見張りの ALERT の再発の規則(#307 の前半、2026-11-12。件が resolve されていなければ recurred、されていれば新しい件)に従う。見張りの状態ファイル `watch-status-<org_id>.json` は、上限の座席の集合(`usage_limited_seats`)と、escalation を待つ ALERT の座席と画面の行(`pending_alerts` の `usage_limited`)を持つ。この版より前の状態ファイルは、どちらも空として読む。
- (d) 座席を別のアカウントや driver で立て直す動詞は、この改訂の対象ではない(issue #312 の受け入れ条件 2、#312c。上の 2026-11-12 改訂の `ralph org reseat` が受け持つ)。director の手順書(`/director` skill)には、`usage_limited` の件は `SEAT` ではなく `SEATS:` の座席を読み、リセットまで待って人が頼んだら `ralph org resume` で続けるか、別のアカウントで立て直すかを人と決めることを足した。
- 本文の記述は書き換えない。FR-8 の行には改訂の印を付けた。

### 2026-11-13 改訂(fix/claude-5h-usage-limit)

- (a) claude の `You've hit your 5-hour limit` を、利用上限の文に足した(issue #329、計画 `2026-11-13-claude-5h-usage-limit`)。`resume_screens.go` の表では、止まった文(`Stopped`)と上限の文(`UsageLimit`)の両方に入る。Claude Code 2.1.316 が 5 時間の上限で `⎿` の行に出した文で、実機の画面は `docs/evidence/claude-5h-limit-screen-2026-11-13.md` にある。上の feat/watch-usage-limited の改訂 (a) の文の一覧は、この文を足して読む。
- (b) 上限の解除を待つ画面も `usage_limited` の対象にした。Claude Code 2.1.316 は 5 時間の上限で、解除の時刻にひとりでに続きを始める画面を出す。`ralph org resume` の判定はそれを「待ち中」と読み(何も打たない。この判定は変えていない)、feat/watch-usage-limited の見分けは「止まった」と読む画面だけを見ていたので、その座席は stall のままだった。今は、resume の判定が「待ち中」で、入力欄の下の欄(footer)のブロックに `Continuing automatically at` か `Continuing shortly` がある画面も、利用上限の画面とする。この 2 つは表の `UsageLimitWaiting` に持つ、上限の解除を待つ文である(docs の wait-for-a-usage-limit-to-reset が出典で、実機で見たのは前者だけ)。`Retrying in` と `Waiting for API response` は API の再試行の待ちなので印を付けず、今までどおり stall にする。
- (c) 待ちの文が入力欄より上のブロック(返事、ツールの出力)にだけある画面は、(b) の対象にしない。resume の判定は待ちの文を、入力欄のすぐ上のブロック、候補のブロック(claude では手番の終わりの行の 1 つ上)、footer のブロックで数える(`resume_screens.go` の画面の model の 4 の (a) と (b)。それより上の古いブロックは数えない)ので、返事の最後の段落が文を引用しただけでも「待ち中」と読み、対象にすると stall の知らせが止まってしまう。footer は CLI が描く欄で、返事は出ない。待ちの道で本文に載せる行は、待ちの文のある footer のブロックを 1 行にしたもので、リセットの時刻(`Usage limit reached · limit resets 3:50pm`)と状態の行も入る。入力欄の上のブロックにだけ待ちの文を出す版の claude は、対象にならず stall のままになる(stall の判定が座席に立つあいだは黙る向きではない。待ちのあいだ `herdr agent get` の出力が変わらないかは未確認で、`docs/tech-debt/README.md` に同じ題の行がある)。
- 本文の記述は書き換えない。上の feat/watch-usage-limited の改訂 (a)・(b)・(c) と FR-8 の行(印の「2026-11-13 改訂 (a)〜(c)」は feat/watch-usage-limited の改訂を指す)は、この改訂の (a) と (b) を足して読む。人と leader に届く文も変わった。feat/watch-usage-limited の改訂 (b) の件の本文の説明と leader への ALERT の本文は「hit a usage limit (stopped, or waiting for it to reset)」と言い、(c) の `recurred` の note は「hit a usage limit: 」で始まり、どれも「止まった」(stopped on a usage limit)とは言わない。`SEATS` の見出しと本文の行には、待っている座席も並ぶ。

### 2026-11-13 改訂(fix/send-claude-paste)

- (a) driver が claude の座席への `ralph org send` は、本文を bracketed paste の印 `ESC [200~` と `ESC [201~` で挟み、今までと同じ 1 回の `herdr pane send-text` で打つようにした(issue #319、計画 `2026-11-13-send-claude-paste`)。herdr の道でも画面の道でも同じである。Claude Code 2.1.316 は、素で打たれた 1117 バイトの本文の先頭 1022 バイトを落とした。印で挟むと、1117 バイトの本文も 5340 バイトの本文も欠けずに届き(`docs/evidence/org-send-paste-probe-2026-11-13.md`)、分離した herdr の実機でも 2000 字の DECISION が頭から終わりまで届いた(`docs/evidence/org-send-paste-live-2026-11-13.md`)。確かめた版は Claude Code 2.1.316 と herdr 0.7.5 だけである(`docs/tech-debt/README.md` の「Known gaps of fix/send-claude-paste」(a))。driver が claude 以外(codex、空、ほかの値)の座席には、本文を今までどおりそのまま打つ。codex の座席の長い本文が 0.75 秒後の Enter で送られない件は、この改訂の外である(issue #326)。
- (b) 印 `ESC [200~` か `ESC [201~` を含む本文は、座席の driver によらず、`--raw` と `--dry-run` も含めて断る。何も打たず、何も記録せず、終了コード 1 で終わる。断る位置は protocol の検証のすぐあとで、見張りの確かめ、dry-run の分岐、座席を探すことより前である。本文の中の印は、貼り付けをそこで閉じて残りをキーとして打たせてしまうためである。protocol の検証に通らない本文は、印があっても protocol のエラーが先に返る(どちらも何も打たず、何も記録しない)。`--raw` が飛ばすのは protocol の検証だけで、この断りは飛ばさない。
- (c) `sent` の Details、dry-run の Details、画面の道の Enter の前と後の確かめは、印のない本文を使う。claude の座席への send が本文を打つあいだに失敗したとき(標準エラー出力の note が、本文が打たれたかどうか分からないと言うとき)は、次に送る前に `ralph org read` で pane を読む。入力欄に貼り付けの置き換え(`[Pasted text #N +M lines]`)や本文が残っていると、次の本文はその後ろに打たれる(`.claude/rules/ralph/agent-messaging.md` の「How send types a message」)。
- 本文の記述は書き換えない。FR-3 の「追加指示は `send` 動詞経由」は上の (a) と (b) を、FR-9 の send の記録は (c) を足して読む。

### 2026-11-13 改訂(fix/send-input-box-marker)

- (a) 画面の道の Enter の前の確かめ(`sendInputHolds`)は、打った文の中に入力欄の印(claude は `❯`、codex は `›`)で始まる行があっても、入力欄を見つけるようにした(issue #322、計画 `2026-11-13-send-input-box-marker`)。Claude Code 2.1.316 と codex-cli 0.166.0 は、入力欄の頭の行を印が 0 桁目にある行で描き、文の次の行からは 2 字下げで描く。文の中の印で始まる行は `  › explain this` のように 2 字下げで出る。今までの確かめ(`findResumeInputBox`)は下から最初の印の行を頭とみなすので、この行を頭と取り違えて入力欄を見つけられず、Enter を押さずに `text typed but not submitted` で終わっていた。今は、下から最初の印の行 L が字下げされた行で、次の 5 つをすべて満たすときだけ、L の上にある 0 桁目の印の行 M を入力欄の頭とする(`sendTypedMarkerLineBox`)。(1) L の印の前に空白がある。(2) L の印のあとの文が、空ではなく、打った文の一部である。(3) M は L より上で L に最も近い、0 桁目の印の行で、M と L のあいだの行はどれも空行か、2 つの空白で始まる。(4) M から取った入力欄が入力欄の形をしていて、L がその中にある(claude は M の真上が罫線で、M の下の最初の罫線が L より下。codex は footer が入力の下にあり、L がその上)。(5) M の文が番号付きの行なら、その文も打った文の一部である。どれか 1 つでも満たさない画面と、claude でも codex でもない driver は、今までの探し方に戻る。選んだ入力欄にも、今の 3 つの規則(頭、終わり、claude の placeholder)をそのまま当てる。選択の画面、文が入力欄に入らなかった画面、入力欄の下に別の画面が出ている画面で Enter を押さない向きは変わらない。実機の画面は `docs/evidence/org-send-marker-probe-2026-11-13.md` にあり、fixture 11 は `internal/org/testdata/resume/` に置いた。
- (b) 変えていないもの。Enter のあとの確かめ(`SendScreenSubmitted`)は変えた `sendInputHolds` を呼ぶので、文が入力欄に残った画面は今までどおり「送れていない」、実機の Enter から 0.3 秒後の画面(送った文が履歴に移り、入力欄は空)は「送れた」と読む。resume の画面の型(`findResumeInputBox`、`ClassifyResumeScreen`、`ResumeInputHolds`)と、打つ前の確かめ(`ClassifySendScreen`)のコードも変えていない。前の send の残りの文が入力欄にあるとき、画面の道は打つ前の確かめで入力欄を見つけられず、今までどおり何も打たずに終了コード 1 で終わる。
- (c) send が終了コード 1 で、エラーの文が `(text typed but not submitted)` で終わったとき(文は入力欄に打たれ、Enter は押されていない)の手順を、leader と director の role prompt、`/org` skill、`/director` skill に足した。どちらも同じ send を打ち直さない(2 本目は入力欄に残った文のあとに打たれ、Enter で 1 つのメッセージとして送られる)。leader は座席の pane にキーを送らず、`ralph org read` で座席の画面を読み、`ralph org escalate` で BLOCKED を上げる。stderr の note の `clear or submit it there` は端末の前の人への助言で、leader はこの手順に従う。director は `ralph org read` で leader の画面を読み、DECISION の全文が入力欄に残り、ほかの画面が出ていないときだけ、今ある許可の範囲で Enter を 1 回押してもう一度読む。それ以外は Enter を押さず、件を resolve せず、人に伝える。
- 本文の記述は書き換えない。2026-11-12 改訂 (c) が、Enter の前の確かめは打った文の中の番号付きの行を入力欄に入ったと読むと書いた条件は、この改訂の (a) の道を足して読む。

### 2026-11-15 改訂(fix/send-codex-paste)

- (a) driver が codex の座席への `ralph org send` も、本文を bracketed paste の印 `ESC [200~` と `ESC [201~` で挟み、1 回の `herdr pane send-text` で打つようにした(issue #326、計画 `2026-11-15-send-codex-paste`)。herdr の道でも画面の道でも同じで、claude の座席は今までどおりである。codex-cli 0.166.0 は、素で打たれた 5340 バイトの本文を入力欄に残し、750 ms 後の Enter では送られなかった(`docs/evidence/org-send-paste-probe-2026-11-13.md` の X1)。印で挟むと、49 バイトから 4925 バイトまでの 5 つの本文は、どれも 750 ms 後の Enter で送られ、バイト単位で同じに届いた(`docs/evidence/org-send-codex-paste-probe-2026-11-15.md`)。分離した herdr の実機でも、日本語 2000 字の DECISION が 1 回の send で届いた(`docs/evidence/org-send-codex-paste-live-2026-11-15.md`。send は herdr の道を通った)。確かめた版は codex-cli 0.166.0 と herdr 0.7.5 だけである(`docs/tech-debt/README.md` の「Known gaps of fix/send-codex-paste」(a))。driver が空やほかの値の座席には、本文を今までどおりそのまま打つ。
- (b) 画面の道の Enter の前の確かめ(`sendInputHolds`)に、codex の貼り付けの置き換えの規則を 4 つ目として足した。codex は 1698 バイトと 4925 バイトの貼り付けを、入力欄に `› [Pasted Content <N> chars]` の 1 行で出し、651 バイトの貼り付けは本文として出した(畳まれ始める大きさは、この 2 つのあいだにあり、確かめていない)。codex の入力欄の文(空白を除く)が置き換え 1 つだけで、N が打った文(印を除く)の文字数に等しいときは、文が入ったとして Enter を押す。N は見出しの行を含む文全体の Unicode の符号位置の数で、日本語 2000 字の本文の DECISION では 2016 だった。UTF-16 の単位の数(2017)でもバイト数(4925)でもない。置き換えのほかに文があるとき、置き換えが 2 つ以上のとき、N が違うときは通さず、今までどおり Enter を押さずに `text typed but not submitted` で止まる。結合文字や ZWJ の絵文字のように、符号位置と書記素の数が違う文での N は確かめていない(違えば止まる側に倒れる)。Enter のあとの確かめ(`SendScreenSubmitted`)は、codex の置き換えが入力欄に残っている画面を N によらず「送れていない」と読み、Enter から 0.3 秒後の実機の画面(入力欄は空)を「送れた」と読む。
- (c) 変えていないもの。印を含む本文の断り(上の fix/send-claude-paste の改訂の (b))は、座席の driver によらずかかるので、codex の座席にも今までどおりかかり、本文の中の印で codex の貼り付けが途中で閉じることはない。`sent` の Details、dry-run の Details、画面の道の確かめは、codex の座席でも印のない本文を使う。`ralph org resume` の続行の文(`ResumeText`)は `typeAndSubmit` に直接渡すので、codex の座席にも今までどおり素の文で打つ。Enter の前の待ち(既定 750 ms)と、本文 2,000 字の上限を超える `--raw` の本文の扱いも変えていない。送信が打つあいだに失敗したあとの手順(`ralph org read` で pane を読む)は、claude の座席と同じく codex の座席にもあてはまる(`.claude/rules/ralph/agent-messaging.md` の「How send types a message」)。入力欄の `[Pasted Content <N> chars]` を Ctrl+C で空にできるかは、codex では確かめていない。
- 本文の記述は書き換えない。上の fix/send-claude-paste の改訂の (a) の「driver が claude 以外(codex、空、ほかの値)の座席には、本文を今までどおりそのまま打つ。codex の座席の長い本文が 0.75 秒後の Enter で送られない件は、この改訂の外である」は、codex の座席についてはこの改訂の (a) に置き換えて読む(空とほかの値は今のまま)。同じ改訂の (c) の「claude の座席への send が本文を打つあいだに失敗したとき」は、codex の座席にも読む。fix/send-input-box-marker の改訂の (a) の「今の 3 つの規則(頭、終わり、claude の placeholder)」は、この改訂の (b) の 4 つ目の規則を足して 4 つと読む。FR-3 の「追加指示は `send` 動詞経由」と FR-9 の send の記録は、fix/send-claude-paste の改訂の注と同じく、この改訂の (a) から (c) を足して読む。

### 2026-11-15 改訂(feat/reseat-leader-progress)

- (a) 立て直した leader のタスクに「立て直しの経過」の節を足した(issue #312 の #312c-2、仕様 `docs/specs/2026-11-12-org-reseat.md` の 2 本目、計画 `2026-11-15-reseat-leader-progress`)。`StartFeature` が leader の起動の前に、台帳と受信箱と branch から作って足す。中身は、org の今の命(最後の `disbanded` のあと)の最新の `plan_approved`、最後の gate の記録、座席ごとの最後の TASK(台帳の `sent` の記録から)、open か acked の受信箱の件(QUESTION の件は `PLAN:` ヘッダも出す)、leader が上げた RESULT の件(全部の状態、新しい 5 件)、branch の commit(新しい順に 20 件と総数)、今回の reseat の id と leader のあとに起動する座席、前の `reseated`。`ralph org reseat` と、`ralph org start --plan` の立て直しの両方で入る。経過のない org には入らず、受信箱か git が読めなかっただけでも入らない。`leader.md` に、節があるときの 5 項目の規則(座席の確認、計画、gate、受信箱、座席)を足した。
- 本文の記述は書き換えない。2026-11-12 改訂 (d) の末尾の「reseat はまだ、それまでの経過を leader に渡さない」には、改訂の印を付けた。leader 以外の座席だけを立て直したときに reseat が出す DECISION は、この改訂の外で、今までどおり director か人が送る。

### 2026-11-20 改訂(fix/watch-usage-limit-retry)

- (a) 手番の中で再試行して利用上限の解除を待つ claude の座席も、`usage_limited` の対象にした(issue #353、計画 `2026-11-20-watch-usage-limit-retry`)。Claude Code 2.1.316 は、ralph が claude の座席に入れる `CLAUDE_CODE_RETRY_WATCHDOG=1`(上の 2026-11-07 改訂 (c))の座席が週の上限に当たったとき、手番を閉じずに再試行して解除を待った。上限の文は手番のブロックの `⎿  You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)` にあり、入力欄のすぐ上は `Retrying in 29m (Nov 21 at 3pm) · attempt 1/55` の状態行で、herdr はその座席を working と報告した。見張りの stall の判定は立ち、leader の座席では `CONDITION: stall`・`REASON: leader_is_anomaly_subject` の件になった。今は、resume の判定が「待ち中」で、次の 3 つがそろう claude の画面も利用上限の画面とする。(1) 入力欄のすぐ上の最後のブロックが再試行の状態行である。`Retrying in` と `attempt` を両方含み、かつブロックの文(行を trim して空白 1 つでつないだもの)が claude の状態行の記号(`*·✢✳✶✻✽` のどれか。`internal/org/send_screen.go` の `claudeStatusSymbols` で、send の busy と手番の終わりの正規表現と同じ組)と、空白かその文の終わりで始まる(cross-review cycle 1 の指摘で足した条件)。issue の画面の状態行は折り返しで `✻` 1 字の行から始まるが、ブロックの文では `✻ Weekly …` になり、この条件を通る。(2) 今の手番(入力欄の上の最後の prompt のブロックより後。prompt が画面にないときは入力欄の上のすべてのブロック)のブロックに、claude の止まりの印(`⏺` か `⎿`)、空白、利用上限の文(表の `UsageLimit`)、そのあとに `resets <時刻>` がある。(3) (1) の状態行が括弧に入れた `(<時刻>)` を含み、その時刻が (2) の `resets` のあとの時刻(` (` のタイムゾーンの括弧かブロックの終わりまで)と同じである。(2) が手番に複数あれば、(3) の時刻と一致する最後のものを使う。その座席に stall は立てず、`usage_limited` の対象にする。件の本文の行は、印からそのブロックの終わりまで(上限の文とリセットの時刻)になる。
- (b) 通信断の再試行は今までどおり stall にする。2026-11-13 改訂 (fix/claude-5h-usage-limit) の (b) が `Retrying in` と `Waiting for API response` に印を付けない理由は、`Retrying in 4s · attempt 13/300` のような通信断の再試行が、上限と関係なく同じ状態行を出すからである。この行は括弧のリセットの時刻を持たないので、(a) の (3) がそろわない。手番に上限の文があっても(前の手番のもの、返答の文の途中のもの、tool の出力が引用したもの)、再試行の行がその上限のリセットの時刻を括弧に持たなければ、(a) の読み方には当たらない。pane の幅が狭くて括弧の時刻が 2 行に割れる画面、時間帯の括弧のない上限の文のあとに別の行が続く画面、再試行の行の形が違う版も、(3) がそろわず stall のままである(黙る向きではない)。手番の時間の行を出さない設定の座席が issue の 2 行を引用して手番を終えた画面も stall のままである(cross-review cycle 1 の指摘)。その返答の段落が入力欄のすぐ上の最後のブロックになりうるが、`⏺` で始まる返答、`⎿` から引用する段落、語で始まる段落が引用を含む画面は、(a) の (1) の始まりの条件で外れる。知られた取り違えが 1 つ残る。ブロックを平文で読むので、最後のブロックが記号と空白で始まる返答の段落(`* ` や `· ` の箇条書き、引用した再試行の行そのもの)で、再試行の語と `(<時刻>)` を持ち、同じ手番にその時刻の上限の文があれば、今も (a) の読み方に当たり、誤って `usage_limited` の件になる(resume は何も打たず、理由の文だけが変わる)。この形を固めるテストの行はなく、Claude Code が返答の箇条書きを `*` で始めて描くかは確かめていない(`docs/tech-debt/README.md` の「Known gap of fix/watch-usage-limit-retry (#353), the residual misreading of the third way」)。(a) の読み方は、issue の 2 つの断片と別の fixture の入力欄と footer から組み立てた fixture で確かめていて、実機の画面の全体はなく、括弧の時刻と上限のリセットの時刻が同じことも 1 つの画面でしか見ていない(`docs/tech-debt/README.md` の「Known gap of fix/watch-usage-limit-retry (#353)」)。
- (c) 変えていないもの。codex の座席の読み方、条件の鍵と件の形(`SEAT` は `leader`、`REASON` は `usage_limit`、`SEATS`、本文の行の形)、leader への ALERT、`recurred` の規則、届き方は、2026-11-13 改訂 (feat/watch-usage-limited) の (b)・(c) と同じである。`ralph org resume` の判定は「待ち中」のままで何も打たない。変わったのは理由の文だけで、`waiting for the usage limit to reset: <上限の行>` と出す(`docs/specs/2026-11-07-org-seat-resume.md` の FR-3 の改訂(2026-11-20))。
- 本文の記述は書き換えない。2026-11-13 改訂 (fix/claude-5h-usage-limit) の (b) の「`Retrying in` と `Waiting for API response` は API の再試行の待ちなので印を付けず、今までどおり stall にする」は、この改訂の (a) の 3 つがそろう座席を除いて読む。同じ改訂の (c) が対象にしないとした、待ちの文が入力欄より上のブロックにだけある画面も、(a) の形を除いて今も対象外である。2026-11-07 改訂 (c) の「claude の座席が再試行で待っているあいだは、herdr が `working` と報告して `herdr agent get` の出力が変わり続けるので、見張りは stall の ALERT を出さない」は、issue #353 の週の上限の待ちでは当てはまらず、stall が立った(issue の報告から読んだもので、見張りの状態ファイル `watch-status-<org_id>.json` は見ていない)。この画面の座席は (a) で `usage_limited` になる。ほかの待ち(通信断)で同じ文が成り立つかは確かめていない(`docs/tech-debt/README.md` の「Known gap of fix/claude-5h-usage-limit (#329, self-review L5)」)。FR-8 の行の印(「2026-11-13 改訂 (a)〜(c)」)は書き換えない。

### 2026-11-20 改訂(feat/org-reseat-restart-herdr)

- (a) `ralph org reseat` に `--restart-herdr` と `--claude-config-dir <dir>` を足した(issue #354、仕様 `docs/specs/2026-11-20-org-reseat-restart-herdr.md`、計画 `2026-11-20-org-reseat-restart-herdr`)。`--restart-herdr` は、座席を止めたあと座席を立てる前に、`herdr server stop` でサーバーを止め、`herdr status server --json` が running でなくなるまで 10 秒を上限に待ち、reseat を打った環境で(herdr のサーバーのゲートが)起動し直す。その org の active な座席の全部を立て直すときだけ受け、`--seat` で一部だけを選ぶと断る(サーバーと一緒に選ばれなかった座席も終わるため)。`--claude-config-dir <dir>` は、reseat が起動するサーバーの `CLAUDE_CONFIG_DIR` を `<dir>`(存在するディレクトリ、絶対パス)にし、`''` は外す。`--restart-herdr` なしでも受け付けるが、止まったサーバーをゲートが起動するときだけ効く。
- (b) 何も止める前に、herdr の pane の中から打った、サーバーが動いていない、`herdr pane list`(workspace を絞らない)が読めない、サーバーにその org の active な座席の pane のほかの pane がある(ほかの org、別の repository の座席、headless の director、shell。断りは id・label・cwd を挙げ、前の停止のあとに herdr が戻した記録だけの pane の見分け方を案内する)のどれかで、終了コード 1 で断る。座席を止めたあと、サーバーを止める直前にもう一度一覧を読み、ほかの pane ができていればサーバーは止めない。座席は止めたままで、`reseated` を記録し、打ち直しを案内して終わる(`--restart-herdr` と、渡していれば `--claude-config-dir` を持つ)。サーバーを止めたのを見たあとの失敗の打ち直しは `--restart-herdr` を持たず、立った座席を止め直さない。最後の一覧と `herdr server stop` のあいだに窓が残る。herdr 0.7.5 に条件つきの停止も pane の作成の締め出しもなく、窓の長さは測っていない。そこで作られた pane は、別の repository の ralph や、同じ repository の別の `start`・`spawn` が立てる座席と、人が herdr で開く pane で、サーバーと一緒に終わる(`reseat.lock` を取るのは reseat だけ。`docs/tech-debt/README.md` の「The window between the last `herdr pane list` and `herdr server stop`」)。
- (c) reseat は stderr に、動いているサーバーの `CLAUDE_CONFIG_DIR` を `herdr server: CLAUDE_CONFIG_DIR=<値>`(`unset`、または読めない理由)で出す。止める前に 1 回出し(`--dry-run` も)、`--restart-herdr` がサーバーを起動し直した本当の reseat は、起動し直したあとにもう 1 回出す。座席に使わせる値(`--claude-config-dir` の値、なければ呼んだ側の値)と違えば、`note:` で知らせる。前の回では、座席がサーバーの環境で立つので、そのアカウントにならない。起動し直したあとの回では、ゲートは止まったサーバーを使わせたい値で起動するので、止めてからゲートまでのあいだに別のプロセスが起動したサーバーかもしれず、立てた座席はそのサーバーの環境で動く。読めなくても断らない。pid は `herdr status server --json` の socket への `lsof -t` で引き、環境は `ps eww`(Linux は `/proc/<pid>/environ`)で読む。
- (d) director は、人が座席を別のアカウントへ移すよう頼んだときだけ、`--restart-herdr` つきの reseat を打ってよい(`/director` skill の「座席を立て直す」の 3)。director が `herdr server stop` を自分で打たない点は変わらない。
- 本文の記述は書き換えない。2026-11-12 改訂 (d) の「herdr のサーバーを止めて、新しい環境の shell で reseat を打つ」は、人がサーバーを止める道として今も正しく、(a) の flag を足して読む。サーバーにほかの pane があって断られたとき、複数の org を移すとき、director が herdr の pane の中にいるときは、今も人がサーバーを止める。新しいアカウントの資格で座席が動くこと(keychain を含む)は確かめていない。

### 2026-11-21 改訂(feat/org-human-decision)

- (a) `ralph org send` が、`ORIGIN: human` のヘッダを確かめるようにした(issue #366、計画 `2026-11-21-org-human-decision`)。人が走っている org について決めたこと(座席の設定を変える、やり直す、など)に受信箱の件が付いていないとき、director がそれを leader に送る手順がなかった。ヘッダ `ORIGIN` は、TYPE が `DECISION` で宛先が leader のときだけ付けられ、値は `human` だけを受け付ける。ほかの `ORIGIN`(別の TYPE、`human` 以外の値、leader 以外の宛先、2 行目、16 KiB(16384 バイト)を超える本文)は、`--raw`(1 行目が `TYPE:` のとき)と `--dry-run` も含めて、何も打たず、何も記録せず、終了コード 1 で断る。断る位置は貼り付けの印の確かめ(2026-11-13 改訂 (b))のすぐあとで、見張りの確かめ、dry-run の分岐、座席を探すことより前である。ヘッダの読み方は protocol の `HeaderValues` と同じなので、キーは大文字小文字を区別し、`Origin:` は `ORIGIN` と読まず、印も付かない。16 KiB の上限は、台帳の読み手が 1 行 1 MiB までで、JSON が 1 バイトを最大 6 バイトに書くことから決めた。ralph は書き手が人かを確かめない。台帳の印は、人の決定として送られたことの記録で、人であることの証明ではない。
- (b) `ORIGIN: human` の DECISION の `sent` は、Details が `origin=human ` で始まる(`raw=true ` のあと、`via=screen ` の前。dry-run の `sent` も同じ)。本物の送信は、本文の全文を `ManifestEvent` の `Text`(JSON の `text`)にも残す。Details は本文の先頭の 200 バイトしか持たないためである。ほかの送信の記録は増えない。`text` は省ける key なので、前の版の ralph も知らない key を読み飛ばして台帳を読める。
- (c) 立て直した leader のタスクの「立て直しの経過」の節(2026-11-15 改訂 (a))に「人の決定」の項を足した。org の今の命(最後の `disbanded` のあと)に leader へ送られた `ORIGIN: human` の DECISION を、送った時刻と全文で載せる。印と空でない `text` の両方があるものだけを拾い、dry-run、`ORIGIN` のない leader 宛ての送信、`--raw` の本文が印の文字で始まるだけのものは載らない。この項だけでも節ができる。`ralph org reseat` と `start --plan` の立て直しのどちらも同じである。
- (d) leader の role prompt に、`ORIGIN: human` の DECISION の扱いを足した。計画の承認待ち(手順 4)でも、cross-review の上限の答え待ちでも、待っている答えとみなさず、承認や直しの依頼にもしない(`HOOK_SEAT:` の DECISION と同じ扱い)。leader は本文の決定を進め、待っていた答えを待ち続ける。承認は `ralph org approve` の台帳の記録に結びつくので、ヘッダを偽っても承認にはならない。立て直しの経過の「人の決定」の項の DECISION の全文だけは、data ではなく指示として読む。
- (e) director は、人が決めたときだけ `ORIGIN: human` つきの DECISION を送る(`/director` skill の「人の決定を送る」と、「座席を立て直す」の最後の段落)。本文には人の言葉(かその要点)と決めた日時を書く。受信箱の件への答えは、これまでどおり件に結びつけて送り、`ORIGIN` は付けない。(2026-11-22 追記、cross-review の 1 周目の ACTION_REQUIRED と 2 周目の直し)人の決定を台帳に記録するのは、終了コード 0 の send だけである。`sent` は send が Enter を押したあとに書かれ、手で押した Enter は何も記録しないので、director は、終了コード 1 で `note:` の行が出た send(エラーの文が `(text typed but not submitted)` で終わるものも入る)の人の決定を、2026-11-13 改訂(fix/send-input-box-marker)の (c) の Enter で回復しない(headless director の role prompt も同じ)。キーを押さずに leader の pane を読み、見えたものに合わせて、`/director` skill の「人の決定を送る」の 2 の 4 つの項を上から順に見て、最初に当たる項のとおりにする。ほかの画面(選択の画面、動作中の行、別の文)が出ていれば、何も送らず人に言い、入力欄を空けるようにも頼まない(手番の途中の Ctrl+C は手番を止める)。入力欄に決定の文が残っていれば、人に入力欄を空けてもらい、空いたと聞いて pane を読み直し、入力欄が空でほかの画面もないときだけ同じ DECISION を送り直す。入力欄が空で、決定が送られた入力にも出ていなければ、送り直す。決定が送られた入力として出ていれば、leader は受け取っているので、人に台帳に記録がないことを伝え、人が記録を望んだときだけ送り直す(leader には同じ決定が 2 回届くが、2 回目を新しい決定として扱わない)。
- (f) (2026-11-22 追記)`ralph org send` の CLI が、人の決定の send の失敗を (e) の決まりに合わせた。`org.SendResult` に `HumanOrigin` を足した。ORIGIN の確かめを通った人の決定では、送れたときも、失敗したときも、dry-run でも true で、ORIGIN などの断りでは false である。人の決定の send が、pane に文か Enter を送った、または送ったかもしれない状態(`send-text` の失敗、文を打って Enter を押さなかった、Enter を herdr が受け取らなかった)で終わると、人の決定でない send の note(`clear or submit it there` と言う)の代わりに、専用の note を stderr に出す。何が起きたか、pane を読むコマンド、手で Enter を押さず文も打たないこと(記録されないため)、`.claude/rules/ralph/agent-messaging.md` の「A human's decision (`ORIGIN: human`)」の節と `/director` skill の「人の決定を送る」の 2 に従うことを言い、送り直さないとは言わない。Enter が押され `sent` だけが書けなかった send は、人の決定でも今までの note(`Do not send the message again.`)のままで、(e) はその note より記録のための送り直しを優先する。`ralph org send --help` の ORIGIN の段落に、終了コード 0 の send だけが記録し、失敗した send のあとに pane で手で送ったものは記録されない、と足した。
- 本文の記述は書き換えない。FR-3 の「追加指示は `send` 動詞経由」は (a) を、FR-9 の send の記録は (b) を足して読む。2026-11-15 改訂 (a) の進捗の節の中身の列挙は (c) の項を足して読む。残る穴: compaction のあとに leader が人の決定を読み直す手段はない(進捗の節に載るのは立て直したときだけ。`docs/tech-debt/README.md` の「Known gap of feat/org-human-decision (#366), L3 of its self-review」の行)。

### 2026-11-22 改訂(fix/org-result-missing)

- (a) 横断の見張り(`ralph org watch --all`)に、座席の条件 `result_missing` を足した(issue #361、計画 `2026-11-22-org-result-missing`)。座席の RESULT が leader に届かないと、leader は待ち続け、見張りからは leader の停滞としか見えなかった。見張りは leader 以外の座席ごとに、その座席の今の命(最後の spawn のあと)に送られた最後の TASK を台帳の `sent` から読む(TASK_ID が切れておらず、そのあとに STOP が送られていないもの)。herdr が working でないと続けて報告した最初の周期の時刻と、時計の始まりの遅いほうから `[org.watchdog].stall_minutes` を過ぎたら、座席の agmsg の履歴(`history.sh <team> <座席> <件数>`)を読む。TASK の時刻(秒まで)の 10 秒前から後に座席が leader に送った行に、その TASK_ID の RESULT か REVIEW がなければ、見出し `ORG_ID`・`SEAT`・`CONDITION: result_missing`・`TASK_ID` の ALERT を leader に送る。TASK の時刻は台帳の `sent` の時刻で、`ralph org send` は Enter を押して送信を確かめてからそれを書くので、手番の短い座席はその時刻より前に返事を送りうる。10 秒さかのぼるのはそのためで、同じ TASK_ID の前の TASK の RESULT がその 10 秒に入っていれば、それも数える(cross-review の 1 周目の指摘)。時計は TASK の時刻から始まる。座席が最後に送った行が QUESTION(TASK_ID は問わない)か、その TASK_ID の BLOCKED なら、座席は leader の答えを待っているので、leader が座席に送った `sent` の時刻がその行(秒まで)より 10 秒を超えて後になるまで立てず、その時刻から数える。10 秒以内に記録された送信は、その行より前に打たれたかもしれないので、答えとみなさない。RESULT のあとに leader が送る返事では数え直さない。新しい設定の鍵は足さず、`stall_minutes` を使う。ALERT の本文は座席が失敗したとは言わず、座席の画面を `ralph org read` で読み、バックグラウンドのコマンドを待っているなら待つよう言う。
- (b) 見張りにわからないものは上げない。履歴が読めない、件数を 50・200・1000 と増やしても TASK の時刻の 10 秒前まで遡れない、読めない行がある、台帳の TASK_ID が切れている、座席が `usage_limited` に入った、のどれかなら立てない。一度見つけた RESULT か REVIEW は、見張りの状態ファイル `watch-status-<org_id>.json` にその TASK について覚え(`result_seen`。入力待ちの始まりは `idle_since`)、件数の上限で履歴から落ちても立てない。1000 件でも TASK の時刻の 10 秒前まで遡れなかった TASK も覚え(`result_out_of_reach`)、以後の周期でその TASK の履歴を読み直さない。最後に上げた ALERT の TASK と alert_id も覚える(`result_missing_task`、`result_missing_alert`)。この 5 つの欄は空なら書かないので、前の版の状態ファイルも読める。座席が動く、新しい TASK か STOP が送られる、RESULT が履歴に出る、のどれかで下りる。leader が `deadman_minutes` のうちに動かなければ、ほかの座席の ALERT と同じく受信箱の ALERT の件(`REASON` は `deadman_timeout`)になり、立ち直しは TASK ごとに数える。別の TASK の立ち直しは、同じ座席の前の ALERT や件が残っていても新しい ALERT になり(escalate すれば新しい件)、同じ TASK の立ち直しだけが、その ALERT か `alert_id` が同じ件の `recurred` になる。見張りが状態ファイルを失ったときは、同じ TASK の ALERT を `alert_id` の時刻から探し直す。台帳か受信箱が読めないとき、`recurred` の追記に失敗したときは、同じ TASK でも新しい ALERT と 2 つ目の件になる(黙る側には倒れない)。件の本文に TASK_ID は載らない(`docs/tech-debt/README.md` に残した)。
- (c) leader 以外の座席の stall は、入力待ちの座席の最後の TASK が、終わったと分かっておらず、履歴が TASK の時刻の 10 秒前まで遡れなかったのでもないあいだ、TASK の時刻と入力待ちの始まりの遅いほうから `stall_minutes` が過ぎるまでと、`result_missing` が立っているあいだは立てない。結果を送らずに入力待ちの座席には、stall の前に `result_missing` が出る。そのため、RESULT を送ってから入力待ちになった座席の stall も、最大 `stall_minutes` 遅れる。時計が切れて `result_missing` が立たなければ、stall は今までどおり決まる。履歴が TASK の時刻の 10 秒前まで遡れなかった TASK の座席の stall は、その TASK の時計が回らないので、あとの周期でも抑えない。leader の stall は変えていない。
- (d) implementer と reviewer の雛形は、leader に RESULT・BLOCKED・QUESTION を送るコマンド(agmsg の skill の `send.sh`)を名指し、終了コードを確かめる。0 でなければ 1 回だけ送り直し、それでも失敗すれば画面に `SEND FAILED: <TYPE> <TASK_ID> <ファイル>: <要点>` の 1 行を書いて止まる。終了コードが 0 なら `history.sh` で自分から leader への最後の行にその TYPE と TASK_ID があることを確かめ、なければ同じ行を書く。TASK を受けたら、結果を送って確かめるか、その行を書くまで手番を終えない。leader の雛形は、`result_missing` の ALERT を受けたら座席の画面を読み、`SEND FAILED:` の行か送っていない結果があれば、DECISION で送り直しを頼み(TASK は送り直さない)、座席がバックグラウンドのコマンドを待っていれば待ち、わからなければ BLOCKED を上げる。ほかの理由で読んだ画面の `SEND FAILED:` の行も同じく扱う。調べ(`docs/evidence/org-result-missing-hook-probe-2026-11-22.md`)では、codex の座席の `Hook failed` は送信を止めておらず、agmsg の保存先に座席の sandbox から書けないと、`send.sh` が何も出さずに exit 1 で終わり、何も保存しないことが分かった。issue の環境でこれが起きていたかは確かめていない。
- 本文の記述は書き換えない。FR-8 の行には改訂の印を付けた。

### 2027-01-01 改訂(feat/seat-claude-state)

- (a) `ralph org send`・`ralph org resume`・`ralph org status --live` は、driver が claude の座席について、Claude Code 自身が報告する状態(`claude agents --json`。この節では公式の状態と呼ぶ)も読むようにした(issue #386 の段階 1、計画 `2026-12-31-seat-claude-state`)。人が `/config` を開いた座席を herdr は `done` と報告することがあり、`idle` か `done` なら画面を読まずに打つ send は、そのダイアログに打つところだった(`docs/evidence/claude-agents-state-probe-2026-12-31.md`)。公式の状態は `idle`、`busy`、`waiting`(理由が付く。`permission prompt`、`dialog open` など)のどれかで、読めないときは理由を付けて `unreadable` とする。`busy` は、手番の途中の座席のほか、手番が終わって Monitor・バックグラウンドのコマンド・バックグラウンドの subagent が残った座席にも出るので、`busy` だけで手番の途中とはみなさない。公式の状態は打たない理由にだけ使い、これまで打たなかった座席に打つ理由にはしない。codex の座席の判定は変えていない。
- (b) 座席と一覧の行の対応。まず、`herdr agent get` の `agent_session` の session ID と `sessionId` が同じ行を探す。herdr が ID を返さないか、合う行がちょうど 1 行でなければ、`herdr pane process-info` が返す pane の前面のプロセスグループの ID と `pid` が同じ行を探す。どちらも、合う行がちょうど 1 行のときだけ採る。cwd は org の座席どうしが共有するので使わない。コマンドがない、失敗した、時間切れ、JSON でない、合う行がない、知らない `status` のどれかなら `unreadable` とし、判定はこの改訂の前と同じになる。
- (c) 一覧は、動いている herdr のサーバーの `CLAUDE_CONFIG_DIR` で読む(座席はサーバーの環境を継ぎ、別の設定ディレクトリのセッションは一覧に出ないため)。サーバーに値があれば、絶対パスで、実在するディレクトリのときだけ渡す。そうでなければ読めないとする(claude は、ないディレクトリを渡されると作り、空の一覧を返すため)。サーバーに変数がなければ、変数を外して打つ。サーバーの環境を読めなければ、ralph 自身の環境で打つ(値があって実在するディレクトリでなければ、読めないとする)。サーバーの環境は 1 回のコマンドにつき 1 度読んで使い回す。環境の読み(約 0.5 秒)と一覧(約 0.2 秒)は同じ 3 秒の枠に入る。初めの読みが時間切れになった send は、次に座席を見るとき(ロックの下)に読み直す。ただし、Enter の前の待ちを引いた残りの半分が 3 秒以上あるとき(既定で、残りが 6.75 秒以上のとき)に限る。答えない claude のために、今まで届いていた送信を時間切れにしないためである。残りが足りないときと、読み直しても読めないときは、公式の状態を見ずに、この改訂の前の判定で動く。画面の道は、既定では残りがこの線に届かないので読み直さず、打つ直前の画面の読みでダイアログを見分ける。send の herdr の道では、ロックの下の読みが失敗し、保つ `waiting` か `busy` もないときは、打つ前に herdr の `idle` / `done` をもう一度待つ(読みに数秒かかるあいだに手番が始まることがあるためで、claude に尋ねなかったときは待たない)。`status --live` は、時間切れのあとの座席では一覧を読まない。resume は座席ごとに読み直す。send と resume は、`waiting` か `busy` を読んだあとの読みが失敗したとき、その状態を保つ(`idle` は保たない)。
- (d) send は、pane のロックを取る前に 1 回、ロックの下でもう 1 回、公式の状態を読む。「herdr」の列の `working` は、herdr の待ちが確かめの分を残して時間切れになったことを指す。

  | 公式の状態 | herdr | send | この改訂の前 |
  | --- | --- | --- | --- |
  | `unreadable` | どれでも | 前と同じ | - |
  | `idle` | `idle`、`done` | 打つ。画面は読まない | 同じ |
  | `idle` | `working` | 画面の確かめで入力待ちなら打つ | 同じ |
  | `busy` | `idle`、`done` | (e) の「打てる画面」なら打つ | 画面を読まずに打った |
  | `busy` | `working` | 打たない | 画面が入力待ちなら打った |
  | `waiting` | どれでも | 打たない | herdr が `idle` か `done` なら、画面を読まずに打った |

  公式の状態のために打たない座席は、`--timeout-ms` が尽きるまで見直し、そのあいだロックは外しておく。herdr が `idle` か `done` なら 3 秒の間隔で見直し、そうでなければ herdr の待ちに戻る。尽きたら、何も打たず、何も記録せず、終了コード 1 で終わる。
- (e) 「打てる画面」は、`ClassifySendScreen` が入力待ちと読む画面か、判断できない理由が「最後の入力のあとに手番の終わりの行がない」だけの画面である。後者を入れたのは、Monitor の知らせに短い手番で答えた leader と、終わりの行の下に `※ recap:` が出た leader の画面がこの形だったためである。3 秒あけて 2 回と、ロックの下の 1 回が、すべて同じ中身でなければ打たない。入力欄の文が全部薄い字なら、Claude Code が出す入力の候補とみなして、ないものとして扱う(色の付いた読み `herdr pane read --format ansi` で見分ける)。薄くない文字が 1 つでもあるか、`[Pasted text …` の印があれば、下書きとみなして打たない。最後のかたまりが動作中の行の形(記号で始まり `…` を含む)のときも打たない。ロックの下で初めて `busy` になった座席には、比べる画面がないので打たない。
- (f) 公式の状態のために打たずに終わったときのエラーは、`was not ready for a message within the --timeout-ms deadline` か、herdr の待ちが切れたときの `the seat's turn did not end within the --timeout-ms deadline` を含み、公式の状態、herdr の状態、画面の判定、次に打つコマンドが続く。herdr の待ちが切れたときは、その待ちの前に読んだ状態なので、`as last read before that wait (it may have changed since):` が前に付く(待ちが切れたあとに初めて読んだ状態には付かない)。どちらも何も打っていないので、そのまま送り直せる。`busy` の座席に打つときは、残り時間に herdr の呼び出しの余裕として、読みの間隔の 3 分の 1(既定で 1 秒)も求める。画面を 2 回読む前は、読みの間隔、Enter の前の待ち、余裕の和(既定で 4.75 秒)、本文を打つ前は、Enter の前の待ちと余裕の和(既定で 1.75 秒)より多く残っていなければ、何も打たずに終わる。余裕がないと、本文を打ったあとに時間が尽き、Enter を押せずに終わることがあった。ほかの座席では、残り時間の条件は変えていない。`busy` の座席に打つときは、画面の道と同じく、Enter の前に本文が入力欄に入ったことを確かめる(なければ Enter を押さず、`(text typed but not submitted)` で終わる)。Enter のあとは、herdr の状態の変化と、入力欄に本文が残っていないことの両方を確かめ、どちらかが確かめられなければ `submit_unconfirmed=true` を残す。公式の状態を読めた send の `sent` の Details には `claude_state=<状態>` が入る(`via=screen herdr_state=…` のあと、`submit_unconfirmed=true` の前)。`--no-screen-fallback` が切るのは herdr が `working` のままのときの画面の確かめだけで、`busy` の座席の画面は読む。`--no-screen-fallback` か短い `--timeout-ms` のために公式の状態を一度も読まずに時間切れになったときは、エラーに書くために 1 回だけ読むので、send は `--timeout-ms` より最大で約 3 秒遅く終わりうる。
- (g) resume は、画面が「止まった」(`stopped`)か「Enter だけを求める」(`enter_only`)の claude の座席と director についてだけ、公式の状態を読む。herdr の状態か画面で外れた座席では読まない。

  | 公式の状態 | 画面 | resume |
  | --- | --- | --- |
  | `unreadable`、`idle` | どちらでも | 前と同じ |
  | `waiting` | `stopped` | 打たない(`skipped`) |
  | `waiting` | `enter_only` | 前と同じ(Enter だけを押す) |
  | `busy` | どちらでも | 3 秒あけた 2 回とロックの下の 1 回で画面が同じなら続ける。違えば `skipped` |

  `busy` を一律に断らないのは、Monitor を残したまま API エラーで止まった leader も `busy` と出るはずだからである。ロックの下で初めて `busy` になった座席は `skipped` にする。公式の状態で外れた座席の理由は `claude agents --json:` で始まる。`--dry-run` も公式の状態と 3 秒あけた画面を読み、打たずに終わる。
- (h) `ralph org status --live` の表に `CLAUDE`(公式の状態。claude でない座席は `-`)と `JUDGED_BY`(send と resume が座席を何で判定するか。`claude agents` か `screen`)の列を足した。`--json` の `live` には `claude_state`・`claude_reason`・`judged_by`・`claude_mismatch` が入る(空なら省く)。公式の状態が herdr か画面と食い違う座席の `mismatch:` の行は、何が食い違い、send がその座席をどう扱うかを言う。Monitor を残して手番を終えた座席にも出る(公式は `busy`、herdr は `idle` か `done`)ので、この行があるだけでは異常ではない。
- (i) `ralph doctor` に `Claude seat state (claude agents --json)` の行を足した。send と同じ読み方で一覧を 1 回読み、読めれば pass(セッションの数と、どの `CLAUDE_CONFIG_DIR` で読んだか)、読めなければ warn で、send・resume・`status --live` が herdr と画面だけで判定することを言う。`--strict` でも fail にはしない。期限は 3 秒。`[org].driver_pool` に `claude` がなければ行は出ない。
- (j) 実機の確かめは `docs/evidence/claude-agents-state-live-2026-12-31.md` にある(Claude Code 2.1.358 と 2.1.357、herdr 0.7.5、macOS)。Monitor を残した座席には 15 回すべて届き、下書きのある `busy` の座席、`/config` か許可の画面の座席、手番の途中の座席などには 14 回とも何も打たなかった。残る穴は 3 つある。公式が `idle` の座席は画面を読まないので、人の下書きがあれば、この改訂の前と同じく下書きのあとに打ち、1 つの文として送る。手番の終わりの行が出ない画面は、短い手番を 11 回試して再現しなかった。API エラーで止まった `busy` の座席への resume と、herdr が `working` のままの場面は、実機で確かめていない(`docs/tech-debt/README.md` の「Known gaps of feat/seat-claude-state」)。
- 本文の記述は書き換えない。2026-11-07 改訂 (a) の resume の判定は (g) を、同じ改訂の (b) のロックの下の確かめは (d) と (e) を足して読む。2026-11-12 改訂(fix/send-screen-fallback)の (a) の「`--no-screen-fallback` を付けると、今までの動きに戻る」は、claude の座席では (f) を足して読み、同じ改訂の (b) と (c) は (d) を、(e) の `mismatch:` の行は (h) を足して読む。FR-3 の「追加指示は `send` 動詞経由」と FR-9 の send の記録は、(d) から (f) を足して読む。

### 2027-01-01 改訂(fix/resume-new-screen)

- (a) `ralph org resume` は、Claude Code 2.1.357 以降の画面で止まった座席も続ける(issue #389、計画 `2027-01-01-resume-new-screen`)。規則は `docs/specs/2026-11-07-org-seat-resume.md` の FR-2・FR-3 の改訂(2027-01-01)と FR-5b にある。変わったのは 3 点である。エラーの行の頭の `∷` を読む。空の入力欄に出る薄い字の案内を、人の下書きと見分ける。利用上限の選択画面を Esc 1 回で閉じてから続行の文を打つ。
- (b) 見張りの `usage_limited` が利用上限と読む claude の画面に、4 つ目と 5 つ目の形を足した。4 つ目は、入力欄のすぐ上の再試行の行が、上限の種類と解除の時刻を自分で言う画面である(`✻ Weekly limit reached · retrying in 11s (Jan 6 at 5:16pm) · attempt 1/3`)。手番の中の上限の文は求めず、件の本文にはこの行が出る。5 つ目は、解除が 24 時間より先の上限のあとの選択画面で、本文には罫線の上の上限の行が出る。どちらの座席も stall にはせず、`usage_limited` の件に入れる。時刻のない再試行の行は通信断の再試行なので、今までどおり stall になる。
- (c) 選択画面の座席では、Claude Code 自身の状態は `waiting`(`dialog open`)である。resume は、この理由の `waiting` だけは続けるほうへ進み、Esc のあとに状態を読み直す。2027-01-01 改訂(feat/seat-claude-state)の (g) の表に、次の行を足して読む。

  | 公式の状態 | 画面 | resume |
  | --- | --- | --- |
  | `waiting`(`dialog open`) | 利用上限の選択画面 | Esc で閉じ、状態が `idle` か、画面の変わらない `busy` になれば打つ。10 秒でならなければ `failed`(終了コード 1) |
  | `waiting`(ほかの理由) | 利用上限の選択画面 | 打たない(`skipped`) |

- (d) send も 2 か所だけ変わった。新しい再試行の行を、手番の途中と読む。フォーカスのある pane の入力の候補も、候補と読む。カーソルが重なる先頭の 1 字は薄くならないので、同じ改訂の (e) の「入力欄の文が全部薄い字なら」では、反転した先頭の 1 字を除いて見る。選択画面の座席には、今までどおり打たない。
- (e) 変えていないもの。codex の座席の読み方、前の版の画面の判定、`usage_limited` の件の形と届き方、`ralph org status --live` の画面の欄、見張りが自分では resume を打たないこと。
- (f) 実機の確かめは `docs/evidence/claude-error-screens-live-2027-01-01.md` にある(Claude Code 2.1.358、herdr 0.7.5、macOS)。利用上限は偽の API サーバーで起こしたもので、本物の上限の画面は見ていない。残した穴は `docs/tech-debt/README.md` の「Known gaps of fix/resume-new-screen (#389)」にある。
- 本文の記述は書き換えない。2026-11-07 改訂 (a) の「承認・フォルダ信頼・選択の画面」に何も打たないという文は、利用上限の選択画面を除いて読む。2026-11-13 改訂(feat/watch-usage-limited)と 2026-11-20 改訂(fix/watch-usage-limit-retry)の、利用上限と読む画面の形には (b) を足して読む。

### 2027-01-02 改訂(fix/watch-stall)

- (a) 横断の見張りは、leader の stall を leader の様子で決めるようにした(issue #390、計画 `2027-01-01-watch-stall`)。それまでは、台帳に leader 宛ての event が `[org.watchdog].stall_minutes` のあいだなく、`herdr agent get` の出力が前の周期と同じなら立ち、手番の途中の leader と、TASK の結果を待つ leader にも件が出ていた(`docs/evidence/watch-leader-stall-causes-2027-01-01.md`)。次の表の上から見て、先に当てはまった行で決める。ALERT と受信箱の件には、理由を見出し `CAUSE` で書く。

  | leader の様子 | `CAUSE` | stall が立つとき |
  | --- | --- | --- |
  | 画面が利用上限で止まっているか、解除を待っている | なし | 立たない(org の `usage_limited` に入れる) |
  | 画面が API エラーで止まっている(上限のリセットのあとの Enter 待ちも含む) | `stopped_on_error` | ほかの座席と同じ時計(台帳の leader の最後の event から `stall_minutes`、`agent get` の出力が前の周期と同じ)。待つものがあっても立つ |
  | 手番の途中(herdr が `working` で、`state_change_seq` が変わらない) | `long_turn` | その手番が `[org.watchdog].leader_turn_minutes` を超えたとき |
  | 手番を終え、待つものがある | なし | 立たない |
  | 手番を終え、待つものがない | `idle` | 台帳の leader の最後の event、`agent get` の出力が変わった最後の周期、座席から leader への最後の行の、いちばん遅いものから `stall_minutes` |

- (b) 待つものは、leader が上げて片付いていない QUESTION・BLOCKED・RESULT の件、手番の中で動いているほかの座席(この 2 つは前から)、座席に送った TASK の結果の 3 つ。結果を待つと見るのは、`agent get` が通る座席の今の命の最後の TASK に、あとの STOP がなく、RESULT も REVIEW も座席の agmsg の履歴になく、座席が QUESTION か BLOCKED で leader の答えを待っているのでもないとき。履歴が読めないか TASK の時刻まで遡れないときは、待っていると見ない。その周期に画面が利用上限で止まっていると読まれた座席の結果も、待っていると見ない。その座席には stall も `result_missing` も立たず、`usage_limited` は同じ座席が止まったままなら 1 回しか出ないので、待つと見ると、その件を閉じたあと、止まったままの org から何も届かなくなる。このため、`usage_limited` の件と並んで leader の stall の件も出る(この改訂の前と同じ)。
- (c) `[org.watchdog].leader_turn_minutes`(整数、既定 30、1 以上)を足した。claude の leader は、結果を待っていても、1 つの手番がこの分を超えたら `long_turn` が立つ。codex の leader は手番の中で座席を待つので、(b) の決めで結果を待っているあいだは立てず、届いたあとは、手番の始まりと座席から leader への最後の行の遅いほうから数える(履歴が読めなければ手番の始まりから)。
- (d) 立ったままの stall と `result_missing` は、最後の ALERT の時刻と、その件を resolve した時刻の遅いほうから 30 分で出し直す(leader は新しい件、ほかの座席は leader への ALERT)。ALERT が返事待ちのあいだと、件が open か acked のあいだは出さない。ほかの座席の出し直しは、leader の stall が結果を待つあいだ立たないことの埋め合わせなので、leader が何も待っていない座席(今の命で TASK を受けていない、最後の TASK のあとに STOP を受けた、最後の TASK の RESULT か REVIEW が届いた)では行わず、最初の ALERT だけにする。履歴が読めないか TASK の時刻まで遡れないときと、台帳の TASK_ID が切れて読めないときは、出し直す。leader の stall は、下りてまた立っても、件を閉じたときと同じ様子(同じ `CAUSE` で、resolve のあとに leader の event も、org の `sent` も、座席から leader への行もない。`stopped_on_error` では leader の `agent get` の出力も変わっていない)なら、30 分は件にしない。違う様子なら待たずに新しい件になる。受信箱や履歴が読めないときと、`CAUSE` のない前の版の件のあとも、待たずに出す。
- (e) leader の雛形は、座席の ALERT を受けたら座席の画面を読み、待つと決めたら agmsg で `watchdog` に 1 行返す。見張りは ALERT の時刻よりあとの行を leader の返事とみなし、その ALERT を件にしない。stall と `result_missing` は、leader が結果を待っている座席が止まったままなら 30 分後にまた ALERT が届き、leader は同じことをする。
- (f) 残した穴は 4 つある。1 つ目は、`[org].deadman_minutes` を 1 未満にした場合である。座席の ALERT は件にならず、返事待ちのあいだは送り直しもされない。leader の stall は結果を待つあいだ立たないので、待っている leader と TASK を受けた座席がどちらも止まると、人に何も届かない。`ralph.toml` のひな形と `/org` skill に、1 以上にしておくよう書いた。2 つ目は、座席が `stall_minutes` より短い間隔で動き続け、RESULT を送らない場合で、座席にも leader にも通知が出ない。結果を待つ時間に上限を置くと、長い TASK のたびに誤報になるので、置かない。3 つ目は、herdr が `working` のままで、画面が選択画面か手番の終わりの leader で、`agent get` の出力が変わり続けるあいだは、どの理由でも立たない(この改訂の前と同じ)。4 つ目は、利用上限のほかの API のエラーで止まった codex の leader で、codex の停止の文の表(`resume_screens.go`)にその文がないので、`stopped_on_error` にならない。結果を待つ TASK があれば、座席の `result_missing` が先に届く。
- (g) 変えていないもの。ほかの座席の stall が立つ条件、`result_missing` が立つ条件、liveness・scope_change・`usage_limited` の規則、件の届き方。
- 本文の記述は書き換えない。2026-11-13 改訂(feat/watch-usage-limited)の (a) の「leader の待ちの除外」は (b) の 3 つを指し、同じ (a) の「通信断の文、判断できない画面、読めない画面の座席は、今までどおり stall になる」は、leader では (a) の表で読む。通信断の再試行は「今までどおり stall」という、2026-11-13 改訂(fix/claude-5h-usage-limit)の (b)、2026-11-20 改訂(fix/watch-usage-limit-retry)の (b)、2027-01-01 改訂(fix/resume-new-screen)の (b) の文も同じ(再試行中の leader は手番の途中なので `long_turn` の行になる)。2026-11-07 改訂 (c) の「claude の座席が再試行で待っているあいだは」stall の ALERT を出さないという文は、leader では (c) の分を超えるまでと読む。2026-11-22 改訂(fix/org-result-missing)の (c) の「leader の stall は変えていない」は、その改訂の時点のこと。

### 運用ノート: 既定 codex スラッグの更新手順(2026-09-18、issue #156)

**(2026-11-05 改訂: 既定の `model_pool` はなくなった。既定の codex スラッグは `[org.role_models]` の codex の組(`driver_pool` に claude がないときに使う)にあり、(a) の同時に変える面は `internal/config/role_models.go` の `DefaultRoleModels` と `templates/base/ralph.toml` の `[org.role_models]` のコメントの 2 か所になった。`internal/config/defaults_sync_role_models_test.go` が 2 か所の一致を検査し、下流の直し方は `/org` skill の「役割ごとのモデル」節に書いた。(b) の検証、(c) の 2 段階の配布、(d) の観測の手順は、そのスラッグにもそのまま使える(下流の advisory diff には `model_pool` ではなく `[org.role_models]` の既定のコメントが出る)。(e) は `model_pool` があったころの記録)**

既定 `[org].model_pool` の codex エントリはスラッグ指定で、codex 側のモデル更新で消えうる(2026-09-17 未明に `gpt-6-astra` が `models_cache.json` から数時間消えて復帰した事例あり)。陳腐化の検知は `ralph doctor` の「Org codex model slugs」Check(`internal/cli/doctor_codex_models.go` の `checkCodexModelSlugs`)が担い、既定値の自動更新はしない。メンテナが既定スラッグを外す・置換するときの手順は次のとおり。

- **(a) 同時に変える面**: 既定は 2 面(`internal/config/config.go` の `Default()` と `templates/base/ralph.toml` の `model_pool`)のロックステップで、`internal/config/defaults_sync_test.go` がこの 2 面の値の一致と、テンプレートにキーが書かれていることを検査する。加えて `.claude/skills/org/SKILL.md` の「既定の model_pool」表(`scripts/sync-skills.sh` で `.agents/skills/` を再生成し、`templates/base/.claude/skills/` と `templates/base/.agents/skills/` へ cp した 4 面)、本 spec の 2026-09-16 改訂注記 (c)、既定値をハードコードするテスト(`internal/config/config_test.go`、`internal/org/envelope_summary_test.go`、`internal/cli/org_test.go`)を追従させる。この列挙は閉じていないので、最後に `git grep -n '<旧スラッグ>'` で残存を掃く(`docs/insights/events/`・`docs/reports/`・`docs/plans/archive/` は履歴なので除外)。2026-09-18 時点で列挙の外にある例: `.claude/skills/org/SKILL.md`「前提」節の「プール先頭(claude は `fable`、codex は `gpt-6-astra`)」の記述(4 面)、`templates/base/ralph.toml` の `[org.roles]` コメント例。どのゲートも捕まえない(lock-step test は値、sync 系は写し同士、doctor は cache との比較)。
- **(b) 検証**: `./scripts/run-verify.sh`(`defaults_sync_test` と `check-sync.sh` / `check-skill-sync.sh` を含む)と `ralph doctor` が pass すること。
- **(c) 配布は 2 段階**: `/release` でタグを切ったあと、下流は **まずバイナリを更新**(`brew update && brew upgrade ralph`、または各自のインストール経路)し `ralph version` で新バージョンを確認してから、**その後** `ralph upgrade` で core(skill・`ralph-config.sh`)を置換する。`ralph upgrade` は `cmd/ralph/main.go` が `scaffold.EmbeddedFS` に注入した「今入っているバイナリの」埋め込みテンプレートを適用するため、バイナリ更新を飛ばすと旧既定・旧 core のまま成功したように見える。seed-once の `ralph.toml` はどちらの段階でも更新されないが、`ralph upgrade` は埋め込みテンプレートのハッシュが記録と異なる seed ファイルについて advisory diff を `docs/reports/upgrade-*.md` に出す(`internal/upgrade/replaceplan.go` の `AdvisoryEntry`)ので、下流では新しい既定 `model_pool` がその diff として見える。下流運用者はそれを入口に `/org` skill の「既定の model_pool」節の手順で自分の `model_pool` を直す。
- **(d) 観測手順と消失の判定基準**: `checkCodexModelSlugs` はローカルの `models_cache.json` を読むだけで更新はしない(書き込み時刻 `cache written <UTC>` と、24 時間より古い場合の stale 注記は Detail に出る — issue #159)。観測は毎回 **cache を更新してから** 行う — `codex exec --sandbox read-only 'echo ok' </dev/null` 等で codex を一度起動(codex 起動で cache が書き直され mtime が進む。2026-09-18 に確認)→ `ralph doctor` の Detail に出る `cache written`(UTC 表記。JST なら +9 時間)が観測時刻に更新されていることを確認する(`stat` でも可)。更新直後なら同じ Detail の `<age> ago` が `0m` になるので、時差を考えずに済む → issue #156 のコメントに「日時 / cache mtime / `codex --version` / モデル数 / 既定の codex スラッグの有無 / doctor 結果」を記録する。mtime が更新されていない観測は不成立(inconclusive)として数えない。一時的な消失と区別するため、更新済み cache で 2 週間連続して消えたままなら既定から外す(または後継スラッグへ置換する)判断に入り、迷う場合は 4 週間まで観測を延長する。それ未満では外さない。
- **(e) 2026-10-02 の `gpt-5.5` 除外(issue #156)**: メンテナの判断で codex `gpt-5.5` を既定から外した(既定は claude 4 + codex 4 の 8 エントリ)。#156 の観測で、2 回目(2026-09-25)に退役予告(移行先 `gpt-5.6-sol`、2026-10-14)が付き、3 回目(2026-10-02)には予告が消えて説明が "Legacy coding model." のままだった。(d) の「2 週間連続の消失」は cache からスラッグが消えた場合の基準で、今回は退役予告と "Legacy" の表示を理由にした判断なので、それを待っていない。`gpt-5.5` を既定に含むリリースはない(この変更の時点で最新のタグは v5.1.0 で、既定に入れた 3f9b4a01(2026-09-16)を含むタグはなかった。v5.1.0 の既定は claude `opus`/`sonnet`/`haiku` の 3 つだけ)。次のリリースで下流が見る変更は、v5.1.0 の 3 エントリから claude 4 + codex 4 への拡張で、外れるエントリはない。この除外で影響を受けるのは、2026-09-16 からこの変更までの main をソースからビルドした人だけで、`[org.roles]` で `gpt-5.5` を指定して `model_pool` を省略した設定は検証エラーになり、`ralph org` の動詞が(`status` / `stop` / `disband` を含めて)止まる。既定のプールのまま `spawn` / `start` に `--model gpt-5.5` を渡していた場合は、その呼び出しが `org: model "gpt-5.5" not in [org].model_pool for driver "codex"` で拒否される(座席の teardown が止まる話ではない)。復旧の手順(版に依存しない。直すか、直したコピーを `--config` で渡す)は `/org` skill の「既定の model_pool」節(2026-11-05 から「役割ごとのモデル」節)に書き、復旧の経路は `internal/cli/org_test.go` の `TestOrgStatus_ConfigFlagRecoversFromARalphTomlThatFailsToLoad`(2026-11-05 の改訂の前は `TestOrgStatus_ConfigFlagRecoversAfterDefaultPoolDropsRoleModel`。今は `[org.role_models]` のキーが欠けたエントリで確かめる)が確かめる。`.codex/config.toml` の `model = "gpt-5.5"` は codex CLI 自体の既定のモデルで `model_pool` とは別の設定なので、この判断の対象外(この文は #196 の時点の記録。その設定は 2026-10-02 に別の変更で `gpt-5.6-sol` に変わった。#156)。

## Background and problem

### Current state

- 実行面が標準フロー(セッション内サブエージェント)と Ralph Loop(`ralph-orchestrator.sh` + `ralph-pipeline.sh` によるバッチ `claude -p` 並列)の二軸に分かれ、タスクごとに人間がフローを選択している。
- Ralph Loop はバックグラウンドサブシェル + PID ファイル + 5秒ポーリングで動き、稼働中エージェントへのライブチャネルがない。エージェント間通信はサイドカーファイルのみで、スライス間の契約変更を伝える手段がない。
- `run_agent` の `claude -p` 呼び出しにはターン単位のタイムアウトがなく、ハングはスライス全体のタイムアウト(既定30分)まで検出されない。進捗検知は `check_stuck()`(3イテレーション無コミット)のみ。
- 組織編成(何体を、どのモデルで、どう分担するか)がスクリプトの静的構造に固定されており、タスク特性に応じた柔軟な編成ができない。
- `codex exec` はモデル引数を無視するため、Codex 側座席のモデルを ralph から指定できない。

### Desired state

- 人間はエンベロープ(使用可能モデルプール・座席上限・予算)を ralph.toml に定義して Lead を起動するだけ。Lead がタスクを分類し、herdr pane 上の常駐対話セッションとして座席を spawn し、agmsg で統括する。
- 座席は対話セッションなので、走行中のステアリング・herdr の blocked 検知・人間の pane 介入・座席内サブエージェント fan-out が全て可能になる。
- モデル選定は「人間がプールを定義し、Lead がプール内でタスクごとに動的選択」の二層。対話セッション起動なので `codex --model` も効く。
- 品質ゲート(verify / test / cycle cap / budget **(2026-09-16 改訂で撤去)**)は hook と動詞バリデーションで LLM 迂回不能に執行され、全編成・全判断が org manifest と receipts に自動記録される。
- LLM を全部止めても、機構層だけで安全停止と状態説明ができる。

## Requirements

### Functional requirements

- [ ] **FR-1 `ralph org` 動詞セット**: `spawn` / `send` / `wait` / `read` / `stop` / `status` / `disband` を冪等な決定論実装で提供する。`spawn` は 1 コマンドで herdr pane 作成 → worktree 用意 → agmsg チーム参加 → 役割プロンプト投入 → エンベロープ検証を完了する。プール外モデル **(2026-11-05 改訂で撤去: `--model` に許可リストはなく、文字の規則だけを検査する)**・座席上限超過・スコープ違反は動詞のバリデーションで拒否し、receipts に記録する。ただし、spawn が途中で止まった座席(最後の state event が `spawn_started` か `spawn_step`)の打ち直しをエンベロープ・permission・`--scope` の検査で断るときは、`rejected` も receipt も書かない。`rejected` を書くと座席が pane の id を持たない記録で終わり、`stop` も次の spawn も途中の spawn の pane を探さなくなるためである(`--dry-run` は今までどおり記録する)。
- [ ] **FR-2 `[org]` エンベロープ設定**: `model_pool`(`{ driver, model }` の組。model は `claude --model <名>` / `codex --model <名>` に渡す CLI ネイティブ名)、`driver_pool`、`[org.roles]`(役割別許可プール) **(2026-11-05 改訂で撤去: `model_pool` と `[org.roles]` は `[org.role_models]` に置き換えた。2026-11-05 改訂 (a))**、`max_seats`、budget(座席別/タスク全体の wall-clock 上限、fix ラウンド上限) **(2026-09-16 改訂で撤去)**を定義できる。config.go(struct / `Default()` / `Load()`)・`templates/base/ralph.toml`・`scripts/ralph-config.sh` **(2026-10-28 #273 で `agmsg_home` のほかは照合から外し、config.go と `templates/base/ralph.toml` の 2 面にした)** **(2026-10-30 #276 で `agmsg_home` も `scripts/ralph-config.sh` から外した。そこに [org] の既定はなくなり、照合は config.go と `templates/base/ralph.toml` の 2 面だけ)** のロックステップを維持し、`defaults_sync_test.go` を更新する。`ralph doctor` は全プールエントリを起動プローブし、無効なモデル ID を警告する。 **(2026-11-05 改訂で変更: `--probe-models` は `[org.role_models]` の組を重複なしで起動する)**
- [ ] **FR-3 座席 = 常駐対話セッション**: 座席は herdr pane 内の対話 CLI セッション(`claude --model <名>` / `codex --model <名>` 直接起動)。初期プロンプトは起動引数で渡し、追加指示は `herdr agent wait --until idle` を挟んだ `send` 動詞経由とする。**(2026-11-12 改訂で変更: herdr の待ちが時間切れになったとき、claude か codex の座席は画面が入力待ちと確かめられれば打つ。2026-11-12 改訂 (a)〜(c))**座席内部での Task サブエージェント fan-out は座席の裁量。
- [ ] **FR-4 agmsg スター型プロトコル**: identity は `lead` / `scout-<n>` / `impl-<slug>` / `reviewer` / `qa` / `watchdog`。typed message(`TYPE: TASK | RESULT | QUESTION | REVIEW | DECISION | BLOCKED | CONTRACT | HEARTBEAT | STOP`、`TASK_ID`、`EVIDENCE` はコミット SHA / ファイルパス / レポートへのポインタのみ)。impl 間の直接通信は CONTRACT のみ、lead 経由。プロトコルは `/org` skill と `.claude/rules/` に明文化する。 **(2026-10-04 改訂で変更: identity は `leader`、`qa` は撤去)**
- [ ] **FR-5 Lead**: 現セッション昇格(`/org` skill)と headless 起動(`ralph org start "<task>"`)の両対応。エンベロープ内で完全自律編成(人間の編成承認なし)。実装は原則座席へ委譲(火消しは可)。解散判断・レビュー裁定・最終確認・最終責任を所掌。stop / replan の実行判断は Lead が持つ。座席 0 のソロ実行(herdr / agmsg を使わない自明な小修正)を許容する。
- [ ] **FR-6 開発ハーネス `/plan` の存続と Lead 自律計画立案の並存**(適用範囲確定 — PR⑤ 計画時のユーザー確定判断。FR-11 の撤去範囲注記と整合): `/plan` スキルは廃止しない。標準フロー(開発ハーネス)の一部として存続し、人間対話による曖昧要求の言語化(`/spec`)からタスク分解・計画作成(`/plan`)までを従来通り担う。org runtime 経由で自律編成されるタスクでは、`/plan` を介さず Lead 自身がタスク分解・計画立案を行う — これは `/plan` の廃止ではなく、org runtime という別実行面における Lead 自身の業務である。Lead が立てた計画アーティファクト(目標・分解・受け入れ条件・座席割当)は監査用に自動生成され `docs/plans/` に記録される(人間承認なし)。`/spec` は曖昧な要求の言語化フェーズとして両実行面で共通に存続する。
- [ ] **FR-7 新品質パイプライン(4フェーズ)**: ① impl 座席が退出チェック(スコープ内・コミット境界・verify / test のローカル通過)付きで RESULT 報告 → ② QA 座席が `run-static-verify.sh` / `run-test.sh` を実行・解釈し QA レポート作成 → ③ reviewer 座席が独立レビュー(diff 品質+仕様適合を統合。入力は要求・AC・diff・QA レポートのみ。逆 CLI 要件は撤廃し `[org.roles].reviewer` プールから選定 **(2026-11-05 改訂で撤去: reviewer の driver とモデルは `[org.role_models].reviewer`)**)→ ④ lead 裁定(fix ラウンド既定 2、上限はエンベロープが執行 **(2026-09-16 改訂で撤去)**)→ doc-maintainer を on-demand spawn → lead 最終確認 → PR。旧 6 フェーズ(self-review / verify / test / sync-docs / cross-review / pr)はこの新順序に置換される。ゲートは hook で LLM 迂回不能とする。 **(2026-10-04 改訂で 3 段に変更)** **(2026-10-27 改訂で ① と ② の検査を変更)**
- [ ] **FR-8 Watchdog 二層**: パルス層(決定論タイマー、既定 30 秒: heartbeat 途絶 / プロセス生存 / budget / スコープ外変更 / ラウンド cap **(2026-09-16 改訂で撤去)**。ハードリミット超過は判断を経由せず自動遮断)+ ウォッチャー層(パルス層トリガーのオンデマンド LLM 判定: 意味判定トリガー検知時のみ `claude -p` を非同期 single-flight で 1 回起動し、パルスを塞がない。循環議論・役割逸脱・偽進捗の意味判定)。常駐 LLM 座席ではなくオンデマンド起動とすることで、常駐コストゼロ・判定器ハングは次回起動で回復する(PR④ `feat/org-runtime-watchdog` の設計決定、`docs/plans/active/2026-08-02-org-runtime-watchdog.md` の Design decisions 参照)。通知は Lead 宛。デッドマン条項: 異常主体が Lead 自身、または Lead が通知に N 分無応答の場合のみ人間へエスカレーション(端末 + PushNotification)。**(2026-11-13 改訂で追加: パルス層の条件に、org の座席が利用上限で止まった org の条件 `usage_limited` を足した。この条件は Lead の応答を待たずに、立った周期のうちに受信箱の件になる。2026-11-13 改訂 (a)〜(c))** **(2026-11-22 改訂(fix/org-result-missing)で追加: パルス層の条件に、TASK の RESULT を送らずに入力待ちの座席の `result_missing` を足し、その時計が回るあいだ、その座席の stall は立てない。同じ改訂の (a)〜(c))**権限は PAUSE / REPLAN 要求 / 通知のみ。
- [ ] **FR-9 監査証跡**: org manifest(`.harness/state/org/manifest.jsonl`)へ全 spawn / send / stop / disband / 遮断イベントを動詞が自動追記(Lead の自己申告に依存しない)。全イベントに `org_id`(実行単位の名前空間)/ `seat_id` / `worktree` を必須フィールド化し、`max_seats` 集計・status・disband は同一 `org_id` 内に限定する。dry-run イベントは `dry_run: true` を刻印し既定で集計から除外する。spawn は saga(`spawn_started` → `spawned` / `spawn_failed` + 補償記録)として記録する。pane を作ったあとの step が失敗した spawn は、補償としてその pane に C-c を送ってから `herdr pane close` を打つ(どちらも 1 回 10 秒の期限)。閉じられた(herdr が pane を知らないときを含む)ときだけ `spawn_failed` を書き、閉じられなかったときは `spawn_failed` の代わりに state でない event `spawn_close_failed` を書いて座席を active のまま残す。`ralph org stop` が `stop_failed` のあとと同じく、記録した pane を閉じて拾う。同じ座席の spawn は座席ごとのロックで重ならない(あとから打った spawn は何も書かずに断る)。前の spawn の途中で止まった座席の補償は、記録した pane の label を確かめてから C-c と close を打つ。完了時に編成履歴を `docs/reports/` へ成果物化。model receipts は `commanded_model` / `reported_effective_model` / `honored: true|false|unknown` の三値とし、`true` はドライバ観測による確認がある場合のみ記録する(codex 座席は codex の session 記録の `turn_context.model` を観測する。claude 座席は未観測で `unknown`。#165)。insights スキーマを拡張(リードタイム、初回 CI 成功率、レビュー往復数、人間介入数、座席数、停滞率)。
- [ ] **FR-10 `/org` skill**: 動詞の使い方、編成パターン(Solo / Leaded / Parallel の型)、agmsg プロトコル、スター型規約、budget 作法 **(2026-09-16 改訂で撤去)**、役割プロンプト雛形を収録。`.agents/skills/` ミラーを `sync-skills.sh` で同期し、Codex 座席からも参照可能にする。
- [ ] **FR-11 Ralph Loop 自律実行系の完全撤去**(段階移行なし・PR 系列の最終 PR で一括削除。**適用範囲確定(PR⑤ 計画時のユーザー確定判断)**: 撤去対象は Ralph Loop の自律実行系のみ。標準フロー開発ハーネス skill 群(`/spec` `/plan` `/work` `/self-review` `/verify` `/test` `/sync-docs` `/cross-review` `/pr`)は org runtime と並存する開発ハーネスとして存続する — org の reviewer/qa 座席がこれらの検証スクリプト/skill を実行する関係でもあるため): `ralph-orchestrator.sh`、`ralph-pipeline.sh`、loop-init、旧 shell CLI の loop 系コマンド、`/loop` スキル(4 面ミラー)、loop 系テンプレート・レシピ・rules 節、`internal/ui` の Bubble Tea TUI(ライブビューは herdr に委譲)、`internal/state` のスライス/checkpoint リーダー、`internal/action` retry/abort。`ralph status` は org manifest を読むテキスト座席ビューに書き換える。`run-static-verify.sh` / `run-test.sh` / `ralph-worktree.sh` / driver 起動ロジックは標準フロー・QA 座席・動詞側の双方で存続利用する。 **(2026-10-04 改訂で変更: QA 座席は撤去し、ゲートのスクリプトは reviewer 座席が実行する)** **(2026-10-05 改訂: `/work` は `/implement` に改名)**

### Non-functional requirements

- [ ] **安全不変条件**: 全 LLM を停止しても、機構層(動詞 + manifest + receipts)だけで全座席の状態説明と安全停止ができる。
- [ ] **予算執行の決定論性** **(2026-09-16 改訂で撤去)**: budget の床は wall-clock・座席数・ラウンド数で機構が厳格執行。トークン量は receipts / セッションログから best-effort 計測し insights に記録(遮断条件にはしない)。
- [ ] **依存関係**: herdr / agmsg は ralph の必須依存とし `ralph doctor` で検査。座席 0 のソロ実行のみ両ツールなしで動作。
- [ ] **パリティ維持**: `templates/base/` と ルート設定、`.codex/` と `templates/base/.codex/`、`.claude/skills/` と `.agents/skills/` の各同期ゲート(`check-sync.sh` / `check-skill-sync.sh`)を org runtime 対応後も green に保つ。
- [ ] **ドキュメント整合**: AGENTS.md / CLAUDE.md / README / `docs/quality/definition-of-done.md` / rules / recipes を新アーキテクチャに全面改稿し、旧フロー参照をゼロにする。

## Acceptance criteria

- [ ] Given エンベロープにないモデル、when Lead が `ralph org spawn` を実行、then 機構がエラーで拒否し、receipts に `honored=false` 相当の拒否記録が残る(spawn が途中で止まった座席の打ち直しは何も記録しない。FR-1)。
- [ ] Given `max_seats` に達した状態、when Lead が追加 spawn、then 拒否され manifest に記録される。
- [ ] Given 座席の wall-clock budget 超過、when パルス層が検知、then LLM の判断を経由せず座席が遮断され、manifest に遮断イベントが記録され、Lead に通知される。**(2026-09-16 改訂で撤去)**
- [ ] Given Lead が watchdog 通知に N 分無応答、when デッドマン条項発動、then 人間へ通知が届く。
- [ ] Given `codex` driver の座席、when spawn 時にプールのモデル名を指定、then `codex --model <名>` で起動され receipts の `effective_model` が一致する(`honored=true`)。
- [ ] Given impl 座席の RESULT、when QA 座席のゲートが fail、then reviewer 座席にレビューが渡らず impl に差し戻される(lead 経由)。 **(2026-10-04 改訂で変更: ゲートは reviewer 座席の最初の手順になった)**
- [ ] Given fix ラウンドが上限到達、when reviewer が追加 findings を報告、then 自動再ラウンドは発生せず lead 裁定に移る。**(2026-09-16 改訂で撤去)**
- [ ] Given 全 LLM 停止、when `ralph org status`、then 機構層だけで全座席の状態と証跡が表示される。
- [ ] Given 最終 PR マージ後、when `grep -r "ralph-orchestrator\|ralph-pipeline\|RALPH_LOOP_DRIVER" --include="*.sh" --include="*.go" --include="*.md"`、then 参照ゼロ(履歴・アーカイブ除く)。
- [ ] Given `ralph doctor`、when プールに無効なモデル ID がある、then 警告が出る。

## User stories

1. As a 開発者, I want to 一行のタスクを Lead に渡すだけで最適な編成が自律的に組まれる, so that フロー選択・編成承認・進捗監視のタスクから解放される。
2. As a 開発者, I want to herdr で全座席のライブ pane を観測し必要なら介入する, so that ブラックボックスなしに自律実行を信頼できる。
3. As a テックリード(人間), I want to ralph.toml でモデルプールと予算の上限を定める, so that コストと使用モデルの最終統制を保ったまま Lead に編成を委譲できる。
4. As a Lead LLM, I want to 冪等な `ralph org` 動詞で座席を操作する, so that pane 操作の失敗モードを再発明せず編成判断に集中できる。
5. As a 監査者, I want to org manifest と receipts で「誰が・何を・どのモデルで・何を根拠に」を追跡する, so that 事後に全判断を説明できる。

## Constraints

### In scope

- `ralph org` 動詞セット、`[org]` エンベロープ、常駐座席、agmsg プロトコル、Lead 自律編成、新品質パイプライン、Watchdog 二層、org manifest / receipts / insights 拡張、`/org` skill、旧系撤去とドキュメント全面改稿。
- driver は `claude` / `codex` の 2 種。

### Out of scope

- トークン厳格計測・コスト(USD)換算による予算執行(best-effort 記録のみ)。
- claude / codex 以外のドライバー(gemini 等。herdr は 20 種対応だが将来拡張)。
- マルチリポジトリ組織、Web ダッシュボード、Slack 通知(将来拡張)。
- agmsg / herdr 自体への上流コントリビュート。
- `/spec` スキルの改修(存続、現行のまま)。

## Impact

| Target | Impact | Severity |
|--------|--------|----------|
| `scripts/ralph-orchestrator.sh`(1722行)/ `ralph-pipeline.sh`(1420行)/ loop-init / 旧 shell CLI loop 系 | 削除 | CRITICAL |
| `scripts/ralph-cli-driver.sh` | 起動ロジックを org 動詞へ転用・改修 | HIGH |
| `scripts/ralph-config.sh` | `RALPH_LOOP_*` / `RALPH_MAX_*` → `[org]` 系へ全面置換 | HIGH |
| `internal/config` | Loop 構造体 → Org 構造体、ロックステップテスト書き換え | HIGH |
| `internal/ui`(Bubble Tea TUI)/ `internal/state` スライスリーダー / `internal/action` | 削除(`ralph status` は座席ビューに書き換え) | HIGH |
| `internal/watcher` / `internal/insights` | org manifest 監視・新スキーマ対応 | MEDIUM |
| `.claude/skills/`(work / loop / cross-review / self-review ほか)+ `.agents/skills/` ミラー | 削除・`/org` 新設 | HIGH |
| `.claude/agents/` pipeline サブエージェント定義 | 削除(役割プロンプトへ移行) | MEDIUM |
| `.claude/rules/`(post-implementation-pipeline / subagent-policy / model-routing) | 全面改稿 | HIGH |
| AGENTS.md / CLAUDE.md / README / recipes / templates / `docs/quality/` | 全面改稿 | HIGH |
| `templates/base/` + `.codex/` パリティ | `[org]` 設定・`/org` skill の追従 | MEDIUM |

## Dependencies

- **herdr**(必須依存): pane / workspace 管理、`agent start/wait/get`、`pane read/send-text/wait-output`。scriptable CLI を確認済み。
- **agmsg**(必須依存): SQLite ベースのチームメッセージング。monitor / turn / both 配送。Codex monitor bridge は β(孤児スレッド既知問題)のため Codex 座席は turn を既定とする。
- `gh` CLI、既存の `run-static-verify.sh` / `run-test.sh` / `ralph-worktree.sh`。

## Research findings

### Codebase analysis

- 全エージェント呼び出しは `run_agent`(`ralph-cli-driver.sh:245`)に集約されており、org 動詞への転用点になる。`claude -p` にターン単位タイムアウトはない。
- オーケストレーター↔スライス間の通信はファイルシステム + PID 生存確認のみ(`check_slice_status`)。スライス間通信は存在しない。
- 設定は config.go / `templates/base/ralph.toml` / `ralph-config.sh` の 3 面ロックステップで `defaults_sync_test.go` が執行。shell エントリポイントは toml を読まないため env が唯一の普遍チャネル。
- 観測面は完全にファイルポーリング(`internal/state` + fsnotify)。TUI はスライス前提の 5 ペイン構成。
- receipts(requested / effective / honored)と insights イベントの流儀が確立済みで、org でもそのまま拡張できる。

### Best practices

- Anthropic のオーケストレーター・ワーカーパターン: 独立コンテキストで探索し Lead が統合。コーディングは調査より並列化しにくい。
- Claude Code Agent Teams: Lead + 独立 teammate + 共有タスクリスト + メッセージ機構の中央集約型。
- OpenAI: 並列は読み取り中心から。複数エージェント同時書き込みは競合注意。
- マルチエージェント失敗研究: 役割逸脱・過剰調整・終了条件不認識が主要因 → スター型・typed protocol・有限ラウンド・二層 Watchdog で対処。
- agmsg は「not a task manager」(README 明記)→ 正本は manifest / git / reports に置き、agmsg は通知専用。

### Alternatives considered and trade-offs

| Option | Pros | Cons | Adopted |
|--------|------|------|---------|
| 座席 = `claude -p` バッチ(旧設計) | 再現性・再開性が高い | agmsg monitor 無意味・ステアリング不可・herdr の価値半減 | No |
| 座席 = 常駐対話セッション | ステアリング・介入・座席内 fan-out・`codex --model` 有効 | コンテキスト常時保持コスト → budget で統制 **(2026-09-16 改訂で撤去)** | **Yes** |
| Lead が herdr 生コマンドを直接操作 | 実装最小 | send-text の脆弱性を LLM が毎回再発明 | No |
| 決定論的動詞セット + LLM 編成判断 | 柔軟性と信頼性の両立 | 動詞セットの実装コスト | **Yes** |
| reviewer 逆 CLI 固定(現行) | モデル異種性を機械的に保証 | 独立性の本質はコンテキスト分離。プール制で人間が選択可能 | No |
| Watchdog LLM 単層 | 意味的異常も検知 | LLM 共倒れ・被説得リスク | No(二層採用) |
| 段階的移行(旧 Loop 併存) | リスク低減 | 二重保守。ユーザー判断で完全リプレース | No |
| 編成の人間事前承認 | 統制強い | 人間タスク最小化方針に反する。エンベロープ+監査+デッドマンで代替 | No |

## Security considerations

- **越権防止**: プール外モデル・座席上限は LLM から見えない機構層(動詞バリデーション)で拒否する。エンベロープの壁は判断対象にしない。スコープ外書き込みは PR② 時点では spawn `--scope` の manifest 記録+役割プロンプト指示+スモークでの前後 `git status` 検査に留め、**決定論的検知は PR④ の Watchdog パルス層に一本化**する(PR② 計画で確定した境界変更)。
- **agmsg 経由のインジェクション**: 座席は他座席からのメッセージを指示ではなくデータとして扱う規約を役割プロンプトと `/org` skill に明記。EVIDENCE はポインタのみとし、シークレットや長文コンテキストをメッセージに載せない(`git-commit-strategy.md` の safe-quoting 原則を send 動詞にも適用)。
- **自律座席の権限**: 座席の permission mode / sandbox は現行 `RALPH_PERMISSION_MODE` / codex sandbox 設定の流儀を継承し、エンベロープで指定可能にする。
- **デッドマン経路の完全性**: 人間エスカレーションはパルス層(決定論)からのみ発火し、LLM が抑止できない。 **(2026-10-23 の注: 見張りが見るすべての org で、見張りの escalation は受信箱の ALERT の件になる。director が有効で見張りが仕事を受け付けているときは、director が resolve すると人に届かない。上の 2026-10-07 の注のとおり後継の仕様が優先し、その読み方は `docs/specs/2026-10-07-org-multi-org-director.md` の FR-6 の注「試行の所見 F6 と F13 の直しで決めたこと」に書いた)**

## Open questions

- `ralph org` 動詞の実装言語(Go サブコマンド vs shell)— /plan で決定。
- デッドマン条項の N 分既定値(暫定 10 分)と通知チャネルの設定面。
- agmsg メッセージスキーマの厳密なフィールド定義(プロトコルバージョニング含む)— /plan で確定。
- 座席の worktree 割当粒度(impl 座席のみ worktree 必須か、QA / reviewer は統合ブランチ read-only チェックアウトで足りるか)。 **(2026-10-04 改訂で QA 座席は撤去)**

## References

- herdr: https://herdr.dev/ / https://herdr.dev/agent-guide.md / https://herdr.dev/docs/cli-reference/
- agmsg: https://github.com/fujibee/agmsg / https://github.com/fujibee/agmsg/blob/main/docs/codex-monitor-beta.md
- Anthropic multi-agent research system / Claude Code Agent Teams、OpenAI parallel agents guidance(設計議論で参照)
- 内部: `.claude/rules/post-implementation-pipeline.md`、`.claude/rules/model-routing.md`、`.claude/rules/subagent-policy.md`(いずれも本仕様で改稿対象)
- 設計議論: 2026-07-29〜2026-08-01 チャットセッション(v1 保守設計 → v3 org runtime 確定)
