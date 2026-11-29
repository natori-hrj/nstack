# OpenCode

[English](opencode.md) · [クイックスタート](../README.ja.md)

## チェックアウトのスキルを使う

[nstack を clone](../README.ja.md#git-から使う) したら、`~/.config/opencode/opencode.json(c)`（`$XDG_CONFIG_HOME` を設定している場合はその配下）の `skills` に追加します。既存の設定は残します。

```json
{
  "skills": ["~/repos/nstack/skills"]
}
```

旧導入から移行する場合は、OpenCode 設定ディレクトリの旧リンク `skills/nstack-managed` を探索範囲外に移し、重複する nstack の登録があれば外します。

## 探索先を確認する

利用先のプロジェクトで、スキル26件がチェックアウトを指すことを確認します。

```sh
location="$(jq -nr --arg directory "$PWD" '$directory|@uri')"
opencode api get "/api/skill?location%5Bdirectory%5D=$location" | jq -r '.data[] | [.id,.path] | @tsv'
```

古い手順をすでに読んだセッションでは、新規セッションを使います。`@setup-nstack` で探索先を確認し、`@natori-mode` に目的と確認条件を渡せます。

## 任意のロール設定とレビュー

モデルと推論強度はクライアントで選びます。設定に保存する場合は [ロール設定例](opencode.md#select-roles-and-run-serially)を参考に、`ABSOLUTE_CHECKOUT_SKILLS` を実際の `skills/` の絶対パスに置き換えます。

独立レビューでは、新しい読み取り専用セッションに差分または revision と期待する振る舞いを渡します。モデル・推論強度を明示的に選び、実際のツール権限を確認します。書き込み範囲の分離を確認できない場合は、編集を直列に進めます。

[OpenCode のスキル](https://opencode.ai/docs/skills) · [エージェント](https://opencode.ai/docs/agents) · [モデル](https://opencode.ai/docs/models)
