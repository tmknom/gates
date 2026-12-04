# GitHub App Constraints

この文書は、GitHub.com の GitHub App、Installation、Installation Access Token と、それらを扱う GitHub REST API の仕様を、GitHub の公式資料と、GitHub から取得した値の調査記録を根拠に、ID の付いた条項に分けて整理したものです。
GitHub の公式資料そのものではなく、GitHub の仕様が変更された場合は、該当する公式資料を確認し、Documented の条項の Quote が資料に残っているかを確かめます。

- **対象**：GitHub.com の GitHub App、GitHub App JWT、Installation、Installation Access Token、ユーザーアクセストークンとの違い、REST API の共通事項、Single file の権限で使う Contents API
- **対象外**：GitHub Enterprise Server
- **REST API のバージョン**：`2026-03-10`。REST API の資料と OpenAPI 定義（[REST API Description](https://github.com/github/rest-api-description)）は、このバージョンを参照した。バージョンに依存する条項は、別のバージョンでは照合し直す
- **取得した値の調査記録**：[GitHub App Installation](../../research/github/app-installation.md)、[GitHub Installation Access Token](../../research/github/installation-access-token.md)、[GitHub App Installation Changes](../../research/github/installation-changes.md)、[GitHub App Permissions](../../research/github/app-permissions.md)、[GitHub Docker Action Failure and Cancellation](../../research/github/docker-action-cancellation.md)、[GitHub Repository Identity](../../research/github/repository-identity.md)、[GitHub Single File Permission](../../research/github/single-file.md)。取得日、取得方法、記録した応答はこれらの記録にある

各条項の Evidence は、Statement がどのように知られたかを表します。
Documented は公式資料の記述、Published は GitHub が公開するエンドポイントから取得した値、Observed は実環境で観測した値、Inferred はそれらの条項から導いた解釈、Unconfirmed は参照した公式資料で確定できない事項です。
Observed は、記録した時点と条件での値で、将来やほかの条件でも同じ値であることを GitHub が保証したものではありません。
Documented の条項の Quote は、Statement の根拠となる公式資料の原文です。
公式資料の表や一覧が挙げる名前とコードの列挙、公式資料の例、OpenAPI 定義のスキーマを根拠にする条項にはありません。
Condition は Statement が成り立つ条件で、Observed の条項では記録した条件です。
Unconfirmed の条項には、確定に要る確認を Confirmation に書きます。

Observed の条項は、どれも個人アカウントの GitHub App と Installation の記録です。

## REST API

### GH-APP-API-VERSION-HEADER API のバージョンの指定

- **Evidence**：Documented
- **Source**：[API Versions](https://docs.github.com/en/rest/about-the-rest-api/api-versions)
- **Quote**：
    - `` You should use the `X-GitHub-Api-Version` header to specify an API version. ``
    - `` Requests without the `X-GitHub-Api-Version` header will default to use the `2022-11-28` version. ``
- **Statement**：REST API のバージョンは `X-GitHub-Api-Version` ヘッダーで指定するよう求められる（原文は `should`）。ヘッダーを省略すると `2022-11-28` が使われる

### GH-APP-API-VERSION-SUPPORT API のバージョンのサポート期間

- **Evidence**：Documented
- **Source**：[API Versions](https://docs.github.com/en/rest/about-the-rest-api/api-versions)
- **Quote**：
    - `API versions are supported for 24 months after a newer API version is released.`
    - `2022-11-28`：`March 10, 2028`
- **Statement**：各バージョンは、新しいバージョンの公開から 24 か月サポートされる。資料は、`2022-11-28` のサポートを 2028 年 3 月 10 日に終える予定としている

### GH-APP-API-VERSION-CLOSING サポートを終えたバージョン

- **Evidence**：Documented
- **Source**：[API Versions](https://docs.github.com/en/rest/about-the-rest-api/api-versions)
- **Quote**：
    - `` Requests that specify a closing down API version receive a `410 Gone` response. ``
    - `Requests that do not specify an API version default to the next oldest supported version, not the closing down version. If you rely on unversioned requests, you may observe behavioral changes as older versions are removed from support.`
- **Statement**：サポートを終えたバージョンを指定した要求は `410 Gone` になる。バージョンを指定しない要求の既定のバージョンは、サポート中の次に古いバージョンに変わる
- **Condition**：バージョンのサポート期間が終わった

### GH-APP-USER-AGENT `User-Agent` ヘッダー

- **Evidence**：Documented
- **Source**：[Getting started with the REST API](https://docs.github.com/en/rest/using-the-rest-api/getting-started-with-the-rest-api)
- **Quote**：
    - `` All API requests must include a valid `User-Agent` header. ``
    - `` Requests with no `User-Agent` header will be rejected. If you provide an invalid `User-Agent` header, you will receive a `403 Forbidden` response. ``
- **Statement**：REST API のすべての要求は、有効な `User-Agent` ヘッダーを含む必要がある。ヘッダーのない要求は拒否され、無効な値には `403 Forbidden` が返る

### GH-APP-USER-AGENT-VALUE `User-Agent` に推奨される値

- **Evidence**：Documented
- **Source**：[Getting started with the REST API](https://docs.github.com/en/rest/using-the-rest-api/getting-started-with-the-rest-api)
- **Quote**：`` However, GitHub recommends using your GitHub username, or the name of your application, for the `User-Agent` header value. ``
- **Statement**：`User-Agent` の値には、GitHub のユーザー名かアプリケーションの名前が推奨される

## GitHub App and App JWT

### GH-APP-ID-CLIENT-ID App ID と Client ID

- **Evidence**：Documented
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Quote**：`The app ID is different from the client ID.`
- **Statement**：GitHub App には App ID と Client ID があり、両者は異なる

### GH-APP-JWT-ISS GitHub App JWT の `iss`

- **Evidence**：Documented
- **Source**：[Generating a JWT for a GitHub App](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app)
- **Quote**：
    - `iss`：`The client ID or application ID of your GitHub App.`
    - `iss`：`Use of the client ID is recommended.`
- **Statement**：GitHub App JWT の `iss` には Client ID と App ID のどちらも使え、Client ID が推奨される

### GH-APP-JWT-CLAIMS GitHub App JWT の署名と Claim

- **Evidence**：Documented
- **Source**：[Generating a JWT for a GitHub App](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app)
- **Quote**：`` Your JWT must be signed using the `RS256` algorithm and must contain the following claims. ``
- **Statement**：GitHub App として認証する JWT は `RS256` で署名し、資料の表が挙げる `iat`、`exp`、`iss` を含める

### GH-APP-JWT-EXP GitHub App JWT の `exp` の上限

- **Evidence**：Documented
- **Source**：[Generating a JWT for a GitHub App](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app)
- **Quote**：
    - `exp`：`The time must be no more than 10 minutes into the future.`
- **Statement**：`exp` は現在時刻から最大 10 分先までである

### GH-APP-JWT-IAT GitHub App JWT の `iat` の推奨

- **Evidence**：Documented
- **Source**：[Generating a JWT for a GitHub App](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app)
- **Quote**：
    - `iat`：`To protect against clock drift, we recommend that you set this 60 seconds in the past and ensure that your server's date and time is set accurately (for example, by using the Network Time Protocol).`
- **Statement**：`iat` を 60 秒過去にすることは GitHub の推奨で、必須ではない

### GH-APP-JWT-BEARER GitHub App JWT の渡し方

- **Evidence**：Documented
- **Source**：[Generating a JWT for a GitHub App](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app)
- **Quote**：`` However, if you are passing a JSON web token (JWT), you must use `Authorization: Bearer`. ``
- **Statement**：GitHub App JWT を GitHub API に渡すときは `Authorization: Bearer` を使う

### GH-APP-PRIVATE-KEY-FORMAT Private Key の形式

- **Evidence**：Documented
- **Source**：[Managing private keys for GitHub Apps](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
- **Quote**：
    - `You will see a private key in PEM format downloaded to your computer.`
    - `` If you're using a library that requires a specific file format, the PEM file you download will be in `PKCS#1 RSAPrivateKey` format. ``
- **Statement**：GitHub から取得する Private Key は PEM 形式で、PKCS#1 `RSAPrivateKey` である

### GH-APP-PRIVATE-KEY-COUNT Private Key の数

- **Evidence**：Documented
- **Source**：[Managing private keys for GitHub Apps](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
- **Quote**：`You can create up to 25 private keys for an app.`
- **Statement**：1 つの GitHub App は最大 25 個の Private Key を持てる

### GH-APP-PRIVATE-KEY-EXPIRY Private Key の失効

- **Evidence**：Documented
- **Source**：[Managing private keys for GitHub Apps](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
- **Quote**：`Private keys do not expire and instead need to be manually revoked.`
- **Statement**：Private Key は自動では失効せず、手動で失効させる

### GH-APP-PRIVATE-KEY-PUBLIC-PORTION GitHub が保存する鍵

- **Evidence**：Documented
- **Source**：[Managing private keys for GitHub Apps](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
- **Quote**：`Make sure to store this file because GitHub only stores the public portion of the key.`
- **Statement**：GitHub が保存するのは鍵の公開部分だけである

### GH-APP-PRIVATE-KEY-FINGERPRINT Private Key の Fingerprint

- **Evidence**：Documented
- **Source**：[Managing private keys for GitHub Apps](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
- **Quote**：
    - `GitHub generates a fingerprint for each private and public key pair using the SHA-256 hash function.`
    - `openssl rsa -in PATH_TO_PEM_FILE -pubout -outform DER | openssl sha256 -binary | openssl base64`
- **Statement**：Fingerprint は、Private Key から導出した公開鍵の DER の SHA-256 を Base64 で表したもので、GitHub に表示される Fingerprint と照合できる

### GH-APP-PRIVATE-KEY-DELETE-LAST 最後の Private Key の削除

- **Evidence**：Documented
- **Source**：[Managing private keys for GitHub Apps — Deleting private keys](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps#deleting-private-keys)
- **Quote**：`If your GitHub App has only one key, you will need to generate a new key before deleting the old key.`
- **Statement**：新しい鍵を生成してから、既存の鍵を削除する必要がある
- **Condition**：GitHub App の鍵が一つしかない

### GH-APP-PRIVATE-KEY-NOT-RETRIEVABLE ダウンロードした Private Key の再取得

- **Evidence**：Inferred
- **Source**：[Managing private keys for GitHub Apps](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
- **Statement**：GitHub が保存するのは公開部分だけであるため（GH-APP-PRIVATE-KEY-PUBLIC-PORTION）、ダウンロードした Private Key の内容は GitHub から再取得できない

### GH-APP-PRIVATE-KEY-SIZE 生成される鍵の長さ

- **Evidence**：Unconfirmed
- **Source**：[Managing private keys for GitHub Apps](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
- **Statement**：参照した公式資料は、GitHub が新しく生成する RSA 鍵のビット長を定めていない
- **Confirmation**：公式資料に、生成する鍵のビット長の記述があるかを確かめる

## Installation

### GH-APP-INSTALLATION-ACCOUNTS インストール先のアカウント

- **Evidence**：Documented
- **Source**：[Installing a GitHub App from a third party](https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-a-third-party)
- **Quote**：`In order to use a GitHub App on your resources, you must install the app on your organization or personal account. You can install the same GitHub App on multiple accounts.`
- **Statement**：自身の資源で GitHub App を使うには、GitHub App を Organization か個人アカウントにインストールする必要がある。同じ GitHub App を複数のアカウントにインストールできる

原文は、インストール先をこの 2 種類に限るとは書いていません。
Enterprise にインストールした場合に触れる資料もあります（GH-APP-PERMISSIONS-CATEGORY-EFFECT、GH-APP-INSTALLATION-ACCOUNT-SCHEMA）。

### GH-APP-INSTALLATION-OWNER-DISTINCT App の所有者とインストール先

- **Evidence**：Inferred
- **Source**：[Installing a GitHub App from a third party](https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-a-third-party)
- **Statement**：同じ GitHub App を複数のアカウントにインストールできるため（GH-APP-INSTALLATION-ACCOUNTS）、GitHub App 自体を登録したアカウントと、Installation のインストール先のアカウントは別の概念である

### GH-APP-INSTALLATION-REPOSITORY-SELECTION 対象リポジトリの選び方

- **Evidence**：Documented
- **Source**：[Installing a GitHub App from a third party — Installing a GitHub App](https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-a-third-party#installing-a-github-app)
- **Quote**：`If the app requires repository permissions, select All repositories or Only select repositories.`
- **Statement**：インストールするときに、`All repositories` か `Only select repositories` を選ぶ
- **Condition**：GitHub App がリポジトリの権限を要求する

### GH-APP-INSTALLATION-REPO-ADMIN-ADD リポジトリ管理者による対象の追加

- **Evidence**：Documented
- **Source**：[Installing a GitHub App from a third party](https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-a-third-party)
- **Quote**：`If an organization owner has already installed an app, repository administrators can update the existing installation to give the app access to repositories that they administer. They can make this update regardless of the app's permissions because the organization owner approved those permissions when they installed the app.`
- **Statement**：リポジトリ管理者は、GitHub App の権限にかかわらず、自身が管理するリポジトリを Installation の対象に加えられる
- **Condition**：Organization のオーナーが GitHub App をインストール済みである

### GH-APP-INSTALLATION-REPO-ADMIN-RESTRICT リポジトリ管理者によるインストールの制限

- **Evidence**：Documented
- **Source**：[Installing a GitHub App from a third party](https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-a-third-party)
- **Quote**：`Organization owners can restrict GitHub App installation by repository admins. When this restriction is enabled, repository admins cannot install or add GitHub Apps for their repository and must instead request that organization owners install the desired app.`
- **Statement**：リポジトリ管理者は、GitHub App をインストールすることも、自身のリポジトリを加えることもできない
- **Condition**：Organization のオーナーが、リポジトリ管理者によるインストールを制限した

### GH-APP-INSTALLATION-REPOSITORIES-PERMISSION `installation_repositories:write` による対象の変更

- **Evidence**：Documented
- **Source**：[GitHub Changelog — GitHub App improvements](https://github.blog/changelog/2026-10-13-github-app-improvements-for-least-privilege-and-management/)
- **Quote**：`Having this permission on a repository allows the caller to add or remove that repository from any installation in the organization. If the caller is a user, they must also be an organization owner or an administrator on the repository in question.`
- **Statement**：リポジトリに対する `installation_repositories:write` を持つ呼び出し元は、そのリポジトリを Organization 内の任意の Installation に加えるか除ける。呼び出し元がユーザーの場合は、Organization のオーナーかそのリポジトリの管理者である必要がある

### GH-APP-PUBLIC-READ 公開リポジトリの読み取り

- **Evidence**：Documented
- **Source**：[Installing a GitHub App from a third party — Installing a GitHub App](https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-a-third-party#installing-a-github-app)
- **Quote**：`The app will always have at least read-only access to all public repositories on GitHub.`
- **Statement**：GitHub App は、GitHub 上のすべての公開リポジトリに、少なくとも読み取りのアクセスを持つ

### GH-APP-PUBLIC-READ-SCOPE 公開リポジトリの読み取りとトークンの対象

- **Evidence**：Inferred
- **Source**：[Installing a GitHub App from a third party](https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-a-third-party)、[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Statement**：GitHub App が公開リポジトリを読めること（GH-APP-PUBLIC-READ）と、そのリポジトリを Installation Access Token の対象に指定できること（GH-APP-ISSUANCE-REPOSITORY-LIMIT）は別である

### GH-APP-TOKEN-SCOPE-OBSERVED 発行したトークンで読める範囲と書ける範囲

- **Evidence**：Observed
- **Source**：[GitHub Installation Access Token — 発行したトークンで呼んだ API](../../research/github/installation-access-token.md#発行したトークンで呼んだ-api)、[GitHub App Permissions — contents:write のトークンで試した書き込み](../../research/github/app-permissions.md#contentswrite-のトークンで試した書き込み)
- **Statement**：トークンでは、Installation で選択していない公開リポジトリの内容を読めた。要求していない選択リポジトリと、選択していない private リポジトリの内容は `404` だった。`contents:write` のトークンでは、要求した対象にブランチとファイルを作れたが、既定のブランチへのファイルの作成は、選択していない公開リポジトリで `403`（`Resource not accessible by integration`）、要求していない選択リポジトリと選択していない private リポジトリで `404` だった
- **Condition**：個人アカウントの `Only select repositories` の Installation で、対象を選択リポジトリに限って発行したトークン

### GH-APP-INSTALLATION-API Installation の取得 API

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Quote**：
    - `Enables an authenticated GitHub App to find the organization's installation information.`
    - `Enables an authenticated GitHub App to find the user’s installation information.`
    - `Enables an authenticated GitHub App to find the repository's installation information.`
    - `You must use a JWT to access this endpoint.`
- **Statement**：GitHub App JWT で認証すると、Organization は `GET /orgs/{org}/installation`、User は `GET /users/{username}/installation`、Repository は `GET /repos/{owner}/{repo}/installation` から Installation の情報を取得できる

### GH-APP-INSTALLATION-API-CODES Installation の取得 API の応答コード

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：資料の HTTP response status codes の一覧は、Organization と User の API では `200` だけ、Repository の API では `200`、`301`、`404` である

`200` 以外の応答は GH-APP-INSTALLATION-API-ERRORS が扱います。

### GH-APP-INSTALLATION-RESPONSE-EXAMPLE Installation の応答例

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：公式資料の応答例には、`id`（Installation ID）、`account.id`、`account.type`、`target_type`、`repository_selection`（`all` か `selected`）、`permissions`、`suspended_at` などがある

Organization の API の応答の形は、参照した公式資料から確定できません（GH-APP-INSTALLATION-ORG-RESPONSE）。

### GH-APP-INSTALLATION-ACCOUNT-SCHEMA Installation の `account` と `suspended_at` のスキーマ

- **Evidence**：Documented
- **Source**：[REST API Description](https://github.com/github/rest-api-description)
- **Statement**：OpenAPI 定義では、`account` は `null`、`User` の表現、Enterprise の表現のいずれかで、Enterprise の表現には `type` がない。`suspended_at` も `null` を取り得る

### GH-APP-INSTALLATION-GET-OBSERVED 記録した Installation の取得

- **Evidence**：Observed
- **Source**：[GitHub App Installation](../../research/github/app-installation.md)
- **Statement**：`id` と `account.id` は JSON の数値で、停止していない Installation の `suspended_at` は欠落せず `null` だった。署名の不正な App JWT には `401` が返った
- **Condition**：個人アカウントの Installation を User の API で取得した

`401` を含む `200` 以外の応答は、参照した公式資料から確定できません（GH-APP-INSTALLATION-API-ERRORS）。

### GH-APP-INSTALLATION-SUSPEND-OBSERVED 停止した Installation の取得

- **Evidence**：Observed
- **Source**：[GitHub App Installation Changes](../../research/github/installation-changes.md)
- **Statement**：User の API は `200` で、`suspended_at` は時刻だった。値そのものは記録していない
- **Condition**：個人アカウントの Installation を画面で停止した

`suspended_at` の値の形は、参照した公式資料から確定できません（GH-APP-INSTALLATION-SUSPENDED-AT）。

### GH-APP-INSTALLATION-UNINSTALL-OBSERVED アンインストールした後の取得

- **Evidence**：Observed
- **Source**：[GitHub App Installation Changes](../../research/github/installation-changes.md)
- **Statement**：User の API は `404` だった
- **Condition**：個人アカウントの Installation を画面でアンインストールした

User の API の `200` 以外の応答は、参照した公式資料から確定できません（GH-APP-INSTALLATION-API-ERRORS）。

### GH-APP-INSTALLATION-REINSTALL-OBSERVED 再インストールした Installation

- **Evidence**：Observed
- **Source**：[GitHub App Installation Changes](../../research/github/installation-changes.md)
- **Statement**：Installation ID が変わり、`account.id` は変わらなかった。User の API は新しい Installation を返した
- **Condition**：個人アカウントに、同じ GitHub App を画面で再インストールした

GitHub App とオーナーの組で Installation が一つに決まることは、参照した公式資料から確定できません（GH-APP-INSTALLATION-UNIQUENESS）。

### GH-APP-INSTALLATION-REPOSITORY-CHANGE-OBSERVED 対象の追加と削除の反映

- **Evidence**：Observed
- **Source**：[GitHub App Installation Changes](../../research/github/installation-changes.md)
- **Statement**：保存から約 1 分後の発行の要求に反映されていた。外したリポジトリを含む要求は `422` で拒否され、対象を縮小した応答はなかった
- **Condition**：個人アカウントの Installation の対象リポジトリを、画面で加えるか除いた

範囲外のリポジトリへの要求の扱いは、参照した公式資料から確定できません（GH-APP-ISSUANCE-OUT-OF-RANGE）。

### GH-APP-INSTALLATION-PERMISSION-CHANGE-OBSERVED App の権限の追加の反映

- **Evidence**：Observed
- **Source**：[GitHub App Installation Changes](../../research/github/installation-changes.md)
- **Statement**：Installation の側で承認するまで、Installation の権限は変わらなかった。承認の後も、`{"contents":"read"}` を指定した発行応答の `permissions` は `contents:read` と `metadata:read` だけだった
- **Condition**：個人アカウントの Installation がある GitHub App に、権限を加えた

### GH-APP-INSTALLATION-UNIQUE GitHub App とオーナーの組の Installation

- **Evidence**：Inferred
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：オーナーを指定して一つの Installation を返す API があるため（GH-APP-INSTALLATION-API）、GitHub App とオーナーの組で Installation は一つに決まると読める

この一意性は、参照した公式資料から確定できません（GH-APP-INSTALLATION-UNIQUENESS）。

### GH-APP-INSTALLATION-UNIQUENESS GitHub App とオーナーの組での一意性

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、GitHub App とオーナーの組で Installation が一つに決まることを定めていない
- **Confirmation**：公式資料に、同じアカウントに同じ GitHub App を複数インストールできるかの記述があるかを確かめる

読み方は GH-APP-INSTALLATION-UNIQUE に、再インストールの記録は GH-APP-INSTALLATION-REINSTALL-OBSERVED にあります。

### GH-APP-INSTALLATION-API-ERRORS Installation の取得 API の `200` 以外の応答

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、Organization の API の `200` 以外の応答（インストールされていない場合を含む）と、User の API の `200` 以外の応答を定めていない
- **Confirmation**：公式資料に応答コードの追加の記述があるかを確かめる。Organization の API を、インストールされていない Organization で呼んで記録する

資料の応答コードの一覧は GH-APP-INSTALLATION-API-CODES にあります。
記録した `200` 以外の応答は、アンインストールした後の `404`（GH-APP-INSTALLATION-UNINSTALL-OBSERVED）と、署名の不正な App JWT への `401`（GH-APP-INSTALLATION-GET-OBSERVED）です。

### GH-APP-INSTALLATION-ORG-RESPONSE Organization の API の応答の形

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：Organization の API の応答のフィールドの有無と値の形は、参照した資料から確定できない
- **Confirmation**：Organization にインストールした GitHub App で Organization の API を呼び、応答を記録する

公式資料の応答例は GH-APP-INSTALLATION-RESPONSE-EXAMPLE にあります。

### GH-APP-INSTALLATION-SUSPENDED-AT 停止中の Installation の `suspended_at`

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、停止中の Installation の `suspended_at` の値の形を定めていない
- **Confirmation**：停止中の Installation の取得の応答の `suspended_at` の値を記録する

記録したのは、停止中に `suspended_at` が時刻だったことだけです（GH-APP-INSTALLATION-SUSPEND-OBSERVED）。

## Token Issuance

### GH-APP-ISSUANCE-ENDPOINT 発行 API

- **Evidence**：Documented
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)、[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Quote**：`` Send a REST API `POST` request to `/app/installations/INSTALLATION_ID/access_tokens`. Include your JSON web token in the `Authorization` header of your request. ``
- **Statement**：GitHub App JWT で `POST /app/installations/{installation_id}/access_tokens` を呼ぶと、Installation Access Token を発行できる

### GH-APP-ISSUANCE-REPOSITORIES `repositories` の要素

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Quote**：
    - `repositories`：`List of repository names that the token should have access to`
- **Statement**：`repositories` はリポジトリの名前の配列である

資料の要求の例の値は `Hello-World` で、オーナーの名前を含みません。

### GH-APP-ISSUANCE-REPOSITORY-IDS `repository_ids` の要素

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Quote**：
    - `repository_ids`：`List of repository IDs that the token should have access to`
- **Statement**：`repository_ids` は Repository ID の配列で、`repositories` と並ぶ対象の指定方法である

### GH-APP-ISSUANCE-REPOSITORY-MAX 対象の件数の上限

- **Evidence**：Documented
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Quote**：`You can list up to 500 repositories.`
- **Statement**：一度に指定できる対象は最大 500 リポジトリである

500 件を超えたときの応答は、参照した公式資料から確定できません（GH-APP-ISSUANCE-OVER-MAX）。

### GH-APP-ISSUANCE-PERMISSIONS `permissions` の指定

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Quote**：
    - `permissions`：`The permissions granted to the fine-grained access token.`
- **Statement**：`permissions` は、権限名から権限の水準へのオブジェクトである（例：`{"contents":"read"}`）

権限名と水準の表し方は GH-APP-PERMISSIONS-SCHEMA-NAMES が扱います。

### GH-APP-ISSUANCE-DEFAULT-REPOSITORIES 対象を省いた発行

- **Evidence**：Documented
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Quote**：`` If you don't use `repositories` or `repository_ids` to grant access to specific repositories, the installation access token will have access to all repositories that the installation was granted access to. ``
- **Statement**：トークンは、Installation に許可されたすべてのリポジトリへのアクセスを持つ
- **Condition**：`repositories` と `repository_ids` を指定しない

### GH-APP-ISSUANCE-DEFAULT-PERMISSIONS 権限を省いた発行

- **Evidence**：Documented
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Quote**：`` If `permissions` is not specified, the installation access token will have all of the permissions that were granted to the app. ``
- **Statement**：トークンは、GitHub App に付与されたすべての権限を持つ
- **Condition**：`permissions` を指定しない

### GH-APP-ISSUANCE-REPOSITORY-LIMIT 付与できるリポジトリ

- **Evidence**：Documented
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Quote**：`The installation access token cannot be granted access to repositories that the installation was not granted access to.`
- **Statement**：Installation に許可されていないリポジトリへのアクセスは、トークンに付与できない

付与できない対象を要求したときに、発行を拒否するか対象を縮小するかは、参照した公式資料から確定できません（GH-APP-ISSUANCE-OUT-OF-RANGE）。

### GH-APP-ISSUANCE-PERMISSION-LIMIT 付与できる権限

- **Evidence**：Documented
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Quote**：`The installation access token cannot be granted permissions that the app was not granted.`
- **Statement**：GitHub App に付与されていない権限は、トークンに付与できない

付与されていない権限を要求したときの応答は、参照した公式資料から確定できません（GH-APP-PERMISSIONS-UNGRANTED-RESPONSE）。

### GH-APP-TOKEN-LIFETIME トークンの有効期間

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)、[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Quote**：`Installation tokens expire one hour from the time you create them. Using an expired token produces a status code of 401 - Unauthorized, and requires creating a new installation token.`
- **Statement**：Installation Access Token は発行から 1 時間で失効する。失効したトークンの要求は `401` になり、トークンの発行し直しが要る

### GH-APP-ISSUANCE-CODES 発行 API の応答コード

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：資料の HTTP response status codes の一覧は、`201`、`401`、`403`、`404`、`422` である

一覧に `429` はありませんが、REST API はレート制限で `429` を返すことがあります（GH-APP-RATE-LIMIT-ISSUANCE-429）。

### GH-APP-ISSUANCE-422-MEANING 発行 API の `422` の意味

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Quote**：`422 - Validation failed, or the endpoint has been spammed.`
- **Statement**：`422` は検証の失敗かスパムの判定を表し、対象のリポジトリが Installation の範囲外であることだけを表すコードではない

### GH-APP-ISSUANCE-422-CAUSE 失敗の原因と応答コードの対応

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、発行 API の個々の失敗の原因と応答コードの対応を定めていない
- **Confirmation**：公式資料に、失敗の原因ごとの応答コードの記述があるかを確かめる

記録した `422` は、GH-APP-ISSUANCE-REJECTION-OBSERVED、GH-APP-PERMISSIONS-UNGRANTED-OBSERVED、GH-APP-PERMISSIONS-PENDING-OBSERVED にあります。

### GH-APP-ISSUANCE-REJECTION-OBSERVED 記録した発行の拒否

- **Evidence**：Observed
- **Source**：[GitHub Installation Access Token — 発行が拒否された要求](../../research/github/installation-access-token.md#発行が拒否された要求)
- **Statement**：Installation で選択していない同じアカウントの公開リポジトリ、存在しない名前、`.`、`..` のどれかを含む要求は、同じ本文の `422` で、どのリポジトリが原因かを示さなかった。Installation で選択していない同じアカウントの private リポジトリを含む要求も `422` だった（本文は記録していない）。対象を縮小した応答はなかった
- **Condition**：個人アカウントの `Only select repositories` の Installation で、対象と `{"contents":"read"}` を指定して発行を要求した

範囲外のリポジトリへの要求の扱いと、失敗の原因と応答コードの対応は、参照した公式資料から確定できません（GH-APP-ISSUANCE-OUT-OF-RANGE、GH-APP-ISSUANCE-422-CAUSE）。

### GH-APP-ISSUANCE-OUT-OF-RANGE 範囲外のリポジトリへの要求

- **Evidence**：Unconfirmed
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Statement**：参照した公式資料は、Installation の範囲外のリポジトリを要求したときに、発行を拒否するか、対象を縮小した応答を返すかを定めていない
- **Confirmation**：公式資料に範囲外の要求の扱いの記述があるかを確かめる。別のアカウントのリポジトリと archived のリポジトリを含めて要求し、応答を記録する

記録したのは、Installation で選択していない同じアカウントの公開リポジトリと private リポジトリだけで、どちらも拒否されました（GH-APP-ISSUANCE-REJECTION-OBSERVED、GH-APP-INSTALLATION-REPOSITORY-CHANGE-OBSERVED）。

### GH-APP-ISSUANCE-OVER-MAX 上限を超えた件数の要求

- **Evidence**：Unconfirmed
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Statement**：参照した公式資料は、500 件を超えて対象を指定したときの応答を定めていない
- **Confirmation**：501 件以上の対象を指定して発行を要求し、応答を記録する

### GH-APP-ISSUANCE-SUSPENDED 停止中の Installation への発行

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、停止中の Installation に対する発行 API の応答を定めていない
- **Confirmation**：停止中の Installation に発行を要求し、応答を記録する

GitHub App の停止の API の説明は、停止するとそのアカウントに対する GitHub App の API のアクセスが遮断されるとしていますが、発行 API の応答コードは示していません。

### GH-APP-ISSUANCE-RENAMED-OBSERVED 改名したリポジトリへの発行

- **Evidence**：Observed
- **Source**：[GitHub Repository Identity — 改名した Installation の対象への発行](../../research/github/repository-identity.md#改名した-installation-の対象への発行)
- **Statement**：新しい名前の要求は `201` で、トークンの `GET /installation/repositories` は 1 件、`id` は改名の前と同じ、`full_name` は新しい名前だった。旧名の要求は `422` で、改名したリポジトリに読み替えた発行はなかった
- **Condition**：個人アカウントの private リポジトリで、Installation の対象のリポジトリを改名した直後に、GATES を通して対象 1 件と `{"contents":"read"}` で発行を要求した。発行の応答本文は記録しておらず、応答コードと、発行したトークンで呼んだ API の応答から読んでいる

旧名を指定した `GET /repos/{owner}/{repo}` は改名したリポジトリを返した一方（[GitHub Repository Identity](../../research/github/repository-identity.md#改名と作り直しでの-repository-id)）、発行 API の `repositories` は旧名を受け付けませんでした。
旧名の要求の扱いは、参照した公式資料から確定できません（GH-APP-ISSUANCE-RENAMED-OLD-NAME）。

### GH-APP-ISSUANCE-RENAMED-OLD-NAME 改名したリポジトリの旧名での要求

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、改名したリポジトリを旧名で要求したときの発行 API の応答を定めていない
- **Confirmation**：公式資料に記述があるかを確かめる。改名から時間を置いた要求、Organization のリポジトリ、公開リポジトリで記録する

記録した応答は GH-APP-ISSUANCE-RENAMED-OBSERVED にあります。

## Issuance Response

### GH-APP-ISSUANCE-RESPONSE-FIELDS 発行応答の内容

- **Evidence**：Documented
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Quote**：`The response will include an installation access token, the time that the token expires, the permissions that the token has, and the repositories that the token can access, if applicable.`
- **Statement**：発行応答は、トークン、トークンの有効期限、トークンの権限と、適用される場合はトークンがアクセスできるリポジトリを含む

### GH-APP-ISSUANCE-RESPONSE-EXAMPLE 発行応答の例

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：公式資料の応答例には、`token`、`expires_at`、`permissions`、`repository_selection`（`all` か `selected`）、`repositories` があり、`repositories` の要素は `id`、`full_name`、`owner.id` などのリポジトリの情報を持つ

各フィールドが応答に含まれる条件は、参照した公式資料から確定できません（GH-APP-ISSUANCE-RESPONSE-PRESENCE）。

### GH-APP-ISSUANCE-RESPONSE-SCHEMA 発行応答のスキーマ

- **Evidence**：Documented
- **Source**：[REST API Description](https://github.com/github/rest-api-description)
- **Statement**：OpenAPI 定義の発行応答のスキーマ「Installation Token」で必須なのは `token` と `expires_at` だけで、`permissions`、`repositories`、`repository_selection` は必須ではない。同じスキーマは `single_file`、`has_multiple_single_files`、`single_file_paths` を定める

### GH-APP-ISSUANCE-RESPONSE-OBSERVED 記録した発行応答

- **Evidence**：Observed
- **Source**：[GitHub Installation Access Token](../../research/github/installation-access-token.md)
- **Statement**：応答には `token`、`expires_at`、`permissions`、`repository_selection`（`selected`）、`repositories` がすべてあった。`permissions` には要求していない `metadata:read` が加わった。`repositories` は要求した件数のリポジトリで、対象 2 件の要求では、要求の並びを入れ替えても応答の並びは同じだった。`full_name` は要求の表記ではなく GitHub 上の表記だった。対象 1 件ごとにリポジトリの完全な表現が入り、1 件あたり数 KB だった
- **Condition**：個人アカウントの `Only select repositories` の Installation で、対象と `{"contents":"read"}` を明示して発行した

各フィールドが含まれる条件、`repositories` の並び、`metadata:read` が加わる条件は、参照した公式資料から確定できません（GH-APP-ISSUANCE-RESPONSE-PRESENCE、GH-APP-ISSUANCE-RESPONSE-ORDER、GH-APP-METADATA-READ）。

### GH-APP-ISSUANCE-RESPONSE-PRESENCE 発行応答のフィールドが含まれる条件

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)、[REST API Description](https://github.com/github/rest-api-description)
- **Statement**：参照した公式資料は、発行応答の `permissions`、`repositories`、`repository_selection` が含まれる条件を定めていない
- **Confirmation**：公式資料にフィールドの存在条件の記述があるかを確かめる

公式資料の例は GH-APP-ISSUANCE-RESPONSE-EXAMPLE に、記録した応答は GH-APP-ISSUANCE-RESPONSE-OBSERVED と GH-APP-PERMISSIONS-NON-REPOSITORY-OBSERVED（`repositories` のキーがない応答）にあります。

### GH-APP-ISSUANCE-RESPONSE-ORDER 発行応答の `repositories` の並び

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、発行応答の `repositories` の並びを定めていない
- **Confirmation**：公式資料に並びの記述があるかを確かめる

記録した並びは GH-APP-ISSUANCE-RESPONSE-OBSERVED にあります。

### GH-APP-METADATA-READ `metadata:read` が付与される条件

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、要求していない `metadata:read` が発行応答の `permissions` に加わる条件を定めていない
- **Confirmation**：公式資料に `metadata:read` の付与の記述があるかを確かめる

記録では、Repository permissions を一つ以上含む発行で加わり（GH-APP-ISSUANCE-RESPONSE-OBSERVED、GH-APP-PERMISSIONS-NO-EXTRA-OBSERVED）、指定した権限がすべて除かれて `permissions` が `{}` になった発行では加わりませんでした（GH-APP-PERMISSIONS-NON-REPOSITORY-OBSERVED）。

## Token Format

### GH-APP-TOKEN-FORMAT トークンの形式

- **Evidence**：Documented
- **Source**：[GitHub Changelog — Stateless installation tokens](https://github.blog/changelog/2026-10-02-stateless-github-app-installation-tokens-rolled-out/)
- **Quote**：
    - `` By default, all newly minted GitHub App installation tokens will be in the stateless `ghs_APPID_JWT` format, which makes token issuance and validation faster and improves the reliability of the GitHub API. ``
    - `` Installation tokens still start with the `ghs_` prefix, but they’re now about 520 characters long instead of 40. ``
- **Statement**：新しく発行される Installation Access Token は、既定で `ghs_APPID_JWT` の形式で、長さは 40 文字から約 520 文字に増えた

### GH-APP-TOKEN-LENGTH-VARIES トークンの長さ

- **Evidence**：Documented
- **Source**：[GitHub Changelog — Notice about the new format](https://github.blog/changelog/2026-04-24-notice-about-upcoming-new-format-for-github-app-installation-tokens/)
- **Quote**：`The overall length of the tokens will be longer (~520 characters) and will vary based on the data stored within it.`
- **Statement**：新しい形式のトークンの長さは、トークンに格納するデータによって変わる

### GH-APP-TOKEN-OPAQUE トークンの扱い方

- **Evidence**：Documented
- **Source**：[GitHub Changelog — Stateless installation tokens](https://github.blog/changelog/2026-10-02-stateless-github-app-installation-tokens-rolled-out/)
- **Quote**：
    - `If you haven’t already, confirm that every system that handles installation tokens treats them as opaque strings. Look for:`
    - `Validation that requires tokens to be exactly 40 characters or patterns written for the legacy format.`
    - `Database columns, secret stores, or environment variables with a fixed or small maximum length.`
    - `` Proxies, gateways, or middleware that truncate or reject long `Authorization` headers. ``
    - `Logging and secret redaction rules that only match the legacy token pattern.`
- **Statement**：GitHub は、トークンを、中身を解釈しない文字列として扱うよう求め、40 文字固定の検証と旧形式だけに合うパターン、短い固定長の保管先、長い `Authorization` ヘッダーを切り詰めるか拒否する中継、旧形式だけに合うログの秘匿ルールを点検の対象に挙げている

### GH-APP-TOKEN-JWT-CONTENTS トークン内の JWT

- **Evidence**：Documented
- **Source**：[GitHub Changelog — Notice about the new format](https://github.blog/changelog/2026-04-24-notice-about-upcoming-new-format-for-github-app-installation-tokens/)
- **Quote**：`The JWT is signed using a GitHub-internal issuer and cannot nor should not be validated by a client app. It contains details about the token such as the target installation, the application, and basic validation details. As with all access tokens, client apps must not take a dependency on the contents of this JWT.`
- **Statement**：トークン内の JWT はクライアントが検証するものではなく、クライアントがその内容に依存することも禁じられている

### GH-APP-TOKEN-FORMAT-HEADER 形式を切り替えるヘッダー

- **Evidence**：Documented
- **Source**：[GitHub Changelog — Stateless installation tokens](https://github.blog/changelog/2026-10-02-stateless-github-app-installation-tokens-rolled-out/)
- **Quote**：`` The temporary `X-GitHub-Stateless-S2S-Token` request header, which we introduced so you could validate the new format on demand, will be deprecated on November 30, 2026. ``
- **Statement**：GitHub は、形式を切り替える `X-GitHub-Stateless-S2S-Token` ヘッダーを 2026 年 11 月 30 日に廃止すると告知している

告知した日の後に廃止されたかは、この資料からは確かめられません。

### GH-APP-TOKEN-FORMAT-UNCHANGED 形式の変更で変わらないもの

- **Evidence**：Documented
- **Source**：[GitHub Changelog — Stateless installation tokens](https://github.blog/changelog/2026-10-02-stateless-github-app-installation-tokens-rolled-out/)
- **Quote**：`Token permissions, repository scoping, the one-hour expiration, and the installation access token REST API endpoint are unchanged.`
- **Statement**：形式の変更で、トークンの権限、対象リポジトリ、1 時間の有効期間、発行 API は変わらない

## Revocation

### GH-APP-REVOKE 失効 API

- **Evidence**：Documented
- **Source**：[REST API — App installations](https://docs.github.com/en/rest/apps/installations?apiVersion=2026-03-10)
- **Quote**：`Revokes the installation token you're using to authenticate as an installation and access this endpoint.`
- **Statement**：`DELETE /installation/token` は、その呼び出しを認証した Installation Access Token 自身を失効させる。GitHub App JWT で呼ぶ API ではない。資料の成功の応答コードは `204` である

この資料も新しい形式への移行の案内も、新しい形式のトークンでの失効の動作を個別には説明していません（GH-APP-REVOKE-NEW-FORMAT）。

### GH-APP-REVOKE-OBSERVED 記録した失効

- **Evidence**：Observed
- **Source**：[GitHub Installation Access Token — 失効の前後のトークン](../../research/github/installation-access-token.md#失効の前後のトークン)、[GitHub Docker Action Failure and Cancellation](../../research/github/docker-action-cancellation.md#revocation-not-yet-in-effect)
- **Statement**：失効の要求は `204` を返し、失効したトークンによる要求は `401` で拒否された。ただし、`204` の約 0.4 秒後の要求が `200` で通った事例が 1 回あった
- **Condition**：個人アカウントの Installation で発行したトークンを失効させた

失効が効くまでの時間は、参照した公式資料から確定できません（GH-APP-REVOKE-DELAY）。
新しい形式のトークンでの失効の動作も、参照した公式資料から確定できません（GH-APP-REVOKE-NEW-FORMAT）。

### GH-APP-REVOKE-AFTER-401-OBSERVED 失効の後に再び通った要求

- **Evidence**：Observed
- **Source**：[GitHub Single File Permission — 失効の後の取得](../../research/github/single-file.md#失効の後の取得)
- **Statement**：`single_file:read` のトークンでは、`204` の直後の要求が `401` で拒否された後、約 5 秒後の要求が `200` で通った。同じ条件で、`single_file:read` と `contents:read` のトークンの `204` の後に約 2 秒ごとに約 3 分間続けた 360 回の要求は、すべて `401` だった
- **Condition**：個人アカウントの Installation で発行したトークンを失効させ、その後に Contents API で取得した

一度 `401` を返したトークンでも、その後の要求が通ることがあり、`401` を一度観測しても失効が効いたとは言えません。
要求が通る条件は、参照した公式資料から確定できません（GH-APP-REVOKE-AFTER-401）。

### GH-APP-REVOKE-NEW-FORMAT 新しい形式のトークンの失効

- **Evidence**：Unconfirmed
- **Source**：[REST API — App installations](https://docs.github.com/en/rest/apps/installations?apiVersion=2026-03-10)、[GitHub Changelog — Stateless installation tokens](https://github.blog/changelog/2026-10-02-stateless-github-app-installation-tokens-rolled-out/)
- **Statement**：参照した公式資料は、新しい形式のトークンでの失効の動作を定めていない
- **Confirmation**：公式資料に、新しい形式のトークンの失効の記述があるかを確かめる

記録した失効は GH-APP-REVOKE-OBSERVED にあります。

### GH-APP-REVOKE-DELAY 失効が効くまでの時間

- **Evidence**：Unconfirmed
- **Source**：[REST API — App installations](https://docs.github.com/en/rest/apps/installations?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、`204` の後に失効が効くまでの時間を定めていない
- **Confirmation**：公式資料に、失効が効くまでの時間の記述があるかを確かめる

記録した事例は GH-APP-REVOKE-OBSERVED にあります。

### GH-APP-REVOKE-AFTER-401 一度 `401` を返した後に要求が通る条件

- **Evidence**：Unconfirmed
- **Source**：[REST API — App installations](https://docs.github.com/en/rest/apps/installations?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、失効したトークンが一度 `401` を返した後に、要求が通る条件を定めていない
- **Confirmation**：公式資料に記述があるかを確かめる

記録した事例は GH-APP-REVOKE-AFTER-401-OBSERVED にあります。

### GH-APP-REVOKE-TOKEN-REQUIRED 失効に要るトークン文字列

- **Evidence**：Inferred
- **Source**：[REST API — App installations](https://docs.github.com/en/rest/apps/installations?apiVersion=2026-03-10)
- **Statement**：失効 API は、その呼び出しを認証したトークン自身を失効させるため（GH-APP-REVOKE）、トークン文字列を持たない呼び出し元は、失効 API でそのトークンを失効させられない

ほかの手段でトークンを失効させられるかは、参照した公式資料から確定できません（GH-APP-REVOKE-LOST-RESPONSE）。

### GH-APP-REVOKE-LOST-RESPONSE 応答を受け取れなかった発行のトークン

- **Evidence**：Unconfirmed
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)、[REST API — App installations](https://docs.github.com/en/rest/apps/installations?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、発行 API の応答を受け取れなかったときに、トークンが発行されたかを確かめる手段と、トークン文字列を使わずにそのトークンを失効させる手段を定めていない
- **Confirmation**：公式資料に、Installation の発行済みのトークンを一覧する API か、トークン文字列を使わずにトークンを失効させる API の記述があるかを確かめる

失効 API にはトークン文字列が要ります（GH-APP-REVOKE-TOKEN-REQUIRED）。
トークンは発行から 1 時間で失効します（GH-APP-TOKEN-LIFETIME）。

## Rate Limits

### GH-APP-RATE-LIMIT-PRIMARY-EXCEEDED プライマリのレート制限の超過

- **Evidence**：Documented
- **Source**：[Rate limits for the REST API](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api)
- **Quote**：`` If you exceed your primary rate limit, you will receive a `403` or `429` response, and the `x-ratelimit-remaining` header will be `0`. ``
- **Statement**：プライマリのレート制限を超えると、`403` か `429` が返り、`x-ratelimit-remaining` が `0` になる

### GH-APP-RATE-LIMIT-SECONDARY-EXCEEDED セカンダリのレート制限の超過

- **Evidence**：Documented
- **Source**：[Rate limits for the REST API](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api)
- **Quote**：`` If you exceed a secondary rate limit, you will receive a `403` or `429` response and an error message that indicates that you exceeded a secondary rate limit. If the `retry-after` response header is present, you should not retry your request until after that many seconds has elapsed. If the `x-ratelimit-remaining` header is `0`, you should not retry your request until after the time, in UTC epoch seconds, specified by the `x-ratelimit-reset` header. ``
- **Statement**：セカンダリのレート制限を超えると、`403` か `429` と、制限の超過を示すエラーメッセージが返る。`retry-after` が付く場合があり、`x-ratelimit-remaining` が `0` になる場合もある。資料は、`retry-after` があればその秒数が経つまで、`x-ratelimit-remaining` が `0` なら `x-ratelimit-reset` の時刻（UTC の epoch 秒）まで、要求を再試行しないよう求める（原文は `should not`）

### GH-APP-RATE-LIMIT-REMAINING-AMBIGUOUS `x-ratelimit-remaining` による区別

- **Evidence**：Inferred
- **Source**：[Rate limits for the REST API](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api)
- **Statement**：`x-ratelimit-remaining` が `0` になる場合はプライマリとセカンダリの両方にあるため（GH-APP-RATE-LIMIT-PRIMARY-EXCEEDED、GH-APP-RATE-LIMIT-SECONDARY-EXCEEDED）、このヘッダーだけでは両者を区別できない

### GH-APP-RATE-LIMIT-ISSUANCE-429 発行 API の `429`

- **Evidence**：Inferred
- **Source**：[Rate limits for the REST API](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api)、[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：発行 API の応答コードの一覧に `429` はない（GH-APP-ISSUANCE-CODES）が、レート制限の資料は REST API 全般の応答として `429` を挙げる（GH-APP-RATE-LIMIT-PRIMARY-EXCEEDED、GH-APP-RATE-LIMIT-SECONDARY-EXCEEDED）ため、発行 API も `429` を返し得る

### GH-APP-RATE-LIMIT-INSTALLATION Installation のプライマリのレート制限

- **Evidence**：Documented
- **Source**：[Rate limits for the REST API — Primary rate limit for GitHub App installations](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api#primary-rate-limit-for-github-app-installations)
- **Quote**：
    - `GitHub Apps authenticating with an installation access token use the installation's minimum rate limit of 5,000 requests per hour.`
    - `For installations that are not on a GitHub Enterprise Cloud organization, the rate limit for the installation will scale with the number of users and repositories. Installations that have more than 20 repositories receive another 50 requests per hour for each repository.`
    - `The rate limit cannot increase beyond 12,500 requests per hour.`
- **Statement**：Installation Access Token で認証した要求は、Installation のプライマリのレート制限（1 時間に最小 5,000 回）に数えられる。GitHub Enterprise Cloud の Organization にない Installation では、対象のリポジトリが 20 を超えると 1 リポジトリごとに 1 時間に 50 回増え、上限は 1 時間に 12,500 回である

### GH-APP-RATE-LIMIT-SECONDARY-LIMITS セカンダリのレート制限

- **Evidence**：Documented
- **Source**：[Rate limits for the REST API — About secondary rate limits](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api#about-secondary-rate-limits)
- **Quote**：
    - `No more than 100 concurrent requests are allowed.`
    - `No more than 900 points per minute are allowed for REST API endpoints, and no more than 2,000 points per minute are allowed for the GraphQL API endpoint.`
    - `No more than 90 seconds of CPU time per 60 seconds of real time is allowed.`
    - `These secondary rate limits are subject to change without notice.`
- **Statement**：セカンダリのレート制限には、同時に 100 を超える要求、1 つのエンドポイントへの 1 分あたり 900 ポイントを超える要求、実時間 60 秒あたり 90 秒を超える CPU 時間などがあり、予告なく変わる

資料のポイントの表は、ほとんどの `GET` を 1 ポイント、`POST`、`PATCH`、`PUT`、`DELETE` を 5 ポイントとしています。

### GH-APP-RATE-LIMIT-REMAINING-VARIES `x-ratelimit-remaining` の増加

- **Evidence**：Documented
- **Source**：[Rate limits for the REST API — Checking the status of your rate limit](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api#checking-the-status-of-your-rate-limit)
- **Quote**：`` Because GitHub processes API requests in multiple regions, rate limit values can vary from one response to the next based on the location handling the request. For example, `x-ratelimit-remaining` may be higher on a later response than on an earlier one within the same rate limit window. ``
- **Statement**：レート制限の値は、要求を処理した場所によって応答ごとに変わり得る。`x-ratelimit-remaining` は、同じ期間の中で、後の応答のほうが大きいことがある

記録した値は GH-APP-RATE-LIMIT-TOKEN-HEADERS-OBSERVED にあります。

### GH-APP-RATE-LIMIT-APP-JWT-HEADERS-OBSERVED GitHub App JWT の要求のレート制限のヘッダー

- **Evidence**：Observed
- **Source**：[GitHub App Installation — Installation の取得](../../research/github/app-installation.md#installation-の取得)、[GitHub Installation Access Token — レート制限のヘッダー](../../research/github/installation-access-token.md#レート制限のヘッダー)
- **Statement**：Installation の取得と発行 API の応答に `x-ratelimit-*` のヘッダーがなかった
- **Condition**：レート制限に達していない状態で、GitHub App JWT で認証して要求した

GitHub App JWT の要求が数えられるレート制限は、参照した公式資料から確定できません（GH-APP-RATE-LIMIT-APP-JWT）。

### GH-APP-RATE-LIMIT-APP-JWT GitHub App JWT の要求のレート制限

- **Evidence**：Unconfirmed
- **Source**：[Rate limits for the REST API](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api)
- **Statement**：参照した公式資料は、GitHub App JWT で認証した要求（Installation の取得、発行 API）が、どのレート制限に数えられるかを定めていない
- **Confirmation**：公式資料に、GitHub App JWT の要求のレート制限の記述があるかを確かめる

記録した応答のヘッダーは GH-APP-RATE-LIMIT-APP-JWT-HEADERS-OBSERVED にあります。

### GH-APP-RATE-LIMIT-TOKEN-HEADERS-OBSERVED Installation Access Token の要求のレート制限のヘッダー

- **Evidence**：Observed
- **Source**：[GitHub Single File Permission — 所要時間とレート制限](../../research/github/single-file.md#所要時間とレート制限)
- **Statement**：応答には `x-ratelimit-resource: core` があり、取得 1 回ごとに `x-ratelimit-used` が 1 増えた。`x-ratelimit-remaining` は、一続きの要求の途中で増える場合があった
- **Condition**：`single_file:read` のトークンでの Contents API の取得と、`DELETE /installation/token` の応答

`x-ratelimit-remaining` が増え得ることは、公式資料も説明しています（GH-APP-RATE-LIMIT-REMAINING-VARIES）。

## Permissions

### GH-APP-PERMISSIONS-SCHEMA-NAMES スキーマの権限名と水準

- **Evidence**：Documented
- **Source**：[REST API Description](https://github.com/github/rest-api-description)
- **Statement**：OpenAPI 定義のスキーマ「App Permissions」は 57 の権限名を定め、権限名ごとに選べる水準を列挙する。権限名と水準（`read`、`write`、`admin`）はどれも ASCII の小文字とアンダースコアで表され、選べる水準は権限ごとに異なる（`organization_events` は `read` だけなど）。スキーマは、権限名を Repository、Organization、Account、Enterprise の分類に分けていない

### GH-APP-PERMISSIONS-CATEGORIES 権限の分類と表示名

- **Evidence**：Documented
- **Source**：[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：GitHub App の権限ごとに使える API をまとめた資料は、権限を Repository permissions、Organization permissions、User permissions、Enterprise permissions に分け、画面上の表示名（`Contents`、`Pull requests` など）で挙げる。画面に表示される本文は表示名だけだが、ページに埋め込まれたデータは、権限ごとに権限名と表示名の組を持つ（`"actions_variables":{"title":"Variables","displayTitle":"Repository permissions for \"Variables\"",...}` など）。このデータが Repository permissions に挙げる権限名は 33 で、そのうち 10（`actions_variables`、`agent_secrets`、`agent_variables`、`codespaces_lifecycle_admin`、`codespaces_metadata`、`codespaces_secrets`、`copilot_agent_settings`、`installation_repositories`、`repository_advisories`、`repository_creation`）はスキーマにない権限名である

### GH-APP-PERMISSIONS-CATEGORY-EFFECT 分類ごとの権限が効く条件

- **Evidence**：Documented
- **Source**：[Choosing permissions for a GitHub App](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/choosing-permissions-for-a-github-app)
- **Quote**：
    - `Organization permissions allow your app to access resources related to the organization where the app is installed, if it is installed on an organization account.`
    - `Enterprise permissions allow the app to manage an enterprise, if it is installed on an enterprise account.`
    - `Account permissions allow your app to access resources related to a user if the user has also authorized your app.`
    - `When a user authorizes an app to act on their behalf, they will see and grant the account permissions that the app requested.`
- **Statement**：Organization permissions は Organization にインストールした場合、Enterprise permissions は Enterprise にインストールした場合に効き、Account permissions はユーザーが GitHub App を認可した場合に、そのユーザーの資源に効く。Account permissions は、インストールではなく、ユーザーの認可のときに付与される

### GH-APP-PERMISSIONS-TOKEN-TYPES 分類ごとに使えるトークン

- **Evidence**：Documented
- **Source**：[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Quote**：`Token types: UAT = user access token, IAT = installation access token`
- **Statement**：資料は、エンドポイントごとに、Installation Access Token とユーザーアクセストークンのどちらで使えるかを示す。Repository permissions、Organization permissions、Enterprise permissions のエンドポイントは、ほとんどが Installation Access Token で使える。Account permissions（資料の見出しは User permissions）のエンドポイントは、71 のうち 67 がユーザーアクセストークンだけで使え、Installation Access Token で使える 4 つは、ほかのユーザーの公開の情報（SSH の公開鍵、Star、Watch）の読み取りと、リポジトリの招待の一覧である

### GH-APP-USER-ACCESS-TOKEN ユーザーアクセストークンの取得

- **Evidence**：Documented
- **Source**：[Generating a user access token for a GitHub App](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-user-access-token-for-a-github-app)
- **Quote**：
    - `user_code`：`A verification code that your application should display so that the user can enter the code in a browser.`
    - `If you select Request user authorization (OAuth) during installation in your app settings, GitHub will start the web application flow immediately after a user installs your app.`
    - `By default, user access tokens expire after 8 hours. If you receive a user access token with an expiration, you will also receive a refresh token. The refresh token expires after 6 months.`
    - `To resolve this error, you must restart the web application flow or device flow to get a new user access token and refresh token.`
- **Statement**：ユーザーアクセストークンは、Web アプリケーションフロー、デバイスフロー、インストール時の認可のいずれかで得る。どの方法も、ユーザーが GitHub のページで GitHub App を認可するか、アプリが表示したコードをブラウザで入力する操作を含む。期限付きのユーザーアクセストークンの有効期限は 8 時間で、一緒に発行されるリフレッシュトークン（有効期限 6 か月）で取り直せる。リフレッシュトークンが失効すると、ユーザーの操作からやり直す

3 つの方法は資料の節の見出しです。
最後の引用は、リフレッシュトークンが失効したときのエラーへの対処の文です。

### GH-APP-ACCOUNT-PERMISSIONS-TOKEN Account permissions を持つトークン

- **Evidence**：Inferred
- **Source**：[Choosing permissions for a GitHub App](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/choosing-permissions-for-a-github-app)、[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：Account permissions はユーザーの認可のときに付与され（GH-APP-PERMISSIONS-CATEGORY-EFFECT）、そのエンドポイントのほとんどはユーザーアクセストークンだけで使え（GH-APP-PERMISSIONS-TOKEN-TYPES）、ユーザーアクセストークンの取得にはユーザーの操作が要る（GH-APP-USER-ACCESS-TOKEN）。そのため、Account permissions は Installation Access Token には付かず、GitHub App JWT と発行 API だけでは、Account permissions を持つトークンは得られない

### GH-APP-PERMISSIONS-INSTALLATION-OBSERVED Installation に現れた権限名

- **Evidence**：Observed
- **Source**：[GitHub App Permissions](../../research/github/app-permissions.md)
- **Statement**：GitHub App の `permissions` には Organization permissions、Account permissions、Enterprise permissions を含む 137 の権限名があったが、Installation の `permissions` に現れたのは、設定画面の Repository permissions の 43 項目に当たる 43 の権限名だけだった
- **Condition**：個人アカウントの GitHub App に、設定画面のすべての権限を選べる最も高い水準で付与し、個人アカウントの Installation の側で承認した

Organization の Installation に現れる権限名と、分類と水準が変わらないことは、参照した公式資料から確定できません（GH-APP-PERMISSIONS-ORGANIZATION-INSTALLATION、GH-APP-PERMISSIONS-STABILITY）。

### GH-APP-PERMISSIONS-SCHEMA-OBSERVED Installation に現れた権限名とスキーマ

- **Evidence**：Observed
- **Source**：[GitHub App Permissions](../../research/github/app-permissions.md)
- **Statement**：スキーマの 57 の権限名のうち、Installation に現れたのは 28 だった。説明文がリポジトリに触れる `interaction_limits` は現れなかった。Installation に現れた 43 のうち 15 はスキーマにない権限名で、そのうち 5（`agent_tasks`、`license_compliance_alerts`、`repository_license_policy`、`repo_secret_scanning_dismissal_requests`、`secret_scanning_bypass_requests`）は GH-APP-PERMISSIONS-CATEGORIES の資料のデータにもない
- **Condition**：GH-APP-PERMISSIONS-INSTALLATION-OBSERVED と同じ記録

### GH-APP-PERMISSIONS-LEVELS-OBSERVED 要求どおりに発行された水準

- **Evidence**：Observed
- **Source**：[GitHub App Permissions](../../research/github/app-permissions.md)
- **Statement**：43 の権限名を一つずつ、付与した水準と、それより低い水準で要求すると、どれも要求どおりに発行された。要求どおりに発行された水準は本文の表のとおりで、設定画面で選べた最も高い水準は、表の最も高い水準と同じだった
- **Condition**：GH-APP-PERMISSIONS-INSTALLATION-OBSERVED と同じ記録

| 権限名 | 要求どおりに発行された水準 | スキーマ |
|---|---|---|
| `actions`、`administration`、`artifact_metadata`、`attestations`、`checks`、`code_quality`、`codespaces`、`contents`、`dependabot_secrets`、`deployments`、`discussions`、`environments`、`issues`、`merge_queues`、`packages`、`pages`、`pull_requests`、`repository_custom_properties`、`repository_hooks`、`secret_scanning_alerts`、`secrets`、`security_events`、`single_file`、`statuses`、`vulnerability_alerts` | `read`、`write` | あり（`read`、`write`） |
| `workflows` | `read`、`write` | あり（`write` だけ） |
| `repository_projects` | `read`、`write`、`admin` | あり（`read`、`write`、`admin`） |
| `metadata` | `read` | あり（`read`、`write`） |
| `actions_variables`、`agent_secrets`、`agent_tasks`、`agent_variables`、`codespaces_lifecycle_admin`、`codespaces_secrets`、`copilot_agent_settings`、`installation_repositories`、`license_compliance_alerts`、`repo_secret_scanning_dismissal_requests`、`repository_advisories`、`repository_creation`、`secret_scanning_bypass_requests` | `read`、`write` | なし |
| `codespaces_metadata`、`repository_license_policy` | `read` | なし |

`metadata`、`codespaces_metadata`、`repository_license_policy` は設定画面で `Read-only` だけを選べ、`repository_projects`（設定画面の `Projects`）だけが `Admin` を選べました。
分類と水準が変わらないことは、参照した公式資料から確定できません（GH-APP-PERMISSIONS-STABILITY）。
設定画面の項目と権限名の一つずつの対応も、参照した資料から確定できません（GH-APP-PERMISSIONS-SETTINGS-MAPPING）。

### GH-APP-PERMISSIONS-MAPPING Installation に現れた権限名の分類

- **Evidence**：Inferred
- **Source**：[GitHub App Permissions](../../research/github/app-permissions.md)、[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：Installation の `permissions` に現れた 43 の権限名（GH-APP-PERMISSIONS-INSTALLATION-OBSERVED）は、Repository permissions に当たる。設定画面の項目と権限名の組は、GH-APP-PERMISSIONS-CATEGORIES の資料のデータの表示名か、項目名と権限名の似かたで対応させたものである

`repository_projects` が `Projects` に当たることは、`admin` を選べた項目と権限名がそれぞれ一つだけだったこと（GH-APP-PERMISSIONS-LEVELS-OBSERVED）からも決まります。
設定画面の項目と権限名の一つずつの対応は、参照した資料から確定できません（GH-APP-PERMISSIONS-SETTINGS-MAPPING）。

### GH-APP-PERMISSIONS-SCHEMA-MISMATCH-OBSERVED スキーマと実際の権限名の食い違い

- **Evidence**：Observed
- **Source**：[GitHub App Permissions](../../research/github/app-permissions.md)
- **Statement**：スキーマの `email_addresses` を指定した要求は、GitHub App にすべての権限を付与した後も `422` で拒否された。GitHub App の `permissions` にあった権限名は `emails` だった。スキーマが `write` だけを定める `workflows` の `read` は、要求どおりに発行された
- **Condition**：GH-APP-PERMISSIONS-INSTALLATION-OBSERVED と同じ記録

### GH-APP-PERMISSIONS-NO-EXTRA-OBSERVED 付随する権限

- **Evidence**：Observed
- **Source**：[GitHub App Permissions](../../research/github/app-permissions.md)
- **Statement**：`201` が返ったすべての発行で、`metadata:read` のほかに要求していない権限は加わらず、要求した水準と異なる水準で返った権限もなかった。`write`、複数の権限、`workflows:write`、`administration:write` の要求も同じだった。`{"metadata":"read"}` だけの要求の応答は `metadata:read` だけだった
- **Condition**：GH-APP-PERMISSIONS-INSTALLATION-OBSERVED と同じ記録

`metadata:read` が加わる条件は、参照した公式資料から確定できません（GH-APP-METADATA-READ）。

### GH-APP-PERMISSIONS-UNGRANTED-OBSERVED 付与されていない権限と水準の要求

- **Evidence**：Observed
- **Source**：[GitHub App Permissions — 拒否された要求](../../research/github/app-permissions.md#拒否された要求)
- **Statement**：GitHub App に付与されていない権限と、付与された水準より高い水準を指定した要求は、どれも `422` で拒否され、権限を除くか水準を下げた発行はなかった。`message` は本文の表のとおりだった
- **Condition**：GH-APP-PERMISSIONS-INSTALLATION-OBSERVED と同じ Installation

| 要求 | `message` |
|---|---|
| 付与されていない権限、存在しない権限名、大文字を含む権限名 | `The permissions requested are not granted to this installation.` |
| 付与された水準より高い水準、`contents` の `admin` | `The level of access for permissions requested are not granted to this installation.` |
| `read`、`write`、`admin` 以外の水準（`READ`、`none`） | `There is at least one permission action that is not supported. It should be one of: "read", "write" or "admin".` |

付与されていない権限か水準への応答が常に拒否であるかは、参照した公式資料から確定できません（GH-APP-PERMISSIONS-UNGRANTED-RESPONSE）。
失敗の原因と応答コードの対応も、参照した公式資料から確定できません（GH-APP-ISSUANCE-422-CAUSE）。

### GH-APP-PERMISSIONS-NON-REPOSITORY-OBSERVED Installation に現れない権限の要求

- **Evidence**：Observed
- **Source**：[GitHub App Permissions](../../research/github/app-permissions.md)
- **Statement**：GitHub App には付与され、Installation には現れない権限（Organization permissions、Account permissions、Enterprise permissions の 94 の権限名）を指定した要求は、拒否されずに `201` が返り、指定した権限は除かれた。その権限だけの要求では、応答の `permissions` は `{}` で、`repositories` のキーがなかった。`{"contents":"read","members":"read"}` の応答は、`contents:read` と `metadata:read` だった
- **Condition**：GH-APP-PERMISSIONS-INSTALLATION-OBSERVED と同じ Installation

この応答は、付与されていない権限への要求が常に拒否されるとは限らないことを示します（GH-APP-PERMISSIONS-UNGRANTED-RESPONSE）。
`metadata:read` が加わる条件と、発行応答に `repositories` が含まれる条件は、参照した公式資料から確定できません（GH-APP-METADATA-READ、GH-APP-ISSUANCE-RESPONSE-PRESENCE）。

### GH-APP-PERMISSIONS-PENDING-OBSERVED 承認の前の権限の要求

- **Evidence**：Observed
- **Source**：[GitHub Single File Permission — Installation で承認する前の発行](../../research/github/single-file.md#installation-で承認する前の発行)
- **Statement**：`{"single_file":"read"}` を指定した発行は `422` で拒否され、権限を除いた発行はなかった。`message` は記録していない。承認の後の同じ要求は `201` だった
- **Condition**：個人アカウントの GitHub App に `Single file` を加え、Installation の側で承認する前に要求した

付与されていない権限への応答は、参照した公式資料から確定できません（GH-APP-PERMISSIONS-UNGRANTED-RESPONSE）。
失敗の原因と応答コードの対応も、参照した公式資料から確定できません（GH-APP-ISSUANCE-422-CAUSE）。

### GH-APP-PERMISSIONS-STABILITY 権限名の分類と水準の安定性

- **Evidence**：Unconfirmed
- **Source**：[REST API Description](https://github.com/github/rest-api-description)、[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：参照した公式資料は、権限名の分類と選べる水準を、GitHub が予告なく変えないことを定めていない
- **Confirmation**：公式資料に、権限名の分類と水準の互換性の記述があるかを確かめる

記録は、ある時点の個人アカウントの Installation での観測です（GH-APP-PERMISSIONS-INSTALLATION-OBSERVED、GH-APP-PERMISSIONS-LEVELS-OBSERVED）。

### GH-APP-PERMISSIONS-ORGANIZATION-INSTALLATION Organization の Installation の権限名

- **Evidence**：Unconfirmed
- **Source**：[Choosing permissions for a GitHub App](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/choosing-permissions-for-a-github-app)
- **Statement**：Organization の Installation の `permissions` にどの権限名が現れるかは、参照した資料から確定できない
- **Confirmation**：Organization にインストールした GitHub App で、Installation の `permissions` を記録する

個人アカウントの Installation の記録は GH-APP-PERMISSIONS-INSTALLATION-OBSERVED にあります。

### GH-APP-PERMISSIONS-SETTINGS-MAPPING 設定画面の項目と権限名の対応

- **Evidence**：Unconfirmed
- **Source**：[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：設定画面の項目と権限名の一つずつの対応は、参照した資料から確定できない
- **Confirmation**：権限を一つずつ付与して、Installation の `permissions` に現れる権限名を記録する

対応させた方法は GH-APP-PERMISSIONS-MAPPING に、記録は GH-APP-PERMISSIONS-LEVELS-OBSERVED にあります。

### GH-APP-PERMISSIONS-UNGRANTED-RESPONSE 付与されていない権限と水準への応答

- **Evidence**：Unconfirmed
- **Source**：[Generating an installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- **Statement**：参照した公式資料は、付与されていない権限か水準を要求したときに、発行を拒否するか、その権限を除いて発行するかを定めていない
- **Confirmation**：公式資料に、付与されていない権限の要求の扱いの記述があるかを確かめる

記録では、Installation に現れる権限名の付与されていない権限と水準は拒否され（GH-APP-PERMISSIONS-UNGRANTED-OBSERVED、GH-APP-PERMISSIONS-PENDING-OBSERVED）、Installation に現れない権限は除かれました（GH-APP-PERMISSIONS-NON-REPOSITORY-OBSERVED）。

## Single File and Contents

### GH-APP-SINGLE-FILE-PATH Single file のパスの指定

- **Evidence**：Documented
- **Source**：[Registering a GitHub App using URL parameters](https://docs.github.com/en/apps/sharing-github-apps/registering-a-github-app-using-url-parameters)
- **Quote**：
    - `single_file_name`：`` When you set the `single_file` permission to `read` or `write`, this field provides the path to the single file your GitHub App will manage. ``
    - `single_file_paths`：`` When you set the `single_file` permission to `read` or `write`, this array can store the paths for up to ten files that your GitHub App will manage. These files all receive the same permission set by `single_file`, and do not have separate individual permissions. ``
- **Statement**：GitHub App の登録パラメーターの `single_file_name` は、`single_file` の権限を `read` か `write` にしたときに、GitHub App が扱う単一のファイルのパスを与える。`single_file_paths` は最大 10 個のパスを持ち、どのファイルにも `single_file` の同じ水準が適用される

同じセルは、2 個以上のファイルを設定すると API が `multiple_single_files=true` を返すとしていますが、記録した発行応答と OpenAPI 定義のキーは `has_multiple_single_files` です（GH-APP-SINGLE-FILE-RESPONSE-OBSERVED、GH-APP-ISSUANCE-RESPONSE-SCHEMA）。

### GH-APP-SINGLE-FILE-SETTING-OBSERVED 設定画面の Single file

- **Evidence**：Observed
- **Source**：[GitHub App Permissions](../../research/github/app-permissions.md)
- **Statement**：`single_file` は、設定画面の項目のうちパスを指定する欄がある唯一の項目で（欄の説明は `The content paths to single files your app can access.`）、指定したファイルのパスと組で付与された
- **Condition**：GH-APP-PERMISSIONS-INSTALLATION-OBSERVED と同じ記録

パスは GitHub App の設定で決まり、発行 API の要求でパスを指定する項目はありません（GH-APP-ISSUANCE-REPOSITORIES、GH-APP-ISSUANCE-REPOSITORY-IDS、GH-APP-ISSUANCE-PERMISSIONS）。

### GH-APP-SINGLE-FILE-RESPONSE-OBSERVED Single file を含む発行応答

- **Evidence**：Observed
- **Source**：[GitHub App Permissions](../../research/github/app-permissions.md)
- **Statement**：`single_file` を含む要求の発行応答にだけ、`single_file`（パスの文字列）、`has_multiple_single_files`、`single_file_paths`（パスの配列）のキーが加わった
- **Condition**：GH-APP-PERMISSIONS-INSTALLATION-OBSERVED と同じ記録で、`Single file` のパスに `README.md` を指定した

ほかのパスを指定したときの `single_file_paths` の値の形は、参照した資料から確定できません（GH-APP-SINGLE-FILE-RESPONSE-PATHS-FORMAT）。

### GH-APP-SINGLE-FILE-RESPONSE-PATHS 発行応答の読めるファイルのパス

- **Evidence**：Observed
- **Source**：[GitHub Single File Permission — GATES の照合を通ったポリシー読み取りトークン](../../research/github/single-file.md#gates-の照合を通ったポリシー読み取りトークン)
- **Statement**：ポリシー読み取りトークンの発行応答は、`single_file_paths` が文字列の配列で、要素が GATES のリポジトリポリシーのパスの 1 つだけであることを求める GATES の照合を通り、そのトークンでリポジトリポリシーを読めた
- **Condition**：GitHub App の `Single file` のパスと GATES のリポジトリポリシーのパスを、どちらも `.github/gates-policy.yml` だけにした Installation

このため、発行応答の `single_file_paths` は `.github/gates-policy.yml` の 1 つだけを要素に持つ配列だったと推論できます。
応答そのものは GATES の外に出ないため記録していません。
ほかのパスを指定したときの値の形は、参照した資料から確定できません（GH-APP-SINGLE-FILE-RESPONSE-PATHS-FORMAT）。

### GH-APP-SINGLE-FILE-RESPONSE-PATHS-FORMAT 発行応答の `single_file_paths` の値

- **Evidence**：Unconfirmed
- **Source**：[REST API Description](https://github.com/github/rest-api-description)
- **Statement**：発行応答の `single_file_paths` の値が、ほかのパスの指定でも、指定したパスだけを要素に持つ配列になることは、参照した資料から確定できない
- **Confirmation**：`Single file` のパスを変えて発行した応答の `single_file_paths` を記録する

記録したキーは GH-APP-SINGLE-FILE-RESPONSE-OBSERVED に、GATES の照合を通った記録は GH-APP-SINGLE-FILE-RESPONSE-PATHS にあります。

### GH-APP-CONTENTS-READ-PERMISSION Contents API の取得に要る権限

- **Evidence**：Documented
- **Source**：[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：資料の表は、`GET /repos/{owner}/{repo}/contents/{path}` に要る権限として `Contents` の `read` だけを挙げ、`single_file` を挙げない

### GH-APP-SINGLE-FILE-ENDPOINTS Single file の権限で使えるエンドポイント

- **Evidence**：Unconfirmed
- **Source**：[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：参照した公式資料は、`single_file` の権限で使えるエンドポイントと、`single_file:read` のトークンで指定したパスのほかのファイルを読めないことを定めていない
- **Confirmation**：公式資料に、`single_file` の権限で使えるエンドポイントの記述があるかを確かめる

資料の表は GH-APP-CONTENTS-READ-PERMISSION にあります。
指定したパスを読めることと、ほかのファイルを読めないことは、GitHub の保証ではなく、記録だけによります（GH-APP-SINGLE-FILE-READ-OBSERVED、GH-APP-SINGLE-FILE-OTHER-PATHS-OBSERVED）。

### GH-APP-CONTENTS-REF-DEFAULT Contents API の `ref` の既定

- **Evidence**：Documented
- **Source**：[REST API endpoints for repository contents](https://docs.github.com/en/rest/repos/contents?apiVersion=2026-03-10)
- **Quote**：
    - `ref`：`The name of the commit/branch/tag. Default: the repository’s default branch.`
- **Statement**：`GET /repos/{owner}/{repo}/contents/{path}` は、`ref` を省くと既定ブランチを読む

### GH-APP-CONTENTS-DIRECTORY-SYMLINK Contents API のディレクトリとシンボリックリンク

- **Evidence**：Documented
- **Source**：[REST API endpoints for repository contents](https://docs.github.com/en/rest/repos/contents?apiVersion=2026-03-10)
- **Quote**：`If the content is a directory: The response will be an array of objects, one object for each item in the directory. If the content is a symlink and the symlink's target is a normal file in the repository, then the API responds with the content of the file. Otherwise, the API responds with an object describing the symlink itself.`
- **Statement**：パスがディレクトリなら配列を返す。シンボリックリンクのリンク先がリポジトリの通常のファイルならそのファイルの内容を、そうでなければシンボリックリンクそのものを表すオブジェクトを返す

### GH-APP-CONTENTS-SIZE Contents API のファイルの大きさ

- **Evidence**：Documented
- **Source**：[REST API endpoints for repository contents](https://docs.github.com/en/rest/repos/contents?apiVersion=2026-03-10)
- **Quote**：
    - `Between 1-100 MB: Only the raw or object custom media types are supported. Both will work as normal, except that when using the object media type, the content field will be an empty string and the encoding field will be "none".`
    - `Greater than 100 MB: This endpoint is not supported.`
- **Statement**：1 MB を超え 100 MB 以下のファイルは `raw` と `object` のメディアタイプだけが対応し、`object` では `content` が空文字列、`encoding` が `none` になる。100 MB を超えるファイルには対応しない

同じ資料は、すべての機能が使える場合を「1 MB or smaller」としており、「Between 1-100 MB」とは 1 MB ちょうどで重なります。
Statement は、上限を含むと明示した「1 MB or smaller」に 1 MB ちょうどを当て、「Greater than 100 MB」に当たらない 100 MB ちょうどを「Between 1-100 MB」に当てて読んでいます。

### GH-APP-SINGLE-FILE-READ-OBSERVED 指定したパスの取得

- **Evidence**：Observed
- **Source**：[GitHub Single File Permission](../../research/github/single-file.md)
- **Statement**：実効権限は `single_file:read` と `metadata:read` で、`GET /installation/repositories` は要求した対象だけを返した。private リポジトリの `.github/gates-policy.yml` は `200` で、`ref` を省くと既定ブランチのファイルを返した。`X-Accepted-GitHub-Permissions` は `contents=read` だった。`GET /repos/{owner}/{repo}` は、付随する `metadata:read` で `200` だった
- **Condition**：個人アカウントの Installation で、`Single file` を `Read-only`、パス `.github/gates-policy.yml` で付与し、`{"single_file":"read"}` だけを要求して発行したトークン

ほかのファイルを読めないことと、Organization の Installation での振る舞いは、参照した資料から確定できません（GH-APP-SINGLE-FILE-ENDPOINTS、GH-APP-SINGLE-FILE-ORGANIZATION）。

### GH-APP-SINGLE-FILE-OTHER-PATHS-OBSERVED 指定していないパスと対象でないリポジトリ

- **Evidence**：Observed
- **Source**：[GitHub Single File Permission](../../research/github/single-file.md)
- **Statement**：同じリポジトリのほかのファイル、存在しないファイル、大文字にしたパス、`..` を含むパス、親のディレクトリ、ルートの一覧、Git の tree と blob、`readme`、tarball、zipball、コミットとブランチの一覧は、どれも `403`（`Resource not accessible by integration`）だった。Installation の対象で、要求していない private リポジトリの指定したパスは `404` だった。Installation の対象外の公開リポジトリのファイルは、指定したパスの外でも読めた
- **Condition**：GH-APP-SINGLE-FILE-READ-OBSERVED と同じトークン

ほかのファイルを読めないことは、参照した公式資料から確定できません（GH-APP-SINGLE-FILE-ENDPOINTS）。

### GH-APP-SINGLE-FILE-PATH-STATE-OBSERVED 指定したパスに有効なファイルがない場合

- **Evidence**：Observed
- **Source**：[GitHub Single File Permission — 指定したパスに有効なファイルがない場合](../../research/github/single-file.md#指定したパスに有効なファイルがない場合)
- **Statement**：指定したパスの状態ごとの応答は、本文の表のとおりだった
- **Condition**：GH-APP-SINGLE-FILE-READ-OBSERVED と同じトークンで、指定したパスの状態を変えた

| 指定したパスの状態 | 応答 |
|---|---|
| ファイルがない | `404`（`Not Found`） |
| 0 バイトのファイル | `200`、`content` が空文字列 |
| ディレクトリ | `200`、配列 |
| 指定したパスの外のファイルを指すシンボリックリンク | `200`、`type` が `file` で、リンク先のファイルの内容。指定したパスのファイルと見分けられない |
| 存在しないファイルを指すシンボリックリンク | `200`、`type` が `symlink` |
| 1 MB を超えるファイル | `200`、`encoding` が `none`、`content` が空文字列。`raw` ではファイルの内容そのもの |

空のリポジトリでの応答は、参照した資料から確定できません（GH-APP-SINGLE-FILE-EMPTY-REPOSITORY）。

### GH-APP-SINGLE-FILE-PATH-MISMATCH パスの食い違いの見分け方

- **Evidence**：Inferred
- **Source**：[GitHub Single File Permission](../../research/github/single-file.md)
- **Statement**：指定したパスにファイルがない場合の応答は `404`（GH-APP-SINGLE-FILE-PATH-STATE-OBSERVED）、指定していないパスの応答は存在するかどうかにかかわらず `403` だった（GH-APP-SINGLE-FILE-OTHER-PATHS-OBSERVED）。この記録が続く限り、GitHub App の `Single file` のパスが読もうとしたパスと異なる場合は、ファイルがない場合と応答コードで分かれる

GitHub App のパスを変えて確かめてはいません（GH-APP-SINGLE-FILE-PATH-MISMATCH-RESPONSE）。

### GH-APP-SINGLE-FILE-PATH-MISMATCH-RESPONSE GitHub App のパスと読もうとしたパスが異なるときの応答

- **Evidence**：Unconfirmed
- **Source**：[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：参照した公式資料は、GitHub App の `Single file` のパスが読もうとしたパスと異なるときの応答を定めていない
- **Confirmation**：GitHub App の `Single file` のパスを変えて、元のパスを読んだ応答を記録する

記録からの推論は GH-APP-SINGLE-FILE-PATH-MISMATCH にあります。

### GH-APP-SINGLE-FILE-EMPTY-REPOSITORY 空のリポジトリでの応答

- **Evidence**：Unconfirmed
- **Source**：[REST API endpoints for repository contents](https://docs.github.com/en/rest/repos/contents?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、コミットのないリポジトリで、`single_file:read` のトークンで指定したパスを読んだときの応答を定めていない
- **Confirmation**：コミットのないリポジトリで指定したパスを読み、応答を記録する

記録したパスの状態ごとの応答は GH-APP-SINGLE-FILE-PATH-STATE-OBSERVED にあります。

### GH-APP-SINGLE-FILE-ORGANIZATION Organization の Installation での Single file

- **Evidence**：Unconfirmed
- **Source**：[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：Organization の Installation での `single_file` の権限の振る舞いは、参照した資料から確定できない
- **Confirmation**：Organization にインストールした GitHub App で、GH-APP-SINGLE-FILE-READ-OBSERVED と同じ取得を記録する

個人アカウントの Installation の記録は GH-APP-SINGLE-FILE-READ-OBSERVED にあります。

### GH-APP-CONTENTS-WRITE-PERMISSION ファイルの書き込みに要る権限

- **Evidence**：Documented
- **Source**：[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：資料の表は、`PUT /repos/{owner}/{repo}/contents/{path}` と `DELETE /repos/{owner}/{repo}/contents/{path}` を `Contents` の `write` で使えるとし、同じエンドポイントを `Workflows` の `write` の表にも、追加の権限が要るものとして挙げる

### GH-APP-CONTENTS-WORKFLOW-SCOPE `.github/workflows` の変更に要るスコープ

- **Evidence**：Documented
- **Source**：[REST API endpoints for repository contents](https://docs.github.com/en/rest/repos/contents?apiVersion=2026-03-10)
- **Quote**：`OAuth app tokens and personal access tokens (classic) need the repo scope to use this endpoint. The workflow scope is also required in order to modify files in the .github/workflows directory.`
- **Statement**：OAuth アプリのトークンと classic の個人アクセストークンでは、`.github/workflows` のファイルの変更に `workflow` のスコープが要る

### GH-APP-SINGLE-FILE-WRITE Single file の書き込み

- **Evidence**：Unconfirmed
- **Source**：[Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
- **Statement**：参照した公式資料は、`single_file:write` のトークンで指定したパスのファイルを書き込めるかと、GitHub App が `Workflows` の `write` を要するパスの範囲を定めていない
- **Confirmation**：公式資料に記述があるかを確かめる
