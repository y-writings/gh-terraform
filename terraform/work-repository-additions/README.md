# 公開リポジトリの追加をオフラインで検証する

この root は検証専用です。登録要求は [repositories.json](repositories.json) の
配列末尾に公開してよい名前だけを追加します。初期値は空です。入力例を示します。

```json
["example-project", "example-library"]
```

- [スキーマ](repositories.schema.json) の文字列配列に限定します。先頭は英数字、
  全体は ASCII 英数字と `._-` の 1〜100 文字で、末尾の `.git` は予約します。
  オブジェクトは受け付けず、`visibility` に public と書いても拒否します。
- 大文字小文字を区別せず、名前の小文字表現の SHA-256 先頭 8 桁に `repo_` を付けます。
  名前とキーの衝突を既存 work・fork の定義と一覧内で検査します。
  既存の綴り変更、並べ替え、削除は扱いません。衝突時は別名を選びます。
- 既存の `work:add-repo` は HCL を編集します。この一覧の名前を重ねて登録しません。
  `work:codeql` はこの一覧を読みません。CodeQL、テンプレート同期、認証情報、
  変数、Environment の追加は別途審査します。private や fork の作成は対象外です。

## 入口

信頼済みのクリーンな checkout で、リポジトリのルートから実行します。
Git、mise、指定の Go とキャッシュ済みの依存、Terraform 1.14（検証版 1.14.8）、
ロック済みの GitHub provider 6.11.1 を含む
[filesystem mirror](https://developer.hashicorp.com/terraform/cli/config/config-file#filesystem_mirror)
をあらかじめ用意します。既存 root の初期化は不要です。

```sh
export ADDITIONS_MIRROR="<provider-mirror>"
export MISE_OFFLINE=1 MISE_AUTO_INSTALL=false MISE_TASK_RUN_AUTO_INSTALL=false
mise run additions:check
```

引数なしでは空の一覧から手元の全件を検証します。一覧が空なら一時コピーに
合成名を 1 件だけ追加します。**追記の判定には次の 2 引数が必要です。**

```sh
mise run additions:check "$BASE_SHA" "$HEAD_SHA"
```

両コミットをローカルに用意し、信頼済みの base を checkout して、完全な 40 桁の SHA を渡します。
base が head の祖先であること、全ツリー差分が通常ファイルの JSON 1 件の内容変更だけであることを
確認します。実行権限変更や symlink も拒否します。提案側からは JSON の blob だけを読みます。
検証ロジックの変更はデータの追加と別の PR でレビューします。

## 何を確認できるか

タスクは Go テストの後、追跡された HCL とロックファイル、mock テストと入力を一時領域に複製します。
Terraform 子プロセスに認証環境を引き継がず、fmt、`init -backend=false -lockfile=readonly`、
validate、[mock provider](https://developer.hashicorp.com/terraform/language/tests/mocking)
での plan を実行します。実際の plan・apply のタスクや認証付き workflow はありません。

- 既存の repository と governance モジュールが public、初期化、セキュリティ設定、
  Actions と workflow の権限、既定ブランチの ruleset を定義します。
  [独立した期待値](../../scripts/additions/policy.json) でアドレス、対象、設定値と
  計算待ちを許す項目を照合します。モジュールや provider 更新時は意図した差分を別途審査します。
- base と head はそれぞれ空の mock state から作成予定の全件を検査します。
  両方で一致する既存分を no-op とした**合成差分**で、追加名ごとに上記 4 リソースの
  create だけを許可します。既存分の再作成、更新、削除、置換、移動、import、余分な
  リソースや欠落を拒否します。実在する名前、state 消失、外部 drift、API 権限は証明できません。
- GCS backend の prefix はこの root 専用です。bucket は未設定です。
  既存 state の移動や二重管理をせず、今後も本体と ruleset はこの root で管理します。
  prefix だけではアクセスを分離できないため、実行には専用 bucket が必要です。

## 後日、別承認で確認すること

### 設定と秘密の境界

1. 公開リポジトリにはロジック、例、公開する名前の要求だけを置きます。
2. 環境別の非機密設定、App と installation の ID、WIF・bucket・Secret Manager の参照先、
   bootstrap 用 GitHub Environment の定義は private 設定リポジトリを正本にします。
   所有者が Mac で差分を確認し、起動に必要な参照だけを Environment に同期します。
   設定取得用の専用 App は当該リポジトリだけの Contents 読取に限定し、承認済み SHA を取得します。
3. 秘密の正本は 1Password です。所有者が Mac から Secret Manager に新バージョンを同期し、
   照合後に active alias を切り替えます。CI は書込・alias 変更不可とし、必要な秘密だけを読みます。
   WIF は管理リポジトリの数値 ID、main、固定 workflow、保護 Environment に限定し、
   専用サービスアカウントには必要な secret の読取と専用 GCS state・lock の操作だけを許可します。
   既存 bucket、1Password、他の秘密への権限は渡しません。

### 権限の実測と中止条件

[個人向け作成 API](https://docs.github.com/en/rest/repos/repos#create-a-repository-for-the-authenticated-user)
と [App のインストール](https://docs.github.com/en/apps/using-github-apps/installing-your-own-github-app)
の仕様だけでは、選択範囲での運用は未証明です。手動承認付きの検証では、作成専用 App を
検証用リポジトリだけにインストールし、Repository creation、Metadata、既定設定に必要な
Administration の最小範囲を確認します。管理元、既存 public・private、fork は対象外です。
作成前に所有者と既存名を別途照合し、選択範囲の 404 だけで空きと判断しません。

201 でも新規リポジトリへのアクセスが付かなかった報告があります。新しいトークンで
installation の全対象、所有者、数値 ID、公開範囲、既定設定 API と保護ルールを照合します。
未付与、過剰な範囲、部分失敗なら停止し、所有者が GitHub と state を照合して復旧を判断します。
再作成・削除・import を自動実行しません。全対象への拡大や広い PAT への切替は禁止し、
範囲を実証できない限り無人 apply を有効にしません。

### 将来の実行条件

- データ PR の判定は信頼済みコードで行い、提案側に秘密を渡しません。既存 workflow の
  secret 境界も点検します。マージ担当は作成用 App と分離し、最新 head と必須検査を確認します。
- main の更新後、最終適用 digest からの全差分、マージ記録、承認済みロジックと設定を照合します。
  Cloudflare 側に専用の保護判定を設け、同一 run・attempt・SHA・Environment の承認証跡を
  WIF 認証前に確認します。保護解除や判定不能時は停止します。既存の試験用ルールは流用しません。
- 専用 state をロックして直列化し、完全な refresh を伴う保存 plan を別途検査します。
  未完了、予期しない unknown、drift、対象外の変更は拒否します。承認した同一 plan だけを使い、
  完了後に ID、設定と差分ゼロを確認します。raw plan、state、秘密はログや成果物に残しません。
- secret、変数、Environment は別の管理単位で Cloudflare の保護判定と人のレビューの両方を必要とします。
  両方を実証するまでは現在の手動経路を維持します。
