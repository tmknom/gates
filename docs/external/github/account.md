# GitHub Owner and Repository Constraints

この文書は、GitHub.com のオーナーとリポジトリの識別子と名前の仕様を、GitHub の公式資料と、GitHub から取得した値の調査記録を根拠に、ID の付いた条項に分けて整理したものです。
GitHub の公式資料そのものではなく、GitHub の仕様が変更された場合は、該当する公式資料を確認し、Documented の条項の Quote が資料に残っているかを確かめます。

- **対象**：GitHub.com の個人アカウント（`User`）と Organization、リポジトリの識別子と名前
- **対象外**：GitHub Enterprise Server。OIDC JWT の Claim が示す識別子と名前は [GitHub Actions OIDC Constraints](oidc.md) が扱う
- **取得した値の調査記録**：[GitHub Repository Identity](../../research/github/repository-identity.md)。取得日、取得方法、記録した応答はこの記録にある
- **REST API のバージョン**：`2026-03-10` の資料を参照した

各条項の Evidence は、Statement がどのように知られたかを表します。
Documented は公式資料の記述、Published は GitHub が公開するエンドポイントから取得した値、Observed は実環境で観測した値、Inferred はそれらの条項から導いた解釈、Unconfirmed は参照した公式資料で確定できない事項です。
Published と Observed は、記録した時点と条件での値で、将来やほかの条件でも同じ値であることを GitHub が保証したものではありません。
Documented の条項の Quote は、Statement の根拠となる公式資料の原文です。
公式資料の表、スキーマ、応答コードの一覧が挙げる名前と値の列挙と、公式資料の例を根拠にする条項にはありません。
Condition は Statement が成り立つ条件で、Observed の条項では記録した条件です。
Unconfirmed の条項には、確定に要る確認を Confirmation に書きます。

## Owners and Repositories

### GH-ACCOUNT-REPOSITORY-OWNER リポジトリのオーナー

- **Evidence**：Documented
- **Source**：[Creating a new repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-new-repository)
- **Quote**：`You can create a new repository on your personal account or any organization where you have sufficient permissions.`
- **Statement**：リポジトリは、個人アカウント（`User`）か、十分な権限を持つ Organization をオーナーとして作成できる

原文は、ほかの種類のアカウントをリポジトリのオーナーにできるかを書いていません。

### GH-ACCOUNT-REPOSITORY-REPRESENTATION REST API のリポジトリの表現

