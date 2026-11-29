# nstack

[English](README.md)

**Go deep. Build less. Verify more.**

nstack は、Lauren Tan (Poteto) の pstack を土台にした Go ベースのエンジニアリングツールキットです。共通のワークフロースキル14件、原則12件、プレイブック7件を収録しています。**Codebase First:** コードを読み、依頼を既存の振る舞いと照合してから、必要最小限の変更を行います。

v0.4.1 から、ビルド・テスト・CI・インストール・自動実行は Go 実装と共通資産に統一され、Python と PyYAML は不要です。旧実装は公開済みタグに残ります。

| ハーネス | Workflow Support | Native Automation |
|---|---|---|
| [Codex](docs/codex.ja.md) | スキル、ロール、手動ワークフロー | Codex Adapter を使う Go 版 `nstack review`・`check-role` |
| [OpenCode v2](docs/opencode.ja.md) | スキルと操作者主導のワークフロー | 未対応（[#12](https://github.com/natori-hrj/nstack/issues/12)） |
| Claude Code | 未対応 | [将来対応 (#13)](https://github.com/natori-hrj/nstack/issues/13) |
| Grok Build | 未対応 | [将来対応 (#14)](https://github.com/natori-hrj/nstack/issues/14) |

**Workflow Support** は共通スキルの導入とホストでの実行手順です。**Native Automation** はアダプターがレビュー・納品の品質契約を強制する経路です。OpenCode の独立レビューは操作者が別の読み取り専用セッションに引き継ぎます。nstack はその出力スキーマ、並列書き込み隔離、自動納品を保証しません。自動実行に必要な能力が不足する場合は停止します。

## Git から使う

```sh
mkdir -p "$HOME/repos"
git clone https://github.com/natori-hrj/nstack.git "$HOME/repos/nstack"
```

チェックアウトの `skills/` を一度だけ登録します：[OpenCode](docs/opencode.ja.md#チェックアウトのスキルを使う)／[Codex](docs/codex.ja.md#チェックアウトのスキルを使う)。管理スナップショットから切り替える場合は、各ガイドに従って有効な導入元を一つに揃えます。スキルだけなら nstack バイナリも Go も不要です。

更新は `git -C "$HOME/repos/nstack" pull --ff-only` だけです。ホストは pull 後も同じディレクトリを参照します。すでに古い手順を読んだセッションでは、新規セッションを使ってください。

Go CLI が必要なときは、Go 1.25 以降でチェックアウトから実行できます。

```sh
cd "$HOME/repos/nstack"
go run -mod=vendor ./cmd/nstack-codex --version
```

`check-role` や `review` も同じコマンドから使えます。別のリポジトリをレビューするときは、`--repo` でその絶対パスを指定し、依頼ファイルと証跡ディレクトリにも絶対パスを使います。

## 単一バイナリで導入

固定版を使う場合や、Go を入れずに CLI を使う場合はこちらを選びます。

[リリース配布物](https://github.com/natori-hrj/nstack/releases)の対象バイナリを SHA-256 で検証し、`nstack` として使います。Linux amd64 は実行検証済み、Linux arm64 はクロスビルドのみです。他の OS は非対応です。`nstack --version` はバージョンと同梱資産のチェックサムを表示します。

Codex への導入:

ロール例3件も導入する場合は、実行前にシェルで `NSTACK_INSTALL_EXAMPLE_ROLES=1` を環境変数として設定します。コピーは有効化の成功後にだけ行い、既存のロールファイルとシンボリックリンクは上書きしません。

```sh
(
  set -e
  config_dir="${CODEX_HOME:-$HOME/.codex}"
  snapshot="$(nstack --version)"
  snapshot="${snapshot##*sha256:}"
  nstack install --home "$config_dir" stage "$snapshot"
  nstack install --home "$config_dir" activate "$snapshot"
  if [ "${NSTACK_INSTALL_EXAMPLE_ROLES:-0}" = 1 ]; then
    mkdir -p "$config_dir/agents"
    for agent in "$config_dir/nstack/snapshots/$snapshot"/examples/agents/*.toml; do
      dest="$config_dir/agents/${agent##*/}"
      if [ ! -e "$dest" ] && [ ! -L "$dest" ]; then
        (set -C; cat "$agent" > "$dest")
      fi
    done
  fi
)
```

最初のタスクでは、新しい Codex セッションで `$setup-nstack` を実行し、スキルの探索先とロール設定を確認します。OpenCode では[導入ガイド](docs/opencode.ja.md)に従い、`@setup-nstack` を実行します。次に `$natori-mode` または `@natori-mode` に目的と確認条件を伝えます。例：「再試行でインポートが重複する問題を直して。同じファイルを2回読み込んでも1件だけ残ることを確認して」。必要に応じて[スキルガイド](docs/skills.ja.md#タスクに合うスキルを選ぶ)で個別の手順を選びます。インストーラーはモデル・推論強度・認証の設定を書き換えません。

更新は新しい ID をステージして有効化し、切り戻しは以前の完全な ID を有効化します。Codex と OpenCode は別々の設定先で共存できます。従来の直接配置・プラグイン・Python 版からは[移行ガイド](docs/migration.ja.md)を参照し、有効化前に重複を解消して、ホストが解決したパスを確認してください。

バイナリの実行に Python・PyYAML・Go は不要です。Workflow Support には対象ハーネス、自動レビューには Git、許可済み OAuth で使う Codex CLI と品質ゲートのツール、PR 納品には `gh` が必要です。インストーラーには Linux の procfs、flock、原子的 rename、ユーザー拡張属性と、実行ユーザー所有で他者が書き込めない管理ディレクトリが必要です。中断時に探索対象外へ作業ファイルが残る場合があります。原子的な切り替えは電断時の耐久性を保証しません。

## 開発と検証

メンテナーは、確認済みの小さな変更を `main` に直接 push できます。相談やレビューが必要なときは PR を使います。タグとリリースはバイナリを配布するときに作成します。Git から利用する場合、変更を取り込むためのリリースは不要です。

Linux 上で Git と Go 1.25 以降（CI は 1.27.4）を使います。Go モジュールは同梱済みです。race test には C コンパイラが必要です。

```sh
go vet -mod=vendor ./...
go test -mod=vendor ./...
CGO_ENABLED=1 go test -mod=vendor -race ./...
```

CI は PR の head または `main` に push された SHA を検証します。`common` は Go テスト、race test、再現ビルドを、`validate` は追加で[実 Codex のオフライン検証](docs/codex.ja.md#検証と測定)を実行します。テストには一時 Git リポジトリとプロトコル fixture を使います。認証済みモデルの検証は別です。

リリース候補を承認する前に、`planned_version` に `v` を除いた予定バージョンを設定して、配布メタデータテストに渡します。再ビルドしたバイナリの `--version` も同じバージョンを返すことを確認します。

```sh
NSTACK_RELEASE_VERSION="$planned_version" go test -mod=vendor -run '^TestCodexDistributionMetadata$' .
```

[v1.1.0 リリースノート](docs/releases/v1.1.0.ja.md) · [アダプター契約](docs/adapters.ja.md) · [スキル一覧](docs/skills.ja.md) · [上流と出典](docs/upstream.ja.md) · [MIT](LICENSE) · [上流 MIT](LICENSE-upstream) · [v0.3.0 参照資料](docs/v0.3.0.md)
