# レビュー 4 回目: watch-stall の `/director` の直し(TASK review-s5-fix-2)

- 日付: 2027-01-02
- レビューした座席: reviewer(claude、opus)
- HEAD: 01ec73de07b5d0c6dd69c29a6f9b6c0f9f3b235a
- BASE: a055cff2f03ccbc6b2cb4db2667be8019aaeea45(origin/main との merge-base)
- 計画: `docs/plans/active/2027-01-01-watch-stall.md`(sha256:a0628d5f443b)
- 対象: 01ec73de だけ
- GATE: pass(`./scripts/run-static-verify.sh`、終了コード 0、記録は `docs/evidence/verify-2027-01-01-184324.log`)
- 所見: CRITICAL 0、HIGH 1、MEDIUM 0、LOW 0
- Merge: 文の直しはこれでよい。H1 を片付けてから main を取り込む

前回の M1 と L1 は直っている。ただし、最後の 2 コミットの作者が `t <t@example.com>` になっている。原因はこの枝の外にある。

## 所見

### H1(HIGH): ユーザー全体の git 設定が書き換わり、最後の 2 コミットの作者が違う

17ba76a4(03:39)と 01ec73de(03:42)の作者とコミッターが `t <t@example.com>` になっている。eca84abf(03:35)までは `hiroki-yoshioka` と GitHub の noreply のアドレスだった。

`~/.config/git/config` の値が変わったためである。`org-runtime-check` の worktree で動く session が、03:39:25 から 03:44:18 までに `git config --global` を 6 回打っていた。`HOME` を使い捨ての場所に移してから打っているが、書き込みは本人の設定に届いている。

| 鍵 | 今の値 | 影響 |
|---|---|---|
| `user.name`、`user.email` | `t`、`t@example.com` | この Mac のどのリポジトリでも、コミットの作者が違う名前になる |
| `core.hooksPath` | `/dev/null` | リポジトリの `.git/hooks` が動かない。この repo では `commit-msg` が飛ばされる |
| `init.defaultBranch` | `main` | 前の値は分からない |

- この枝は origin にまだないので、push の前なら作者を直せる。直すと SHA が変わる
- `~/MyDev/github.com` の下のほかのリポジトリに、この作者のコミットはなかった
- フックが飛ばされた 2 コミットも、ゲートの branch の secret scan は通っている(a055cff2..01ec73de、clean)
- 私は設定を直していない。前の値を全部は知らず、その session が動いているあいだは、直してもまた書き換わるためである

順番は、その session の書き込みを止める、本人の設定を戻す、2 コミットの作者を直す、main を取り込む、がよい。設定を戻すのは人の判断になるので、director に上げることを勧める。

## 前回の所見の直り

| 前回の所見 | 判定 | 確かめ方 |
|---|---|---|
| M1 leader も上限で止まると次の知らせが来ない | 直った | leader が `SEATS:` に並ぶ場合と並ばない場合を分けて書いてある。下の筋書きと合う |
| L1 note に座席の名前を書くとは言っていない | 直った | `--note` に書くものに、止まった座席の名前が入った |

HEAD の写しで 300 分流した。implementer は 2 分に上限で止まり、件は出て 5 分で閉じる。Enter を待つ画面へは 120 分に変える。

| 筋書き | 出た件 |
|---|---|
| leader は並ばず、手番を終えて待つ | leader の stall(`idle`)が 18 分、53 分、そのあと 35 分ごと |
| claude の leader も並び、上限の文のまま | 27 分のあと、300 分まで何も出ない |
| claude の leader も並び、選択画面のまま | 同じ |
| codex の leader も並び、上限の文のまま | 同じ |
| leader も並び、leader だけ Enter を待つ画面に変わる | 121 分に `stopped_on_error`、そのあと 35 分ごと |
| leader も並び、全員が Enter を待つ画面に変わる | 同じ。implementer の `result_missing` も出る |

足した条件「画面が上限の文のままなら」は合っている。実装者の説明のとおり、Enter を待つ画面に変わった leader には、次の周期に `stopped_on_error` の件が届く。上限の文ではなく選択画面で止まった leader にも件は来ないが、この skill は選択画面の座席をほかの止まった座席と同じに扱うと書いているので、読み違いにはならない。

写しは 4 つとも同じ中身だった。

## 確かめていないこと

- `go test ./...` の全体。TASK の CHECKS に入っていない。この 1 コミットに Go の変更はない
- `git config --global` の書き込みが、移した `HOME` ではなく本人の設定に届いた理由。`GIT_CONFIG_GLOBAL` か `XDG_CONFIG_HOME` が本人の場所を指していたと推測しているが、その session の環境変数は見ていない
- ユーザー全体の git 設定に、上の 4 つの鍵のほかにも変わったものがあるか
