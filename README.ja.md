# nstack

[English](README.md)

**Go deep. Build less. Verify more.**

nstack は Lauren Tan (Poteto) の pstack を土台にした、OpenCode と Codex 向けのスキル集です。ワークフロースキル14件、エンジニアリング原則12件、プレイブック7件を収録しています。まず関係するコードを読み、依頼を既存の振る舞いと照合します。

## Git から使う

```sh
mkdir -p "$HOME/repos"
git clone https://github.com/natori-hrj/nstack.git "$HOME/repos/nstack"
```

チェックアウトの `skills/` を一度だけ登録します：[OpenCode](docs/opencode.ja.md)／[Codex](docs/codex.ja.md)。`main` からの更新は次のコマンドだけです。

```sh
git -C "$HOME/repos/nstack" pull --ff-only
```

OpenCode の `@natori-mode` または Codex の `$nstack:natori-mode` に、目的と確認条件を伝えてみてください。例：「再試行でインポートが重複する。同じファイルを2回読み込んでも一覧に1件だけ残ることを確認して」。目的別の使い分けは[スキルガイド](docs/skills.ja.md)を参照してください。

## 開発と検証

変更したスキルを読み、関連リンクと対象ホストでの探索先を確認します。振る舞いを変えた場合は通常の入口で試します。確認済みの小さな変更は `main` に直接 push でき、相談やレビューが必要なときは PR を使います。

[上流と出典](docs/upstream.ja.md) · [MIT](LICENSE) · [上流 MIT](LICENSE-upstream)