- **Evidence**：Documented
- **Source**：[REST API — Repositories](https://docs.github.com/en/rest/repos/repos?apiVersion=2026-03-10)
- **Statement**：公式資料のリポジトリの応答のスキーマは、`id`、`full_name`、`owner` を必須のフィールドに挙げ、`owner` のフィールドに `login`、`id`、`type` を挙げる

スキーマは `full_name` を文字列とするだけで、値の形は定めていません（GH-ACCOUNT-FULL-NAME-EXAMPLE）。

### GH-ACCOUNT-FULL-NAME-EXAMPLE 公式の応答の例の `full_name`

- **Evidence**：Documented
- **Source**：[REST API Description](https://github.com/github/rest-api-description)
- **Statement**：公式の OpenAPI 定義の応答の例では、`full_name` はオーナーの名前とリポジトリの名前を `/` でつないだ値（`octo-org/octo-repo` など）である

### GH-ACCOUNT-NAME-CASE REST API のパスの名前の大文字小文字

- **Evidence**：Documented
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Quote**：
    - `org`：`The organization name. The name is not case sensitive.`
    - `owner`：`The account owner of the repository. The name is not case sensitive.`
    - `repo`：`The name of the repository without the .git extension. The name is not case sensitive.`
- **Statement**：REST API のパスパラメーターの `org`、`owner`、`repo` の名前は、大文字小文字を区別しない

同じ資料の `username` の説明は「The handle for the GitHub user account.」だけです（GH-ACCOUNT-USERNAME-CASE）。

### GH-ACCOUNT-USERNAME-CASE REST API のパスの `username` の大文字小文字

- **Evidence**：Unconfirmed
- **Source**：[REST API — GitHub Apps](https://docs.github.com/en/rest/apps/apps?apiVersion=2026-03-10)
- **Statement**：参照した公式資料は、REST API のパスパラメーターの `username` が大文字小文字を区別するかを定めていない
- **Confirmation**：公式資料に `username` の大文字小文字の記述があるかを確かめる

## Names

### GH-ACCOUNT-REPOSITORY-NAME-RULES 新しいリポジトリの名前

- **Evidence**：Documented
- **Source**：[Creating a new repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-new-repository)
- **Quote**：`` The repository name must not exceed 100 characters, and can only contain ASCII letters, digits, and the characters `.`, `-`, and `_`. ``
- **Statement**：リポジトリの名前は 100 文字以下で、ASCII の英字、数字、`.`、`-`、`_` だけからなる
- **Condition**：リポジトリを新しく作成する

### GH-ACCOUNT-REPOSITORY-NAME-EXCEPTIONS リポジトリの名前の例外

- **Evidence**：Unconfirmed
- **Source**：[Creating a new repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-new-repository)
- **Statement**：参照した公式資料は、名前が `.` か `..` であるリポジトリの扱いと、GH-ACCOUNT-REPOSITORY-NAME-RULES に合わない名前の既存のリポジトリがあるかを定めていない
- **Confirmation**：公式資料に、これらの名前の扱いと既存のリポジトリの名前の規則の記述があるかを確かめる

### GH-ACCOUNT-EMU-USERNAME-SHORTCODE Enterprise Managed Users のユーザー名の末尾

- **Evidence**：Documented
- **Source**：[Username considerations for external authentication](https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/iam-configuration-reference/username-considerations-for-external-authentication)
- **Quote**：
    - `On GitHub.com, GitHub also adds an underscore and your enterprise's shortcode to the end of each username.`
    - `Each enterprise that uses managed user accounts is associated with a shortcode, which is an alphanumeric string between three and eight characters.`
    - `Usernames, including underscore and short code, must not exceed 39 characters.`
- **Statement**：GitHub はユーザー名の末尾に、アンダースコアと、企業のショートコード（3〜8 文字の英数字）を加える。ユーザー名は、アンダースコアとショートコードを含めて 39 文字以下である
- **Condition**：GitHub.com の Enterprise Managed Users のアカウント

### GH-ACCOUNT-EMU-USERNAME-DASH Enterprise Managed Users の正規化したユーザー名のダッシュ

- **Evidence**：Documented
- **Source**：[Username considerations for external authentication](https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/iam-configuration-reference/username-considerations-for-external-authentication)
- **Quote**：`Note that normalized usernames also can't start or end with a dash. They also can't contain two consecutive dashes.`
- **Statement**：正規化したユーザー名は、ダッシュで始まることも終わることもできず、連続したダッシュも含められない
- **Condition**：GitHub.com の Enterprise Managed Users のアカウント

### GH-ACCOUNT-EMU-USERNAME-CHARACTERS Enterprise Managed Users の資料のユーザー名の文字

- **Evidence**：Documented
- **Source**：[Username considerations for external authentication](https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/iam-configuration-reference/username-considerations-for-external-authentication)
- **Quote**：`` Usernames for user accounts on GitHub can only contain alphanumeric characters and dashes (`-`). ``
- **Statement**：Enterprise Managed Users の資料は、GitHub のユーザーアカウントのユーザー名は英数字とダッシュ（`-`）だけを含められるとする

同じ資料は、Enterprise Managed Users のユーザー名にアンダースコアを加えるとしています（GH-ACCOUNT-EMU-USERNAME-SHORTCODE）。
そのため、この文をすべてのユーザー名に当てはまる規則としては読めません（GH-ACCOUNT-OWNER-NAME-RULES）。

### GH-ACCOUNT-OWNER-NAME-RULES 個人アカウントと Organization の名前の規則

- **Evidence**：Unconfirmed
- **Source**：[Username considerations for external authentication](https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/iam-configuration-reference/username-considerations-for-external-authentication)
- **Statement**：参照した公式資料は、個人アカウントと Organization に一様に適用できる名前の文字、長さの上限、ダッシュの位置の規則を定めていない
- **Confirmation**：個人アカウントと Organization の名前の規則を定める公式資料があるかを確かめる

Enterprise Managed Users の資料の記述（GH-ACCOUNT-EMU-USERNAME-CHARACTERS、GH-ACCOUNT-EMU-USERNAME-SHORTCODE、GH-ACCOUNT-EMU-USERNAME-DASH）は、Enterprise Managed Users のアカウントの名前の規則です。
Organization の名前は、この資料の対象外です。

## Enterprise Managed Users

### GH-ACCOUNT-EMU-REPOSITORY Enterprise Managed Users のアカウントが所有できるリポジトリ

- **Evidence**：Documented
- **Source**：[Abilities and restrictions of managed user accounts](https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/understanding-iam-for-enterprises/abilities-and-restrictions-of-managed-user-accounts)
- **Quote**：`If you allow managed user accounts to create repositories owned by their user accounts, they can only own private repositories and can only invite other enterprise members to collaborate on their user-owned repositories.`
- **Statement**：個人アカウントのリポジトリの作成を許可された場合も、所有できるのは private リポジトリだけである
- **Condition**：GitHub.com の Enterprise Managed Users のアカウント

### GH-ACCOUNT-EMU-APP-INSTALL Enterprise Managed Users のアカウントへの GitHub App のインストール

- **Evidence**：Documented
- **Source**：[Abilities and restrictions of managed user accounts](https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/understanding-iam-for-enterprises/abilities-and-restrictions-of-managed-user-accounts)
- **Quote**：
    - `Cannot install GitHub Apps on their user accounts, unless the app is a privileged app.`
    - `Can install GitHub Apps on a repository if the app doesn't request organization permissions and if the managed user account has admin access to the repository.`
- **Statement**：特権アプリを除き、GitHub App を自身の個人アカウントにはインストールできない。GitHub App が Organization permissions を要求せず、そのアカウントがリポジトリの管理者権限を持つ場合は、そのリポジトリに GitHub App をインストールできる
- **Condition**：GitHub.com の Enterprise Managed Users のアカウント

### GH-ACCOUNT-EMU-HOSTED-RUNNER Enterprise Managed Users のアカウントのリポジトリの Runner

- **Evidence**：Documented
- **Source**：[Abilities and restrictions of managed user accounts](https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/understanding-iam-for-enterprises/abilities-and-restrictions-of-managed-user-accounts)
- **Quote**：`While GitHub-hosted runners can be used in repositories owned by organizations, they are not available for repositories owned by managed user accounts.`
- **Statement**：GitHub がホストする Runner を使えない
- **Condition**：Enterprise Managed Users のアカウントが所有するリポジトリ

## Repository ID

### GH-ACCOUNT-REPOSITORY-ID-IMMUTABLE 不変形式の `sub` の Repository ID

- **Evidence**：Documented
- **Source**：[GitHub Changelog — Immutable subject claims](https://github.blog/changelog/2026-04-23-immutable-subject-claims-for-github-actions-oidc-tokens/)
- **Quote**：`` If a repository or organization name was recycled, a new owner could mint tokens with the same subject claim, potentially gaining unauthorized access to cloud resources that still trusted the original identity. The new format appends immutable owner and repository IDs to the claim (e.g., `repo:octocat@123456/my-repo@456789:ref:refs/heads/main`), ensuring each claim is permanently tied to the original repository. ``
- **Statement**：不変形式の `sub` に加える Owner ID と Repository ID を「immutable owner and repository IDs」と呼び、この形式で各 `sub` が元のリポジトリに永続的に結び付くとする。名前が再利用されると、別のオーナーが同じ `sub` の JWT を得られることへの対策である

### GH-ACCOUNT-RENAME-REDIRECT 名前を変更したリポジトリへの転送

- **Evidence**：Documented
- **Source**：[Renaming a repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/renaming-a-repository)
- **Quote**：`` In addition to redirecting web traffic, all `git clone`, `git fetch`, or `git push` operations targeting the previous location will continue to function as if made on the new location. ``
- **Statement**：Web の参照と、旧名を指す `git clone`、`git fetch`、`git push` は、新しい名前のリポジトリに転送される
- **Condition**：リポジトリの名前を変更した

### GH-ACCOUNT-RENAME-REUSE 旧名で作ったリポジトリと転送

- **Evidence**：Documented
- **Source**：[Renaming a repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/renaming-a-repository)
- **Quote**：`If you create a new repository under your account in the future, do not reuse the original name of the renamed repository. If you do, redirects to the renamed repository will no longer work.`
- **Statement**：旧名を指す参照の転送（GH-ACCOUNT-RENAME-REDIRECT）は効かなくなる
- **Condition**：名前を変更したリポジトリの旧名で、新しいリポジトリを作成した

### GH-ACCOUNT-GET-REPOSITORY-301 リポジトリの取得の `301`

- **Evidence**：Documented
- **Source**：[REST API — Repositories](https://docs.github.com/en/rest/repos/repos?apiVersion=2026-03-10#get-a-repository)
- **Statement**：`GET /repos/{owner}/{repo}` の資料の HTTP response status codes の一覧は、`301`（Moved permanently）を含む

資料は、どの場合に `301` を返すかを書いていません。
旧名で取得した記録は GH-ACCOUNT-OLD-NAME-OBSERVED にあります。

### GH-ACCOUNT-RENAME-OBSERVED 名前を変更したリポジトリの `id`

- **Evidence**：Observed
- **Source**：[GitHub Repository Identity](../../research/github/repository-identity.md#改名と作り直しでの-repository-id)
- **Statement**：名前の変更の前と後で、REST API の `id` は同じである。Installation の対象のリポジトリでも同じである
- **Condition**：個人アカウントの private リポジトリの名前を変更した

移管の前と後の `id` は、参照した公式資料から確定できません（GH-ACCOUNT-REPOSITORY-ID-REUSE）。

### GH-ACCOUNT-OLD-NAME-OBSERVED 旧名でのリポジトリの取得

- **Evidence**：Observed
- **Source**：[GitHub Repository Identity](../../research/github/repository-identity.md#改名と作り直しでの-repository-id)
- **Statement**：旧名を指定した `GET /repos/{owner}/{repo}` は、名前を変更したリポジトリを返す。`301` が返ったかは記録していない
- **Condition**：個人アカウントの private リポジトリの名前を変更した後

### GH-ACCOUNT-RECREATE-OBSERVED 作り直したリポジトリの `id`

- **Evidence**：Observed
- **Source**：[GitHub Repository Identity](../../research/github/repository-identity.md#改名と作り直しでの-repository-id)
- **Statement**：作り直したリポジトリの `id` は、削除したリポジトリの `id` と異なる。削除したリポジトリの `id` を指定した `GET /repositories/{id}` は、作り直した後も `404` である
- **Condition**：個人アカウントの private リポジトリを削除し、同じ名前で作り直した

Repository ID がほかのリポジトリに再び割り当てられないことは、参照した公式資料から確定できません（GH-ACCOUNT-REPOSITORY-ID-REUSE）。

### GH-ACCOUNT-REPOSITORY-ID-STABLE Repository ID の扱い

- **Evidence**：Inferred
- **Source**：[GitHub Changelog — Immutable subject claims](https://github.blog/changelog/2026-04-23-immutable-subject-claims-for-github-actions-oidc-tokens/)、[OIDC reference — Example: Using system-generated GUIDs](https://docs.github.com/en/actions/reference/security/oidc#example-using-system-generated-guids)
- **Statement**：GitHub が Repository ID を「immutable」と呼び、名前の再利用への対策に使うこと（GH-ACCOUNT-REPOSITORY-ID-IMMUTABLE）と、`repository_id` が改名で変わらないこと（[GitHub Actions OIDC Constraints](oidc.md) の GH-OIDC-REPOSITORY-ID-RENAME）から、GitHub は Repository ID を、改名で変えず、ほかのリポジトリに割り当てない識別子として扱っていると読める

### GH-ACCOUNT-REPOSITORY-ID-REUSE Repository ID の再割り当てと移管

- **Evidence**：Unconfirmed
- **Source**：[Transferring a repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/transferring-a-repository)、[Deleting a repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/deleting-a-repository)、[Restoring a deleted repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository)
- **Statement**：参照した公式資料は、Repository ID がほかのリポジトリに再び割り当てられないこと、移管で変わらないこと、削除したリポジトリを復元したときに元の ID に戻ることを定めていない
- **Confirmation**：公式資料にこれらの記述があるかを確かめる。リポジトリを移管するか、削除して復元し、前と後の `id` を記録する

移管、削除、復元の資料は、ID に触れていません。
記録した値は GH-ACCOUNT-RENAME-OBSERVED と GH-ACCOUNT-RECREATE-OBSERVED にあります。
