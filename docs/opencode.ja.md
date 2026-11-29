# OpenCode v2 Workflow Support

[English](opencode.md) · [対応表](../README.ja.md)

## 導入と探索先の照合

有効化前に対象プロジェクトで実効スキルパスを確認します。次の確認例では `jq` でパスを URL エンコードします。ユーザーとプロジェクトの `.opencode`、`.claude`、`.agents` のスキル、設定の `skills` ソースも確認してください。旧 nstack の登録を自分で外すか、探索対象外に退避します。特に旧チェックアウトやスナップショットを指す明示的な `skills` は優先されます。無関係な設定や Codex 側の管理先はそのままにします。

```sh
location="$(jq -nr --arg directory "$PWD" '$directory|@uri')"
opencode api get "/api/skill?location%5Bdirectory%5D=$location" | jq -r '.data[] | [.id,.path] | @tsv'
```

```sh
(
  set -e
  config_dir="${XDG_CONFIG_HOME:-$HOME/.config}/opencode"
  snapshot="$(nstack --version)"
  snapshot="${snapshot##*sha256:}"
  nstack install --harness opencode --home "$config_dir" stage "$snapshot"
  nstack install --harness opencode --home "$config_dir" activate "$snapshot"
)
```

OpenCode は `skills/nstack-managed` を標準探索します。リンクは `nstack/snapshots` 内の完全なスナップショットを指します。更新は新しい ID、切り戻しは以前の完全な ID を有効化します。指定先では直下の Markdown も含め同じ ID の競合を拒否し、他の探索先や設定は変更しません。明示的な `skills` やユーザー・プロジェクト両方への配置などで同じライブラリを重複登録しないでください。

新しい場所で探索を確認します。OpenCode 2.4.2 で読み込み済みの対象プロジェクトだけを更新する場合は、サーバーの `/openapi.json` に場所を指定できる `debug.location.evict` があることを確認してください。対象が待機中に、プロジェクトのルートから上の確認で設定した `location` を使って次を実行します。2.4.2 の `/reload` と `POST /api/location/reload` は**すべての読み込み済みの場所**を更新し、クエリに場所を付けても対象を限定できません。

```sh
opencode api delete "/api/debug/location?location%5Bdirectory%5D=$location"
```

探索の完了を待ち、上の確認コマンドを再実行します。26件の ID がそれぞれ一度だけ現れ、有効スナップショット内の対応ファイルを指すことを確認します。パスが異なる場合は利用前に競合する探索先を解消してください。

## ロールと直列ワークフロー

