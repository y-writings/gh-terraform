# gh-terraform

GitHub の個人アカウント配下にあるリポジトリを Terraform で管理します。
通常のリポジトリと fork は、同じ GCS バケットに別々の state を保存します。

| 対象 | 管理する設定 | リポジトリの定義 |
| --- | --- | --- |
| 通常 | リポジトリ、ルールセット、GitHub Actions のシークレット、変数、Environment | [work-repositories/locals.tf](terraform/work-repositories/locals.tf) |
| fork | fork 元と作成先の名前、GitHub Actions の無効化 | [fork-repositories/locals.tf](terraform/fork-repositories/locals.tf) |

公開リポジトリの追加専用 root は[オフライン検証](terraform/work-repository-additions/README.md)だけを提供します。
この検証には以下の認証情報や既存の state を使いません。

以下のコマンドは、このリポジトリのルートで実行します。

## セットアップ

### 前提条件

- mise、Terraform 1.7.0 以上、1Password CLI（`op`）
- 管理対象のリポジトリに必要な権限を持つ GitHub トークン。環境変数 `GITHUB_TOKEN` に設定します。
- Terraform の state を保存する GCS バケットと、読み書きできる Google Cloud の認証情報。[バケットの作成例](scripts/create-bucket/snippets.md)を参照してください。
- GitHub Actions 用の認証情報を読み取れる 1Password アカウント

リポジトリの追加と CodeQL の設定に使う Go は、[mise の設定](.mise/config.toml)でバージョンを指定しています。

### ローカル設定

初回は[設定例](.mise/config.local.toml.example)をコピーします。
コピー先の `.mise/config.local.toml` は Git の管理対象外です。

```bash
cp -n .mise/config.local.toml.example .mise/config.local.toml
```

`.mise/config.local.toml` の `[env]` で次の 3 項目を自分の環境に合わせて編集します。

| 変数 | 設定する値 |
| --- | --- |
| `GITHUB_OWNER` | 通常リポジトリ、fork、CodeQL で共通の GitHub ユーザー名 |
| `TF_BACKEND_BUCKET` | 通常リポジトリと fork の state を保存する共通の GCS バケット名（`gs://` は不要） |
| `TF_VAR_onepassword_account` | 1Password のサインインアドレスまたはアカウント ID |

`TF_VAR_onepassword_account` には、次の一覧から利用するアカウントの `URL` 列の値を設定します。

```bash
op account list
```

アカウント ID を使う場合は、`op account list --format=json` で
対象の `account_uuid` を確認します。通常表示の `USER ID` はユーザーの ID です。

`GITHUB_ORGANIZATION` が `GITHUB_OWNER` と異なる場合は、`unset GITHUB_ORGANIZATION` で解除してください。

### 既存の設定からの移行

通常リポジトリと fork の両方で、旧 `backend.hcl` の `bucket` が同じことを確認してください。
その値を `.mise/config.local.toml` の `TF_BACKEND_BUCKET` に転記します。
値が異なる場合は、初期化する前に各 state の保存先を確認してください。

既存の `terraform/work-repositories/terraform.tfvars` がある場合は、
`onepassword_account` の値を `.mise/config.local.toml` の `[env]` に
`TF_VAR_onepassword_account` として転記し、旧ファイルを削除してください。
同じ変数が両方にある場合、Terraform は `terraform.tfvars` の値を優先します。

### 初期化と検証

`tfinit` は `TF_BACKEND_BUCKET` を `terraform init` に渡し、両方のルートモジュールを初期化します。
各 `backend.tf` の `prefix` で、通常リポジトリと fork の state を分けています。

```bash
mise run tfinit
mise run tfcheck
```

`tfcheck` は Terraform ファイルの書式を確認し、両方のルートモジュールで `terraform validate` を実行します。

## リポジトリの追加

- 通常のリポジトリは `mise run work:add-repo` で名前を入力し、
  CodeQL の対象言語と GitHub Actions 用の認証情報を選択します。
- fork は [fork-repositories/locals.tf](terraform/fork-repositories/locals.tf) の
  `repositories` に `source_owner` と `source_repo` を追加します。
  既定の名前 `<source_repo>-fork` を変更する場合は `fork_name` を指定します。

## 差分の確認と適用

通常リポジトリでは GitHub Actions 用の認証情報と Environment の値を読み取るため、
事前に `op signin` で 1Password CLI にサインインします。
Environment の秘密鍵と変数も、リポジトリ単位のシークレットと同じく
vault `dev` のアイテムから読みます。
変更した対象の `plan` で差分を確認し、内容に問題がなければ同じ行の `apply` を実行します。

| 対象 | 差分の確認 | 適用 |
| --- | --- | --- |
| 通常 | `mise run work:plan` | `mise run work:apply` |
| fork | `mise run fork:plan` | `mise run fork:apply` |

## CodeQL の設定

通常リポジトリで対象言語を選ぶと、`locals.tf` に `codeql.languages` が追加され、
Terraform が CodeQL を必須とするルールを有効にします。
リポジトリの作成後や対象言語の変更後は、次のコマンドで GitHub の CodeQL デフォルト設定を同期します。

```bash
mise run work:codeql
```

独自のワークフローなどで CodeQL の必須ルールだけを維持する場合は、
`codeql` ブロックの代わりに `require_codeql = true` を指定します。
この場合、同期対象から外れ、GitHub 側のスキャン設定は変更されません。

このタスクは `plan` や `apply` から自動実行されません。
Terraform に差分がない場合も実行でき、対象言語と GitHub の設定に差分があるリポジトリだけを更新します。

## GitHub App の登録と点検

[マニフェストからの新規登録、再作成と切り戻し](github-apps/README.md)を参照してください。
登録と点検は Terraform から独立した Mac 用のタスクです。
