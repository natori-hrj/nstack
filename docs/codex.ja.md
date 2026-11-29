# Codex

[English](codex.md) · [クイックスタート](../README.ja.md)

## チェックアウトのスキルを使う

[nstack を clone](../README.ja.md#git-から使う) したら、Codex のユーザー用スキルディレクトリにリンクします。

```sh
codex_home="${CODEX_HOME:-$HOME/.codex}"
mkdir -p "$codex_home/skills"
ln -sT -- "$HOME/repos/nstack/skills" "$codex_home/skills/nstack"
```

旧導入から移行する場合は、旧リンク `"$codex_home/skills/nstack-managed"` を探索範囲外に移し、重複する nstack プラグインがあれば無効にします。新規セッションで `$nstack:setup-nstack` と `$nstack:natori-mode` がチェックアウトを指すことを確認します。

## 任意のロール設定とレビュー

必要な[ロール設定例の TOML](../examples/agents/) を `"$codex_home/agents/"` にコピーできます。既存ファイルは上書きせず、モデルと推論強度は Codex で選びます。

独立レビューでは、新しい読み取り専用セッションに候補と期待する振る舞いを渡します。カスタムエージェントは親のサンドボックスを継承します。書き込み可能な親からは、別の `codex exec -C <worktree> --sandbox read-only -m <model>` セッションを使います。並列で編集する場合は worktree を分け、実際の書き込み範囲を確認します。

[Codex のスキル](https://developers.openai.com/codex/build-skills) · [Codex のサブエージェント](https://developers.openai.com/codex/subagents)