1. `@setup-nstack` で探索先、ロール、モデル、アクセスを確認し、観測可能な受け入れ条件を添えて `@natori-mode` を起動します。個別の共通スキルは `@skill-id` または `skill` ツールで読みます。
2. 実装・レビューのモデルと推論強度はクライアントで選びます。永続化する場合は [英語版のロール設定例](opencode.md#select-roles-and-run-serially)を、自分の `opencode.json(c)` に必要な部分だけ追加します。`provider/model#variant` は利用可能な設定に置き換え、実効値を確認します。独立したレビューセッションではロールの切り替えだけに頼らず、モデルと推論強度を明示して選択してください。
3. Behavior First に従い、期待結果を定義して通常の入口から検証します。書き込み担当は一人とし、候補 revision、または完全な差分と未追跡の入力を固定します。別の読み取り専用セッションに、候補・受け入れ条件・検証結果を渡します。その場所から証跡が読めることを確認してください。設定だけでファイルシステム隔離を保証せず、必要なら別途読み取り専用境界を強制します。必須の権限を確認できなければ停止します。
4. 初回レビュー後の修正・再確認は既定で最大2回です。修正後は影響するゲートとレビューをやり直します。候補、実効モデルと推論強度、セッションと応答、指摘とブロッカーを記録します。コミット・push・PR はリポジトリの許可に従い、マージ・リリース公開・破壊的操作には明示の許可を得ます。納品対象が検証した SHA と一致することを照合します。

`external_directory` を拒否するロールでは、有効化後に次のコマンドを実行し、表示された2つのパスをロール設定例に使います。OpenCode は付属ファイルを管理リンク経由またはリンク先のパスで読みます。レビュー側の書き込みは拒否したままにし、更新後はパスを再確認します。`skill` の許可だけでは付属ファイルを読めません。

```sh
(
  set -eu
  config_dir="${XDG_CONFIG_HOME:-$HOME/.config}/opencode"
  managed_link="$config_dir/skills/nstack-managed"
  if [ ! -L "$managed_link" ] || ! active_skills="$(readlink -e -- "$managed_link")" || [ ! -d "$active_skills" ]; then
    printf 'No active OpenCode skill snapshot at %s\n' "$managed_link" >&2
    exit 1
  fi
  printf 'ABSOLUTE_MANAGED_LINK=%s\n' "$managed_link"
  printf 'ABSOLUTE_ACTIVE_SNAPSHOT=%s\n' "${active_skills%/*}"
)
```

これは操作者主導の手順です。OpenCode 2.4.2 の検証したセッション経路では任意の出力スキーマは強制されず、並列書き込み隔離も未実証です。手動レビューやローカル JSON 検証を Native Automation の代わりにはしません。`nstack review` は Codex を使い、OpenCode Adapter と自動フォールバックはありません。

共有 OpenCode サービスでの書き込みは直列化します。Git worktree とセッション単位の編集権限は担当の管理に役立ちますが、G5 の検証（[#12](https://github.com/natori-hrj/nstack/issues/12)）ではファイルシステム隔離とプロセスツリー全体の終了を立証できませんでした。並列書き込みの事前検証にはなりません。[Codex の経路](codex.ja.md#独立タスクの並列実行)は明示的に選ぶ別の手順です。

[OpenCode スキル](https://opencode.ai/docs/skills) · [エージェント](https://opencode.ai/docs/agents) · [モデル](https://opencode.ai/docs/models)

## レビュー予算を使い切った後

1. `CHANGES_REQUIRED` はレビュー済み revision に紐づけたまま、通常予算を使い切ったことを記録します。最終修正がなければ納品を止めます。修正がある場合は正確なコミットまたは再現可能なツリー、完全な差分と新規ファイルを保全し、そのツリーを `UNREVIEWED_FINAL_DIFF` と記録します。基点、最後のレビュー対象、過去の判定と指摘 ID、修正内容、既存ゲートの結果も残します。
2. 納品停止を維持するか、新しい独立レビューを限定範囲で **1回** 実行するか、操作者の判断を証跡に記録します。承認者・日時、元の予算と消費した回数、別枠の予算、対象の最終ツリーを明記します。元の証跡を保持し、起動前に1回分を消費済みとして記録します。
3. 固定した候補で必要なゲートを再実行し、結果を残します。既定のレビューモデルと variant を使い、新しい独立した読み取り専用セッションを起動します。必要な実効権限を確認できなければ停止します。元の受け入れ条件、レビュー履歴、最後のレビュー対象からの差分を渡し、最終修正・全指摘・影響範囲の回帰を確認して、正確な候補を明記した判定を求めます。実効モデル、variant、セッション、生の応答、新しい判定を別に記録します。
4. その候補に対する独立した `PASS` がある場合だけ、既存の納品チェックと承認手順に進みます。候補が変われば判定は無効です。証跡の不足、失敗、拒否、合格以外の判定では納品停止を維持し、再試行やモデル切り替えは行いません。ゲートの成功や操作者の承認で独立判定を代替することはできません。

これは手動で証跡を残す手順です。Codex CLI のエスカレーションフラグは使わず、OpenCode に出力スキーマ強制やファイルシステム隔離を追加するものでもありません。
