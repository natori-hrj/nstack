# OpenCode v2 Workflow Support

[English](opencode.md) · [対応表](../README.ja.md)

## チェックアウトのスキルを使う

[nstack を clone](../README.ja.md#git-から使う) したら、`~/.config/opencode/opencode.json(c)`（`$XDG_CONFIG_HOME` を設定している場合はその配下）の `skills` にチェックアウトを追加します。既存の無関係な設定は残します。

```json
{
  "skills": ["~/repos/nstack/skills"]
}
```

管理スナップショットから移行する場合は、OpenCode 設定ディレクトリにある旧リンク `skills/nstack-managed` を探索範囲外に移し、切り戻し用にリンク先を保持します。一つのホストで有効な nstack の導入元は一つに揃えます。ユーザーとプロジェクトの `.opencode`、`.claude`、`.agents` や `skills` 設定に旧版がないか確認してください。更新はチェックアウトで `git pull --ff-only` です。

## 探索先を確認する

利用先のプロジェクトで実効パスを確認します。

```sh
location="$(jq -nr --arg directory "$PWD" '$directory|@uri')"
opencode api get "/api/skill?location%5Bdirectory%5D=$location" | jq -r '.data[] | [.id,.path] | @tsv'
```

探索の完了を待ち、nstack の26件がチェックアウトを指すことを確認します。古いパスが残る場合は[読み込み済みプロジェクトの更新](#読み込み済みプロジェクトの更新)を参照してください。

## 固定版のスナップショットを使う場合

チェックアウトなど、他の nstack の導入元を探索範囲から外してから有効化します。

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

## 読み込み済みプロジェクトの更新

新しい場所で探索を確認します。OpenCode 2.4.2 で読み込み済みの対象プロジェクトだけを更新する場合は、サーバーの `/openapi.json` に場所を指定できる `debug.location.evict` があることを確認してください。対象が待機中に、プロジェクトのルートから上の確認で設定した `location` を使って次を実行します。2.4.2 の `/reload` と `POST /api/location/reload` は**すべての読み込み済みの場所**を更新し、クエリに場所を付けても対象を限定できません。

```sh
opencode api delete "/api/debug/location?location%5Bdirectory%5D=$location"
```

探索の完了を待ち、上の確認コマンドを再実行します。26件の ID が、選んだチェックアウトまたは有効スナップショット内の対応ファイルを指すことを確認します。

## ロールと直列ワークフロー

1. `@setup-nstack` で探索先、ロール、モデル、アクセスを確認し、観測可能な受け入れ条件を添えて `@natori-mode` を起動します。個別の共通スキルは `@skill-id` または `skill` ツールで読みます。
2. 実装・レビューのモデルと推論強度はクライアントで選びます。永続化する場合は [英語版のロール設定例](opencode.md#select-roles-and-run-serially)を、自分の `opencode.json(c)` に必要な部分だけ追加します。`provider/model#variant` は利用可能な設定に置き換え、実効値を確認します。独立したレビューセッションではロールの切り替えだけに頼らず、モデルと推論強度を明示して選択してください。
3. 期待結果を定義し、通常の入口から検証します。書き込み担当は一人とし、独立した新しい読み取り専用セッションに revision または差分、受け入れ条件と最小限の文脈を渡します。実効ツール権限を確認し、必要なら別途読み取り専用境界を強制します。設定だけでファイルシステム隔離は保証されません。必須の権限を確認できなければ停止します。
4. 修正を元の受け入れ条件に照らして確認します。同じ前提で修正に2回失敗したら、次の試行前に `principle-attack-the-premise` を使います。最終変更で必須ゲートを実行し、残る制約を簡潔に報告します。コミット・push・PR はリポジトリの許可に従い、マージ・リリース公開・破壊的操作には明示の許可を得ます。納品対象が検証した SHA と一致することを照合します。

`external_directory` を拒否するロールでは、チェックアウトの `skills/` 配下の付属ファイルを読めるようにします。管理スナップショットの場合は、有効化後に次のコマンドを実行し、表示された2つのパスをロール設定例に使います。OpenCode は付属ファイルを管理リンク経由またはリンク先のパスで読みます。レビュー側の書き込みは拒否したままにし、違うスナップショットを有効化したらパスを再確認します。`skill` の許可だけでは付属ファイルを読めません。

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
