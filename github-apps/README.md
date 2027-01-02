# GitHub App の登録と再作成

個人アカウントで使う非公開 App を Mac から登録します。既に稼働している App は
[点検](#点検)から始めてください。登録コマンドは毎回新しい App を作ります。
既存 App の変更、再インストール、鍵のローテーションには使いません。

## 定義と接続情報

- [deployment-gate.json](deployment-gate.json) は GitHub 側でレビューする権限、購読イベント、
  公開範囲、初期の Webhook 無効化を定義します。別用途では別名の JSON を追加します。
  保護用 App は Actions、Contents、Metadata を読み取り、Deployments に書き込みます。
  購読は `deployment_protection_rule` だけです。Administration は付けません。
- App を登録し、インストール先を検証するこのリポジトリが接続情報を管理します。
  [設定例](../.mise/config.local.toml.example) の App セクションを gitignore 対象の
  `.mise/config.local.toml` に追加します。Cloudflare はこのファイルの絶対パスと
  プロファイル名を指定して読みます。チェックアウトの配置は自由です。
- 鍵と secret は 1Password に保存します。登録と点検は Terraform を使いません。
  受け手では Terraform の plan、state、バックアップに秘密が含まれ得ます。
  閲覧権限を限定し、共有・コミットやデバッグ出力を避けてください。

## 既存 App の移行

新規登録は不要です。旧 JSON がある場合は基本項目を設定例に合わせて移します。
所有者と 1Password アカウントは既存の `[env]` と照合します。
Cloudflare 側で利用中の App ID、PEM Document ID または一意の名前、Webhook secret の
参照先を一度だけ次の形式で登録します。秘密そのものは記入しません。

```toml
[_.github_apps.gate.registration]
app_id = 42
document = "example-document"
webhook_ref = "op://Example/example-item/webhook_secret"
```

`export APP_PROFILE=gate` の後、`mise run app:refresh` で installation ID を取得し、旧値と照合します。
相違があれば切り替えません。既存の環境ルールは `mise run app:check` で点検します。
下記の Worker 設定へ移行してから、不要になった旧 JSON を安全に片付けます。

## 新規登録

1. Mac の 1Password CLI v2 をデスクトップアプリと連携し、本人のアカウントで
   対象 vault の作成・読取権限を確認します。サービスアカウントや CI は使いません。
   GitHub の個人アカウントで既定ブラウザにログインしてください。履歴同期、プロキシの
   HTTP 記録、開発者ツールの通信記録、シェルトレースは停止します。
   リポジトリのルートで、未使用のプロファイル名を選びます。

   ```sh
   export APP_PROFILE=gate
   ```

2. `[env]` の `GITHUB_OWNER` と `TF_VAR_onepassword_account` に本人の login と
   1Password アカウントを文字列で指定します。`[_.github_apps.gate]` の
   `manifest` は拡張子なしの定義名、
   `name` は一意の新しい App 名、
   `vault` は保存先です。`homepage` と `webhook` は認証情報やクエリを含まない
   HTTPS URL にします。保護用 Worker の受信パスは `/github` です。
   `repository` は owner を含まない名前、`environment` は既存環境の正確な名前です。
   `repository_id` は対象の数値 ID です。各値はテンプレートを使わず直接指定します。
   新規時は registration と installation の表を作りません。処理中はファイルを編集しません。

   ```sh
   mise run app:validate
   mise run app:create
   ```

3. validate は構文と接続項目をオフラインで確認します。権限名の受理や App 名の空きは
   GitHub で確認します。create は vault の一覧取得後、IPv4 ループバックの一時ポートで
   最大15分待ちます。開いた GitHub 画面で所有者と名前を照合し、名前を変えずに
   **Create GitHub App** を一度だけ押します。JavaScript が無効なら先に Continue を押します。
   登録用の state を照合し、コードを一度だけ交換します。GitHub の仕様上、一時コードは
   ブラウザの戻り先クエリと交換 API のパスを通ります。履歴を置換しますが、ブラウザや
   外部ツールの記録は保証できません。URL をコピーせず、完了後にウィンドウを閉じます。

4. ターミナルで保存完了を確認します。次の新規アイテムを標準入力から作成し、
   読み戻して照合します。

   | アイテム | 用途 |
   | --- | --- |
   | `GitHub App <name> PEM` | RSA 秘密鍵の Document。SSH Key ではありません。`op document get` でプログラムから取得します。 |
   | `GitHub App <name>` | Secure Note の秘匿フィールド `webhook_secret`。返却された場合は `client_secret` も保管します。 |

   変換時の secret に64文字の英数字という保証はありません。条件を満たす場合はそのまま使います。
   それ以外は Mac の暗号学的乱数から英数字64文字を生成します。元の値がある場合は
   `initial_secret` に保管します。新しい値の保存確認後に限り、新規 App の JWT で
   `PATCH /app/hook/config` に secret だけを送ります。成功後、`registration` に数値の App ID、
   Document ID、保存したアイテムの `webhook_secret` 参照を自動で追記します。
   Client ID や初期値は使いません。

5. App 設定で Only on this account、SSL 検証あり、Webhook **Active オフ**を確認します。
   Install App で Only select repositories を選び、対象だけに初回インストールします。
   登録時点では installation ID は未発行です。管理者の GitHub CLI を準備して
   `mise run app:refresh` を実行します。[点検](#点検)のうち環境ルール以外を確認し、
   一時トークン失効後に `[_.github_apps.gate.installation]` の `id` を追記します。
   同じ ID なら変更せず、異なる ID なら停止します。意図した再インストールの場合のみ、
   配送停止・処理完了と旧 ID の照合後に対象の installation 表だけを外し、再取得します。

## Worker と Environment の接続

1. 受け手の `protection/README.md` に従い、Cloudflare 側のローカル設定の `[vars]` に
   `protection_app_config`（こちらのローカル TOML の絶対パス）と
   `protection_app_profile`（例は `gate`）を指定し、旧 ID と保管先の重複設定を外します。
   許可対象、実行者、workflow、固定コミットは別途レビューします。初回はポリシーを無効にします。
2. 受け手側で担当者が `mise run protection:plan` を確認してから
   `mise run protection:apply` を実行します。必要な `protection:migrate` は受け手の手順に従います。
   公開 URL、binding、D1、Queue consumer の確認前に Active をオンにすると ping が失敗します。
3. 公開後に管理画面で Active をオンにし、ping を確認します。購読外でも届く installation 系の
   イベントをこの Worker が 400 で拒否するのは想定内です。ping や保護要求の失敗は調査します。
4. 管理者が既存 Environment のカスタム保護ルールに App を追加します。
   必須レビュアー、ブランチ制限、自己承認防止、管理者バイパスの既存設定を維持します。
   API を使う場合は管理者が次の GET を先に確認します。既に有効なら POST は不要です。
   未登録の場合だけ同じエンドポイントに数値の `integration_id`（App ID）で POST します。
   インストール ID や GET が返すルール ID と混同しないでください。

   ```text
   /repos/{owner}/{repo}/environments/{environment_name}/deployment_protection_rules
   ```

5. 次の点検後、専用の無害な検証用ワークフローで無効時の拒否を確認します。
   受け手の手順で有効化・再配備し、許可と拒否、配送、監査記録を確認してから運用します。

## 点検

既存 App も同じ形式のローカル設定と既存の PEM Document で点検できます。
管理者の GitHub CLI は github.com の対象リポジトリと環境ルールの GET にだけ使います。
[gh の認証優先順](https://cli.github.com/manual/gh_help_environment)とリポジトリの GH_CONFIG_DIR を確認し、
`APP_PROFILE` を選んで `mise run app:check` を実行します。
点検は設定を変更しません。インストール先の照合に限り、一時トークンを発行・失効します。

- App JWT の GET で App の識別情報、権限と購読、Webhook URL・JSON・SSL、
  対象リポジトリへのインストール ID、selected、停止状態、付与済み権限・イベントを照合します。
- App JWT で `POST /app/installations/{installation_id}/access_tokens` を呼びます。
  権限は `metadata: read` だけに制限し、リポジトリ指定は渡しません。
  `GET /installation/repositories` で管理者の可視範囲に依存せず、
  インストール先全体が指定した数値 ID の1件だけであることを確認します。
  トークンはメモリ内だけに保持し、照合失敗時も `DELETE /installation/token` で失効させます。
  失効未確認は点検失敗です。発行応答の消失やプロセス強制終了時は最大1時間の自然失効を見込みます。
- 管理者の GET でリポジトリ名と数値 ID、指定 Environment の有効なカスタムルールが
  対象 App の1件だけであることを確認します。不一致や取得失敗は非ゼロ終了です。
  併存中の複数ルールも差分として扱い、自動削除しません。
- [GET /app の公開スキーマ](https://github.com/github/rest-api-description/blob/main/descriptions/api.github.com/api.github.com.json)
  の integration には public がないため、非公開のままであることを管理画面で確認します。
  Active、必須レビュアー、ブランチ制限も別途確認します。secret は GET では照合できないため、
  署名を検証する受け手で配送成功を確認します。履歴は App JWT の
  `GET /app/hook/deliveries` で確認できます。本文・署名をログに残さず、
  再送は重複処理の可能性を確認して別途承認された場合だけ行います。
- provider 6.11.1 の `github_app_installation_repository` は初回インストール後の
  リポジトリ追加に使えますが、ID や名前の変更で置換され、削除処理はアクセスを外します。
  Environment のカスタム保護ルール専用リソースはありません。このため双方とも点検に限定します。
  公開 REST で確認できた Webhook 設定の更新項目は URL、形式、SSL、secret です。
  Active、権限、購読の変更は管理画面で行い、追加権限はインストール先で承認します。

## 途中で失敗した場合

新規 App は無効のまま維持し、Worker を切り替えません。旧アイテムは編集・削除しません。

- 戻り先の期限切れ、変換結果不明、所有者・名前の不一致では、先に管理画面で登録の有無を確認します。
  コードを再利用しません。鍵が保存されなかった場合は管理者が鍵の再発行と紛失分の失効を別途判断します。
  取得できなかった secret も新たに発行し直します。未確認の App をそのまま使わないでください。
- 保存中は端末を閉じず、指定 vault と対象名を確認します。認証や接続を復旧し、
  反映待ちの書き込みがないことを確認してから `retry` と入力します。
  保存済み ID があれば読み戻しだけを、結果不明なら一覧と内容の照合を行います。
  同名の競合時は停止します。Document のみ保存された場合も、新しい名前の別アイテムで復旧します。
- ローカル追記の失敗時は再登録せず、保存先と GitHub を照合して既存 App の移行手順で復旧します。
  同時編集がないことを確認します。強制終了後の `.mise/.app-connection-*` は他の処理が
  動いていないことを確かめてから安全に片付け、元の設定と照合します。
- PATCH の結果不明時は同じプロセスで `retry` すると保存済みの同じ値を再送します。
  終了後は管理者が新規 App の Webhook 設定に保存済みの値を安全に再設定し、
  配送検証まで切り替えません。既存 App のローテーションは別作業です。
  新しい鍵や secret を別アイテムに保存し、配送停止、受け手の更新、検証を経て旧鍵を失効します。

## 再作成と切り戻し

1. 旧 App を残し、新しい名前と別プロファイルで登録・インストールします。
   旧接続情報、Worker 版、ポリシー、Environment のルール ID と App ID を記録します。
   新しい App ID と installation ID、権限と対象を再確認します。
2. 新規実行を止め、旧 Webhook の受付を止めます。保留中の保護要求、旧配送と再試行、
   Queue と D1 の未処理がすべて解消するまで切り替えません。旧要求を新 App に再送しません。
3. 受け手のプロファイル名を切り替え、新しい接続で Worker を再 plan・再 apply し、公開後に新 Webhook を有効にします。
   旧ルールを残したまま新ルールを追加し、GET で新旧を識別します。承認を得て旧ルールだけを外し、
   点検と試験を終えてから実行を再開します。両方が必須の間は本番実行を止めます。
4. 失敗時は実行を停止したまま新規配送を止め、キューを確認します。旧ルールを先に戻し、
   旧接続とポリシーで Worker を再配備し、旧 Webhook を復帰します。
   新ルールの解除は承認後に行い、旧構成の点検・試験後に再開します。
   旧 App の削除、アンインストール、鍵やアイテムの破棄は安定稼働後の別承認事項です。

## 一次資料

- [Manifest 登録](https://docs.github.com/en/apps/sharing-github-apps/registering-a-github-app-from-a-manifest)、[変換とインストール照会](https://docs.github.com/en/rest/apps/apps)
- [App 設定の変更](https://docs.github.com/en/apps/maintaining-github-apps/modifying-a-github-app-registration)、[JWT](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app)、[Webhook 設定と配送](https://docs.github.com/en/rest/apps/webhooks)
- [保護ルールの権限](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/create-custom-protection-rules)、[保護ルール API](https://docs.github.com/en/rest/deployments/protection-rules)
- [インストール API](https://docs.github.com/en/rest/apps/installations)、[provider 6.11.1 の実装](https://github.com/integrations/terraform-provider-github/blob/v6.11.1/github/resource_github_app_installation_repository.go)
- [1Password Document](https://developer.1password.com/docs/cli/reference/management-commands/document/)、[Item](https://developer.1password.com/docs/cli/reference/management-commands/item/)
