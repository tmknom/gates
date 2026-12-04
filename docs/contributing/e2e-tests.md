# E2E Tests

デプロイした GATES を Docker Action から呼び、発行、後続ステップでの利用、失効、失敗時の挙動、資格情報の非出力を確かめる E2E テストです。
Action の入力の検証が止める Payload を GATES がどう拒否するかは、Lambda を直接 Invoke する E2E テストで確かめます。
GitHub と AWS の挙動に依存する事項は、許可オーナーのリポジトリのワークフローでしか確かめられません（[GitHub Actions Design](../design/github-actions.md)）。
E2E テストのワークフローは本リポジトリの `.github/workflows/` に置き、試験用のリポジトリに写して実行します。
本リポジトリには接続情報を登録しないため、ワークフローは `workflow_dispatch` だけで起動するようにしています。

## Workflows

| ファイル | 確かめること |
| --- | --- |
| [_e2e-success.yml](../../.github/workflows/_e2e-success.yml) | 対象の件数、並び、表記、区切りの空白を変えた発行と、書き込みの水準や複数の権限を要求した発行、トークンから見える対象と、許される操作と拒否される操作、Output の形、後続ステップの環境に AWS 一時認証情報がないこと、post-entrypoint が失効させたトークンが `401` で拒否されること |
| [_e2e-interval.yml](../../.github/workflows/_e2e-interval.yml) | 温まった Lambda の実行環境に、直前の Invoke から 1 分前後空けた Invoke を 5 回続け、すべて成功すること |
| [_e2e-failure.yml](../../.github/workflows/_e2e-failure.yml) | 成功する設定から 1 つの条件だけを変えた各事例で、Action が段階を示す注釈を書いて失敗し、Output を書かず、post-entrypoint が失効を試みずに終わること |
| [_e2e-payload-rejection.yml](../../.github/workflows/_e2e-payload-rejection.yml) | Action を使わずに Lambda を直接 Invoke し、成功する Payload から 1 つの条件だけを変えた各事例を、GATES が定めたエラーコードと固定の文言で拒否し、トークンを返さないこと |
| [_e2e-cancel.yml](../../.github/workflows/_e2e-cancel.yml) | 後続ステップが失敗したジョブと、後続ステップの実行中にキャンセルしたジョブで、post-entrypoint がトークンを失効させること。メインの処理の最中に SIGINT を受けた Action が、受けた時点に応じて終えること |
| [_e2e-protected.yml](../../.github/workflows/_e2e-protected.yml) | 検証環境の固定の保護対象の一覧で、保護対象の条件を満たさない要求が、GitHub に届く前に認可拒否になり、Action の結果と注釈に表れること |
| [_e2e-repository-policy.yml](../../.github/workflows/_e2e-repository-policy.yml) | 検証環境の対象に置いたリポジトリポリシーの内容の違いで、リポジトリポリシーが許す要求の発行と、リポジトリポリシーか保護対象の一覧の片方だけが許さない要求、リポジトリポリシーのない対象、対象の件数の上限による認可拒否 |
| [_e2e-claim-conditions.yml](../../.github/workflows/_e2e-claim-conditions.yml) | 検証環境の固定の保護対象の一覧とリポジトリポリシーの Claim の条件で、条件を満たす許可 Caller の権限の上限の和に含まれる要求が認可を通ること、2 つ目の対象が提供する Reusable Workflow からの発行と、条件を満たさない要求の拒否 |
| [_e2e-reusable-issue-token.yml](../../.github/workflows/_e2e-reusable-issue-token.yml) | 2 つ目の対象の既定ブランチに置き、`_e2e-claim-conditions.yml` から呼ばれる。Action でトークンを受け取り、結果だけを返す |
| [_e2e-reusable-credential-leak.yml](../../.github/workflows/_e2e-reusable-credential-leak.yml) | ほかのワークフローから呼ばれ、同じワークフロー実行の完了したジョブのログ全体に、資格情報の文字列がないこと |

ログの検索は、資格情報が漏れていないことを保証しません。
資格情報を出さない仕組みの本体は Action のマスクと出力の設計で、検索はそれが崩れたときに気づくための確認です。

Action を使うワークフローは、Action を commit SHA で参照します。
Action を変えたときは、各ファイルの `uses:` の SHA を、試す commit に変えます。

Lambda を呼ぶ E2E のワークフローは、どれも同じ `concurrency` のグループに入り、同時に動きません。
間隔の試験は、ほかの Invoke が同じ実行環境に割り込むと間隔が崩れるためです。

### Success Cases

`_e2e-success.yml` の各事例は、`repositories` か `permissions` の入力の一方だけを変えます。

| 事例 | `repositories` の入力 | `permissions` の入力 | Output の `permissions` |
| --- | --- | --- | --- |
| `single` | 1 つ目の対象 | `contents:read` | `contents:read,metadata:read` |
| `multiple` | 1 つ目と 2 つ目の対象 | `contents:read` | `contents:read,metadata:read` |
| `reversed` | 2 つ目と 1 つ目の対象 | `contents:read` | `contents:read,metadata:read` |
| `letter-case` | 1 つ目の対象のオーナー名とリポジトリ名を大文字にしたもの | `contents:read` | `contents:read,metadata:read` |
| `whitespace` | 1 つ目と 2 つ目の対象。要素の前後に改行、スペース、タブを置く | `contents:read` | `contents:read,metadata:read` |
| `write` | 1 つ目の対象 | `contents:read,issues:write` | `contents:read,issues:write,metadata:read` |
| `multiple-permissions` | 1 つ目の対象 | `contents:read,issues:read` | `contents:read,issues:read,metadata:read` |
| `metadata` | 1 つ目の対象 | `contents:read,metadata:read` | `contents:read,metadata:read` |

Output の `permissions` は、GitHub が発行したトークンの権限で、GitHub が付ける `metadata:read` を含みます。
`write` と `multiple-permissions` の権限は、検証用の GitHub App に付与し、発行上限にも含めておきます（[Testing Environment Setup](setup-environment.md)）。
検証用の GitHub App が書き込みを許すのは Issues だけのため、書き込みの水準は `issues:write` で確かめます。
発行上限は `issues` の `write` だけを含むため、`multiple-permissions` の `issues:read` は水準の包含で発行されます。
1 つ目の対象は保護対象で、試験用のリポジトリを許可 Caller にしているため、1 つ目の対象を含む事例は許可 Caller の発行を、2 つ目の対象も含む事例は保護対象でない対象と混ぜた発行を確かめます。

大文字にした要求が通るのは、GATES が名前を ASCII の範囲で大文字小文字を区別せずに比べ（[Request and Response](../design/request-response.md#名前の文字種と比較規則)）、GitHub の発行 API も大文字小文字の違う名前を受け付けるためです（[GitHub Installation Access Token](../research/github/installation-access-token.md#名前の大文字小文字を変えた発行)）。
区切りは `,` だけで、改行は区切りになりません。
前後の空白は Action が除きます（[GitHub Actions Design](../design/github-actions.md)）。

どの事例でも、発行したトークンで次を確かめます。
書き込みの試験のパス、ref、ラベルの名前は実行ごとに一意にし、想定に反して作られた場合はジョブを失敗させて、その名前を注釈に示します。
作られたものは運用者が消します。

| 確認 | 方法 | 期待する結果 |
| --- | --- | --- |
| トークンから見える対象 | `GET /installation/repositories` | `total_count` が要求した件数で、`full_name` の集合が GitHub 上の表記の要求した対象と一致する |
| 内容の読み取り | 要求した各対象の `README.md` の取得 | `200` |
| 内容の書き込み | 要求した各対象への `PUT /repos/{owner}/{repo}/contents/{path}` | `403` |
| ref の作成 | 要求した各対象への `POST /repos/{owner}/{repo}/git/refs` | `403` |
| ラベルの作成 | 要求した各対象への `POST /repos/{owner}/{repo}/labels` | `403`。`write` の事例では `201` で、作ったラベルの削除が `204` |
| 別の権限の読み取り | 要求した各対象の `GET /repos/{owner}/{repo}/issues` | `403`。`write` と `multiple-permissions` の事例では `200`。対象が非公開であることを前提とする |
| 要求していない対象 | 対象 1 件の事例では Installation のもう 1 つの対象、どの事例でも試験用のリポジトリ自身の `README.md` の取得 | `404` |
| Installation の対象外の公開リポジトリ | `GATES_PUBLIC_UNINSTALLED` の `README.md` の取得 | `200`。トークンの対象ではないが、公開の内容として読める |
| Output | `repositories` と `permissions` | `repositories` の集合が GitHub 上の表記の要求した対象と一致し、`permissions` が事例の表の値と一致する |

ラベルの作成と削除には、Repository permissions の Issues の書き込みが要ります（[GitHub — Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps#repository-permissions-for-issues)）。
ラベルは、ref やファイルと違い、既定のブランチの内容を変えずに作って消せます。
`write` の事例は、確認の途中でステップが終わってもラベルを残さないよう、後続の `Remove test labels` のステップが成否によらず同じラベルの削除を試します。
削除済みのラベルには GitHub が `404` を返すため、`204` と `404` 以外ならジョブを失敗させて、ラベルを注釈に示します。

`403` の応答の `X-Accepted-GitHub-Permissions` のヘッダーも、ログに出します。
Output の `repositories` は GitHub の応答の並びのため、並びは判定せずに出すだけにしています。

### Revoked Token

`_e2e-success.yml` の `Revoked token` のジョブは、post-entrypoint が失効させた後のトークンが使えないことを確かめます。
ジョブは `contents:read` と `contents:read,issues:write` の 2 つの権限で動き、書き込みを許すトークンも失効の後に使えないことを確かめます。
post-entrypoint はジョブの最後に動くため、後続ステップからは失効の後のトークンを試せません。
そこで、Docker Action のステップより前に、post を持つ試験用の JavaScript の Action（[_e2e-revoked-token](../../.github/actions/_e2e-revoked-token/action.yml)）を置きます。
Runner は post をメインの処理と逆の順で動かすため、この Action の post は Docker Action の post-entrypoint の後に動きます（[GitHub Docker Action Runtime](../research/github/docker-action-runtime.md#runner-source)）。

1. 試験用の Action のメインの処理が、`RUNNER_TEMP` の下に、ほかのユーザーが読めないディレクトリを作る
2. Docker Action がトークンを発行する
3. 後続ステップが、トークンで要求した対象の `README.md` を読めること（`200`）を確かめ、`umask 077` でトークンをそのディレクトリのファイルに書く
4. post-entrypoint がトークンを失効させる
5. 試験用の Action の post が、ファイルのトークンで同じ `README.md` を読み、ディレクトリを成否によらず削除する

試験用の Action は、依存を持たず、Node.js の標準の `https` だけで GitHub API を呼びます。
トークンの値はログに出しません。

`Check revocation order` のジョブは、2 つの `Revoked token` のジョブごとに、ステップとログから次を確かめます。

| 確認 | 期待する結果 |
| --- | --- |
| post の順序 | `Post Issue token` のステップの番号が、`Post Check revoked token` より小さく、どちらも `success` |
| 失効 | `revocation succeeded: HTTP status 204` が 1 行あり、401 の行より前にある |
| 失効の後の利用 | `revoked token read README.md: HTTP status 401` が 1 行ある。`200` なら試験用の Action の post が失敗する。post の順序が想定と違うか、失効が効いていないかを、post の順序の行と失効の行で切り分ける |
| ファイルの削除 | `token file removed` が 1 行ある |

### Failure Cases

`_e2e-failure.yml` の各事例が変える条件と、失敗する段階は次のとおりです。
条件は互いに重ならないように選んでいます。

| 事例 | 変える条件 | 失敗する段階 |
| --- | --- | --- |
| `no-id-token` | ジョブの `permissions` から `id-token: write` を外す | 前提の確認 |
| `empty-input` | `audience` を空にする | 前提の確認 |
| `empty-element` | `repositories` に空の要素を置く | 入力の検証 |
| `duplicate` | `repositories` に同じ対象を大文字に変えて 2 回書く | 入力の検証 |
| `syntax` | `permissions` を `contents` にする | 入力の検証 |
| `assume-role` | `role-arn` の Role 名を存在しない名前にする | AWS STS |
| `audience` | `audience` を、GitHub が発行を拒否する github.com の URL にする（[GitHub OIDC Custom Audience](../research/github/custom-audience.md)） | GATES 用 OIDC JWT の取得 |
| `function` | `function-name` を存在しない名前にする | Invoke の SDK の失敗 |
| `authorization` | `permissions` を Organization permissions の `members:read` にする | GATES の `authorization_denied` |
| `installation` | `repositories` に試験用のリポジトリ自身を含める | GATES の `github_issuance_rejected` |

ほかに、`continue-on-error` を付けない Action のステップを入力の検証で失敗させるジョブ（`no-continue-on-error`）を置き、ジョブが失敗しても post-entrypoint が動くことを確かめます。

KMS Key の無効化による `internal_error`、関数の初期化の失敗とタイムアウトによる `FunctionError`、同時実行数 0 による Invoke API の拒否は、検証環境の設定を手で変えて戻す操作を要するため、繰り返し実行する E2E テストに含めません。
検証環境で一度ずつ起こした結果は、[AWS Fault Injection](../research/aws/fault-injection.md) に記録しています。
次の障害は、検証環境でも起こさず、Lambda のローカルの試験だけで確かめます。
どれも本番のコードに試験のための分岐や設定を加えれば起こせますが、その経路は本番で発行結果の照合や失敗の扱いを迂回する経路になり得るため、加えません。
表の受け入れ基準は [Acceptance Criteria](../spec/acceptance-criteria.md) の AC で、ローカルの試験はそれを `trace:checks` で宣言しています（[Traceability Policy](traceability.md)）。

| 障害 | 検証環境で起こさない理由 | 受け入れ基準 |
| --- | --- | --- |
| 発行結果の照合失敗と、その後の失効 | GitHub に、要求と異なる発行結果を返させる手段がない | AC-ISSUANCE-004 |
| 発行の要求の後の応答の喪失 | Lambda と GitHub の間の通信だけを切る手段がない | AC-ISSUANCE-006 |
| OIDC 公開鍵の取得の障害 | Lambda の外向きの通信を、宛先を選んで止める構成がない | AC-QUALITY-001、AC-AUTHN-005 |
| KMS の一時的な障害（スロットリング、`5xx`） | AWS 側で起きる事象で、意図して起こせない | AC-QUALITY-001 |
| GitHub API の一時的な障害とレート制限 | 通信障害は起こす手段がない。レート制限は超えると、同じ GitHub App を使うほかの試験がしばらく止まる | AC-QUALITY-001、AC-OPS-003 |

照合失敗と応答の喪失の後に、トークンを返さず、取得していないトークンを失効させないことは、[Alloy Models](../../formal/alloy/README.md) の発行の時間モデルでも確かめています。

### Payload Rejection Cases

`_e2e-payload-rejection.yml` は Action を使わず、Runner の AWS CLI、`curl`、`jq` で進めます。
`sts.amazonaws.com` を Audience とする OIDC JWT で GitHub Actions 用 IAM Role を引き受け、GATES 用 Audience の OIDC JWT を取得してから、事例ごとに Payload を組み立てて `aws lambda invoke` します。
JWT、AWS 一時認証情報、Payload、応答は、`umask 077` で `RUNNER_TEMP` の下に作った作業ディレクトリのファイルだけに置き、`if: always()` のステップで削除します。
ログに出すのは、事例ごとの判定と `request_id` だけです。

各事例は、`FunctionError` がなく、応答が `ok`（`false`）、`error.code`、`error.message`、`request_id` だけを持ち、`error.code` が期待と一致し、`error.message` がそのコードの固定の文言（[Request and Response](../design/request-response.md#32-failure)）であるときに期待どおりとします。
応答に `token` があれば、ワークフローがその場で失効させ、期待どおりとしません。
AWS CLI の再試行は止め、1 つの事例で 1 回だけ Invoke します。

| 事例 | 成功する Payload から変える条件 | 期待するエラーコード |
| --- | --- | --- |
| `qualified-arn` | `--qualifier 1` を付けて Invoke する | IAM の `AccessDeniedException` |
| `invalid-json` | JSON として不正な Payload にする | Invoke API の `InvalidRequestContentException` |
| `field-installation-id` | `installation_id` を加える | `invalid_request` |
| `field-caller` | `repository_owner_id` と `caller` を加える | `invalid_request` |
| `field-owner` | `owner` と `owner_id` を加える | `invalid_request` |
| `field-github-app` | `client_id` と `app_id` を加える | `invalid_request` |
| `field-kms-key` | `kms_key_arn` を加える | `invalid_request` |
| `field-api-host` | `api_host` を加える | `invalid_request` |
| `unknown-field` | `unknown` を加える | `invalid_request` |
| `repository-selection` | `repository_selection` を加える | `invalid_request` |
| `duplicate-key` | 先頭に `permissions` の `{"contents":"write"}` を重ねる | `invalid_request` |
| `trailing-data` | オブジェクトの後に `{}` を続ける | `invalid_request` |
| `missing-id-token` | `id_token` を除く | `invalid_request` |
| `repositories-missing` | `repositories` を除く | `invalid_request` |
| `repositories-empty` | `repositories` を `[]` にする | `invalid_request` |
| `repositories-null` | `repositories` を `null` にする | `invalid_request` |
| `permissions-missing` | `permissions` を除く | `invalid_request` |
| `permissions-empty` | `permissions` を `{}` にする | `invalid_request` |
| `permission-unknown-name` | `permissions` を、権限名として存在しない `{"nonexistent_permission":"read"}` にする | `authorization_denied` |
| `permission-unknown-level` | `permissions` を `{"contents":"admin"}` にする | `authorization_denied` |
| `permission-unallowed-level` | `permissions` を、許可権限が `read` だけを許す `{"metadata":"write"}` にする | `authorization_denied` |
| `permission-invalid-charset` | `permissions` を `{"Contents":"read"}` にする | `invalid_request` |
| `version-unknown` | `version` を `2` にする | `invalid_request` |
| `other-owner` | `repositories` を許可オーナー以外のオーナーの公開リポジトリにする | `authorization_denied` |
| `partially-other-owner` | `repositories` に許可オーナー以外のオーナーの公開リポジトリを加える | `authorization_denied` |
| `too-many-repositories` | `repositories` を異なる名前の 501 件にする | `invalid_request` |
| `nested-name` | `repositories` を `<owner>/a/b` にする | `invalid_request` |
| `not-installed` | `repositories` を試験用のリポジトリ自身にする | `github_issuance_rejected` |
| `partially-not-installed` | `repositories` に試験用のリポジトリ自身を加える | `github_issuance_rejected` |
| `permission-organization` | `permissions` を Organization permissions の `{"members":"read"}` にする | `authorization_denied` |
| `permission-account` | `permissions` を Account permissions の `{"emails":"read"}` にする | `authorization_denied` |
| `partially-organization` | `permissions` に `members:read` を加える | `authorization_denied` |
| `not-issuable` | `permissions` を、GitHub App に付与されていて発行上限に含まれない `{"statuses":"read"}` にする | `authorization_denied` |
| `partially-not-issuable` | `permissions` に `statuses:read` を加える | `authorization_denied` |
| `level-not-issuable` | `permissions` を、発行上限が `read` だけを含む `{"actions":"write"}` にする | `authorization_denied` |
| `not-granted` | `permissions` を、発行上限に含まれて GitHub App に付与されていない `{"checks":"read"}` にする | `github_issuance_rejected` |
| `partially-not-granted` | `permissions` に `checks:read` を加える | `github_issuance_rejected` |
| `audience-mismatch` | `id_token` を `sts.amazonaws.com` の OIDC JWT にする | `invalid_id_token` |
| `tampered` | `id_token` の Payload の `jti` を 1 文字変え、署名を元のままにする | `invalid_id_token` |
| `expired` | `id_token` の `exp` から 15 秒過ぎるまで待つ | `invalid_id_token` |

`field-` で始まる事例のフィールドの名前は、Caller、許可オーナー、Installation ID、GitHub App、KMS Key、API Host を利用者が指定しようとする例です。
GATES はどの名前も未知のフィールドとして同じ経路で拒否するため、項目の種類ごとに 1 件ずつとしています。
許可オーナー以外のオーナーのリポジトリは、GATES がオーナー名の照合で GitHub API を呼ぶ前に拒否するため、公開か非公開か、実在するかで結果は変わりません。
許可権限か発行上限から外れた権限を含む要求は、外れた権限を除いて発行せず、要求の全体を `authorization_denied` で拒否します。
GitHub App に付与されていない権限と水準を含む要求は、GitHub の発行 API が `422` で拒否し、GATES は権限を除いて発行し直さずに `github_issuance_rejected` を返します（[GitHub App Constraints](../external/github/app.md) の GH-APP-PERMISSIONS-UNGRANTED-OBSERVED）。
`not-issuable` から `partially-not-granted` までの事例は、発行上限と GitHub App の権限が [Testing Environment Setup](setup-environment.md) のとおりであることを前提とします。
GitHub App に `read` で付与した権限の `write` の要求も GitHub が `422` で拒否しますが、事例にしていません。
試すには、GitHub App に `read` だけを付与した権限を発行上限に `write` で書く必要があり、検証環境の発行上限に、コードやワークフローに作用しやすい書き込みを置くことになるためです。
期限切れの事例は `exp` まで 5 分ほど待つため、最後に置きます。

`qualified-arn` と `invalid-json` は関数に届く前に拒否され、GATES の応答も監査記録も残りません（[AWS Lambda Invoke Rejection](../research/aws/lambda-invoke-rejection.md)）。
この 2 つの事例は、エラーコードの代わりに AWS CLI が示す AWS のエラーコードで判定し、万一関数に届いても資格情報を送らないよう、Payload に `id_token` を含めません。
別の関数の Invoke は `_e2e-failure.yml` の `function` で確かめます。

### Cancellation

`_e2e-cancel.yml` は、2 つの方法でシグナルを届けます。

- **後続ステップの実行中のキャンセル**：GitHub は 1 つのジョブだけをキャンセルする手段を持たないため、ほかの試験のジョブが終わり、後続ステップで待つジョブだけが残った時点で、ワークフロー実行をキャンセルする
- **メインの処理の最中の SIGINT**：ワークフロー実行のキャンセルは、API を呼んでから Runner がステップにシグナルを送るまでに 10 秒以上かかり得て、1〜2 秒で終わるメインの処理に届けられない（[GitHub Docker Action Failure and Cancellation](../research/github/docker-action-cancellation.md)）。そのため、Runner がキャンセルで送るのと同じ SIGINT を、同じ Runner の上で切り離したプロセスから、Action のステップの `docker run` のプロセスへ送る。送るまでの待ちをジョブごとに変え、Invoke の前と Invoke の開始の後の両方に届ける

`if: always()` のジョブはキャンセルされないため（[GitHub — Workflow cancellation reference](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-cancellation)）、ログの確認と資格情報の検索はキャンセルの後に動きます。
ワークフロー実行の結果は常に `cancelled` になり、試験の合否は `Check job logs` と `Credential leak` のジョブの結果で読みます。

SIGINT が Invoke の前と後のどちらで届いたかは、`Check job logs` がログに Invoke の行があるかから判定して出します。
Invoke の前に届いたジョブと、Invoke の開始の後に届いたジョブのどちらかが 1 つもなければ、`Check job logs` が失敗し、待ちの値の見直しを促します。
Lambda の実行環境が温まっているかで Invoke の時間が変わるため、待ちに合う値は実行ごとに少しずつずれます。
待ちが 0 ms のジョブは、Action が `the job was canceled` の注釈を書かずに終わることがあります。
SIGINT が、Action がシグナルを扱い始める前に届いた可能性がありますが、原因は確かめていません。
このとき `Check job logs` は、Invoke の行も失効の試行もないことだけを確かめ、Invoke の前に届いたジョブとして数えます。

### Protected Repositories Cases

`_e2e-protected.yml` は、[Testing Environment Setup](setup-environment.md) の固定の保護対象の一覧で、保護対象の条件を満たさない要求を確かめます。
一覧は、1 つ目の対象と、一覧にだけある実在しないリポジトリの名前（`gates-e2e-` で始まる）を保護対象にします。
実在しない名前の保護対象への要求は、発行の前の認可で拒否され、KMS と GitHub API に進まないため、GitHub 側にリポジトリが要りません。
許可 Caller の発行は E2E Success が確かめます（[Success Cases](#success-cases)）。

| 事例 | 対象 | `permissions` の入力 | 拒否する条件 |
| --- | --- | --- | --- |
| `no-allowed-callers` | `gates-e2e-no-callers` | `contents:read` | 許可 Caller のない保護対象 |
| `other-caller` | `gates-e2e-other-caller` | `contents:read` | 許可 Caller に当たらない Caller |
| `caller-name-mismatch` | `gates-e2e-caller-name-mismatch` | `contents:read` | `repository_id` の条件が一致し、`repository` の条件が一致しない Caller |
| `caller-id-mismatch` | `gates-e2e-caller-id-mismatch` | `contents:read` | `repository` の条件が一致し、`repository_id` の条件が一致しない Caller |
| `caller-case-mismatch` | `gates-e2e-caller-case-mismatch` | `contents:read` | `repository` の条件が、Caller の完全名と大文字小文字だけ異なる Caller |
| `above-caller-limit` | `gates-e2e-read-only` | `issues:write` | 許可 Caller の上限より高い水準 |
| `unlisted-permission` | `gates-e2e-read-only` | `checks:read` | 許可 Caller の上限にない権限名 |
| `mixed-other-caller` | 1 つ目の対象と `gates-e2e-other-caller` | `contents:read` | 許可される保護対象と、許可 Caller に当たらない Caller の保護対象を混ぜた要求の全体 |
| `mixed-above-caller-limit` | 2 つ目の対象と `gates-e2e-read-only` | `issues:write` | 保護対象でない対象と、上限より高い水準の保護対象を混ぜた要求の全体 |

どの事例も、Action が `authorization_denied` の注釈を書いて失敗し、Output が空で、Invoke が 1 回で、post-entrypoint が失効を試みないことを確かめます。
`unlisted-permission` の `checks:read` は発行上限に含まれ、GitHub App に付与されていないため、保護対象の条件で止まらなければ GitHub の `422` になり、結果のエラーコードで区別できます。
どの条件で拒否したかは、監査記録の `reason` で確かめます（[Checks](#checks)）。

次の事例は、検証環境では起こしません。
どれも、Lambda のローカルの試験と [Alloy Models](../../formal/alloy/README.md) で確かめています。

- **保護対象の名前と Repository ID の食い違い**：発行結果の照合で失敗させるには、インストール先のリポジトリを 1 つ、どの発行にも使えない状態で一覧に置く必要がある
- **保護対象を削除して同じ名前で作り直した後の要求**：Installation の対象を削除する必要がある
- **不正な一覧のデプロイ**（[Acceptance Criteria](../spec/acceptance-criteria.md) の AC-AUTHZ-013）：検証環境の発行がすべて止まる

### Repository Policy Cases

`_e2e-repository-policy.yml` は、[Testing Environment Setup](setup-environment.md) のリポジトリポリシーを適用する設定と、対象ごとに置いたリポジトリポリシーで、許可と拒否を確かめます。
事例は設定を切り替えずに、対象ごとのリポジトリポリシーの内容の違いで作ります。

| 対象 | 保護対象 | リポジトリポリシーの権限の上限 |
| --- | --- | --- |
| 1 つ目の対象 | 保護対象（必須の Claim だけの許可 Caller の上限は `contents:read`、`metadata:read`、`issues:write`、`checks:read`、`single_file:read`。`e2e/claim-conditions` のブランチの `ref` を条件にした許可 Caller の上限は `actions:read`） | `contents:read`、`metadata:read`、`issues:write`、`checks:read`、`actions:read` |
| 2 つ目の対象 | 保護対象でない | 必須の Claim だけの許可 Caller は `contents:read`、`metadata:read`、`issues:read`。ほかに Claim の条件を持つ許可 Caller（[Claim Conditions Cases](#claim-conditions-cases)） |
| 3 つ目の対象 | 保護対象でない | リポジトリポリシーを置かない |

どのリポジトリポリシーも、許可 Caller の `repository_id` と `repository` の条件を試験用のリポジトリにします。
このワークフローの要求には、必須の Claim のほかに Claim の条件を持つ許可 Caller はどれも当たりません。`ref` を条件にした許可 Caller に当たらないのは、このワークフローが `e2e/claim-conditions` 以外のブランチで動くためです。

| 事例 | 対象 | `permissions` の入力 | 期待する結果 |
| --- | --- | --- | --- |
| `same-level` | 2 つ目の対象 | `contents:read` | 発行。権限の上限と同じ水準 |
| `lower-level` | 1 つ目の対象 | `issues:read` | 発行。権限の上限（`issues:write`）より低い水準 |
| `multiple` | 1 つ目と 2 つ目の対象 | `contents:read` | 発行。保護対象と保護対象でない対象の両方のリポジトリポリシーが許す |
| `above-policy-limit` | 2 つ目の対象 | `issues:write` | 認可拒否。発行上限は許し、リポジトリポリシーの権限の上限が許さない |
| `mixed-above-policy-limit` | 1 つ目と 2 つ目の対象 | `issues:write` | 認可拒否。2 つ目の対象だけが許さず、要求の全体を拒否する |
| `ref-mismatch` | 2 つ目の対象 | `pull_requests:read` | 認可拒否。リポジトリポリシーで `pull_requests:read` を許すのは `ref` を条件にした許可 Caller だけで、その条件を満たさない |
| `policy-only` | 1 つ目の対象 | `single_file:read` | 認可拒否。発行上限と保護対象の一覧は許し、リポジトリポリシーだけが許さない |
| `protected-only` | 1 つ目の対象 | `actions:read` | 認可拒否。発行上限とリポジトリポリシーは許し、保護対象の一覧だけが許さない。保護対象の一覧で `actions:read` を許すのは `ref` を条件にした許可 Caller だけで、その条件を満たさない |
| `no-policy` | 3 つ目の対象 | `contents:read` | 認可拒否。リポジトリポリシーがない |
| `mixed-no-policy` | 1 つ目と 3 つ目の対象 | `contents:read` | 認可拒否。リポジトリポリシーのない対象を含む要求の全体を拒否する |
| `too-many-repositories` | 実在しない 11 件の名前 | `contents:read` | 認可拒否。適用するデプロイの対象の件数の上限（10 件）を超え、KMS と GitHub API に進まない |

許可の事例は、トークンから見える対象と Output が要求と一致し、post-entrypoint が失効させたことを確かめます。
拒否の事例は、Action が `authorization_denied` の注釈を書いて失敗し、Output が空で、Invoke が 1 回で、post-entrypoint が失効を試みないことを確かめます。
`protected-only` の `actions:read` は、GitHub App に付与していないため、保護対象の一覧で止まらなければ GitHub の `422` になり、結果のエラーコードで区別できます。
`policy-only` の `single_file:read` は、リポジトリポリシーで止まらなければ発行され、同じく区別できます。
どの条件で拒否したかは、監査記録の `reason` で確かめます（[Checks](#checks)）。

次の事例は、検証環境では起こさず、Lambda のローカルの試験と [Alloy Models](../../formal/alloy/README.md) で確かめています。

- **Caller が許可 Caller に当たらないリポジトリポリシー**：試験用のリポジトリとは別の Caller が要る。許可 Caller の判定は保護対象の一覧と同じで、保護対象の一覧の側は Protected Repositories Cases が確かめている
- **不正なリポジトリポリシー、ファイルでない、大きすぎるリポジトリポリシー**：対象のファイルを E2E のたびに書き換える必要がある
- **リポジトリポリシーの取得の一時的な障害、レート制限、ポリシー読み取りトークンの失効の失敗と照合失敗**：起こす手段がない
- **リポジトリポリシーを読んだ後の対象の作り直し**：Installation の対象を削除する必要がある
- **リポジトリポリシーを適用しない設定のデプロイ**：検証環境の固定の設定を切り替える必要がある

### Claim Conditions Cases

`_e2e-claim-conditions.yml` は、[Testing Environment Setup](setup-environment.md) の保護対象の一覧とリポジトリポリシーの Claim の条件で、許可と拒否を確かめます。
条件の `ref` は、このワークフローを動かす `e2e/claim-conditions` のブランチです。
事例は設定を切り替えずに、許可 Caller の条件と権限の違いで作ります。
必須の Claim のほかに Claim の条件を持つ許可 Caller の上限には、必須の Claim だけの許可 Caller が許さない権限を書き、当たったかを発行の結果で区別します。

| 置き場所 | 許可 Caller の、必須の Claim のほかの条件 | 権限の上限 |
| --- | --- | --- |
| 1 つ目の対象の保護対象の一覧 | `ref: refs/heads/e2e/claim-conditions` | `actions:read` |
| 2 つ目の対象のリポジトリポリシー | `ref: refs/heads/e2e/claim-conditions` | `pull_requests:read` |
| 2 つ目の対象のリポジトリポリシー | `job_workflow_ref` が 2 つ目の対象の `_e2e-reusable-issue-token.yml@refs/heads/main` | `pull_requests:write` |
| 2 つ目の対象のリポジトリポリシー | OIDC JWT にない Claim | `checks:read` |
| `gates-e2e-claim-mismatch` の保護対象の一覧 | 存在しないブランチの `ref` | `contents:read` |
| `gates-e2e-claim-missing` の保護対象の一覧 | OIDC JWT にない Claim | `contents:read` |

`pull_requests` は、発行上限と GitHub App の権限にある権限です。
`actions:read` と `checks:read` は、発行上限にあり GitHub App に付与していない権限で、GATES の認可を通れば GitHub の `422` になります。

次の表では、`ref` を条件にした許可 Caller を「`ref` の許可 Caller」と書きます。

| 事例 | Action を呼ぶ場所 | 対象 | `permissions` の入力 | 期待する結果 |
| --- | --- | --- | --- | --- |
| `ref-match` | 試験用のリポジトリのジョブ | 2 つ目の対象 | `pull_requests:read` | 発行。`ref` の許可 Caller が許す |
| `union` | 試験用のリポジトリのジョブ | 2 つ目の対象 | `contents:read,pull_requests:read` | 発行。どの許可 Caller も単独では許さず、必須の Claim だけの許可 Caller と `ref` の許可 Caller の和が許す |
| `protected-ref-match` | 試験用のリポジトリのジョブ | 1 つ目の対象 | `actions:read` | `github_issuance_rejected`。保護対象の一覧の `ref` の許可 Caller が許し、`actions:read` を GitHub App に付与していないため `422` になる |
| `protected-union` | 試験用のリポジトリのジョブ | 1 つ目の対象 | `contents:read,actions:read` | `github_issuance_rejected`。保護対象の一覧の 2 つの許可 Caller の和が許す |
| `ref-match-above-limit` | 試験用のリポジトリのジョブ | 2 つ目の対象 | `pull_requests:write` | 認可拒否。Reusable Workflow を通さないジョブで、`ref` の許可 Caller には当たるが、当たった許可 Caller の上限の和に含まれない |
| `policy-claim-missing` | 試験用のリポジトリのジョブ | 2 つ目の対象 | `checks:read` | 認可拒否。OIDC JWT にない Claim を条件にした許可 Caller には当たらない |
| `claim-mismatch` | 試験用のリポジトリのジョブ | `gates-e2e-claim-mismatch` | `contents:read` | 認可拒否。必須の Claim は一致し、ほかの条件を満たす許可 Caller がない |
| `claim-missing` | 試験用のリポジトリのジョブ | `gates-e2e-claim-missing` | `contents:read` | 認可拒否。必須の Claim は一致し、OIDC JWT にない Claim の条件を満たさない |
| `Reusable workflow` | 2 つ目の対象の Reusable Workflow（`@main` で呼ぶ） | 2 つ目の対象 | `pull_requests:write` | 発行。`job_workflow_ref` を条件にした許可 Caller が許す |

`ref` の条件を満たさない要求の拒否は、別のブランチで動く Repository Policy の `ref-mismatch` と `protected-only` が確かめます。
試験用のリポジトリのジョブで動く事例のうち、発行と認可拒否の事例は、Repository Policy Cases と同じ方法で確かめます。
`github_issuance_rejected` の事例は、Action が `github_issuance_rejected` の注釈を書いて失敗し、Output が空で、post-entrypoint が失効を試みないことを確かめます。
Reusable Workflow の事例の結果は、呼び出し側の `Check reusable workflow result` のジョブが、Reusable Workflow の出力（Action の `outcome`、`repositories`、`permissions`）で確かめます。

次の事例は、検証環境では起こさず、Lambda のローカルの試験と [Alloy Models](../../formal/alloy/README.md) で確かめています。

- **値が文字列でない Claim（`exp` など）を条件にした許可 Caller**：数値の Claim の値は要求のたびに変わり、条件に書いた値が一致しないことと、文字列でないために一致しないことを、結果で区別できない
- **`environment` を条件にした許可 Caller**：Environment の保護ルールの設定が要る。照合の規則はほかの Claim と同じである
- **Reusable Workflow を commit SHA かタグで呼んだ要求**：`job_workflow_ref` の `@` の後ろが呼び出し側の書いた ref で決まること（ブランチは `refs/heads/…`、タグは `refs/tags/…`、commit SHA はそのまま）は、[GitHub OIDC JWT](../research/github/oidc-jwt.md) に記録している。`@refs/heads/main` の条件に当たらないことは、ほかの条件を満たさない事例と同じ照合で決まる

ほかのリポジトリからの要求（`repository_id` も `repository` も一致しない Caller）は、試験用のリポジトリが 1 つのため起こさず、試験用のリポジトリと ID も名前も違う許可 Caller を置いた Protected Repositories Cases の `other-caller` で、許可 Caller に当たらない場合の照合を確かめています。

## Setup

試験用のリポジトリは、許可オーナーの非公開のリポジトリで、GitHub App のインストール先に含めません。
試験用のリポジトリを非公開にするのは、2 つ目の対象の非公開の Reusable Workflow を、同じユーザーの非公開のリポジトリから呼ぶためです（[Testing Environment Setup](setup-environment.md)）。
GitHub Actions 用 IAM Role の信頼ポリシーは、不変 ID 入りの形式の `sub` だけを受け付けるため、試験用のリポジトリの OIDC の `sub` をその形式にしておきます（[AWS Infrastructure Design](../design/aws-infrastructure.md)）。
ワークフローは試験用のリポジトリ自身を、要求していない対象として読めないことと、Installation の対象外として拒否されることを確かめるため、インストール先に含めると試験が失敗します。
GitHub App のインストール先は、対象として使う 3 つのリポジトリだけにします。

ワークフローを試験用のリポジトリの `.github/workflows/` に、試験用の Action を `.github/actions/` に写します。
`_e2e-success.yml` は試験用の Action を相対パスで参照するためです。

```bash
cp .github/workflows/_e2e-*.yml <試験用のリポジトリ>/.github/workflows/
mkdir -p <試験用のリポジトリ>/.github/actions
cp -R .github/actions/_e2e-revoked-token <試験用のリポジトリ>/.github/actions/
```

`_e2e-claim-conditions.yml` の `reusable-workflow` のジョブの `uses` は、式を使えないため、`OWNER/TARGET_SECONDARY` と書いています（[GitHub — Workflow syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#jobsjob_iduses)）。
写した後に、`GATES_TARGET_SECONDARY` の値（2 つ目の対象の完全名）に置き換えます。

```bash
sed -i.bak 's|OWNER/TARGET_SECONDARY/|<2 つ目の対象の完全名>/|' <試験用のリポジトリ>/.github/workflows/_e2e-claim-conditions.yml
```

`_e2e-reusable-issue-token.yml` は、2 つ目の対象の既定ブランチの `.github/workflows/` にも置きます。
置き方と、2 つ目の対象の Actions の設定は [Testing Environment Setup](setup-environment.md) にあります。

`workflow_dispatch` は、試験用のリポジトリの既定のブランチにあるワークフローにしか使えません。
既定のブランチに取り込む前に動かすときは、写したワークフローの `on:` に、決まった名前のブランチへの `push` を加えます。
`_e2e-reusable-credential-leak.yml` と `_e2e-reusable-issue-token.yml` はほかのワークフローから呼ばれるだけのため、加えません。
E2E Claim Conditions は、[Claim Conditions Cases](#claim-conditions-cases) の `ref` の条件に合わせて、表のブランチで動かします。
`workflow_dispatch` で既定のブランチから動かすと、`ref` の条件を満たさず、許可の事例が失敗します。

```yaml
on:
  push:
    branches:
      - e2e/failure
  workflow_dispatch:
```

| ワークフロー | ブランチ |
| --- | --- |
| E2E Success | `e2e/success` |
| E2E Interval | `e2e/interval` |
| E2E Failure | `e2e/failure` |
| E2E Payload Rejection | `e2e/payload-rejection` |
| E2E Cancel | `e2e/cancel` |
| E2E Protected Repositories | `e2e/protected-repositories` |
| E2E Repository Policy | `e2e/repository-policy` |
| E2E Claim Conditions | `e2e/claim-conditions` |


試験用のリポジトリに、次の Secrets と Variables を登録します。
接続情報の値と登録のコマンドは [Deployment](../user-guide/deployment.md) の §7 にあります。

| 名前 | 種類 | 値 |
| --- | --- | --- |
| `GATES_AWS_ACCOUNT_ID` | Secrets | AWS アカウント ID |
| `GATES_ROLE_NAME` | Variables | Terraform の Output の `github_actions_role_name` |
| `GATES_FUNCTION_NAME` | Variables | Terraform の Output の `lambda_function_name` |
| `GATES_AWS_REGION` | Variables | `terraform.tfvars` の `region` |
| `GATES_AUDIENCE` | Variables | `terraform.tfvars` の `gates_audience` |
| `GATES_TARGET_PRIMARY` | Variables | GitHub App のインストール先の 1 つ目のリポジトリの完全名 |
| `GATES_TARGET_SECONDARY` | Variables | GitHub App のインストール先の 2 つ目のリポジトリの完全名 |
| `GATES_TARGET_NO_POLICY` | Variables | GitHub App のインストール先の 3 つ目のリポジトリの完全名。リポジトリポリシーを置かない |
| `GATES_PUBLIC_UNINSTALLED` | Variables | 許可オーナーの公開リポジトリのうち、GitHub App のインストール先に含めないものの完全名 |

対象のリポジトリと `GATES_PUBLIC_UNINSTALLED` のリポジトリには、それぞれ `README.md` を置きます。
1 つ目と 2 つ目の対象には、[Testing Environment Setup](setup-environment.md) のリポジトリポリシーを置き、3 つ目の対象には置きません。
トークンで読めるかを、`README.md` の取得のステータスで確かめるためです。
対象のリポジトリは非公開にします。
公開のリポジトリでは、権限のないトークンでも読める API があり、別の権限の読み取りの確認が意味を持たないためです。
1 つ目の対象では、設定の Features の Issues を有効にします。
無効にしたリポジトリでは、`issues:read` を持つトークンでも Issue の一覧を読めず、`write` と `multiple-permissions` の事例が失敗するためです。
`issues:write` のトークンで Issue を作ったときに動くワークフローを、対象のリポジトリに置きません。

試験の前に、IAM OIDC Provider がアカウントにあることを確かめます。
ない間は、Action が IAM Role を引き受けられません。

## Running

変更した範囲に応じて、次の E2E を動かします。
どの E2E も検証環境の設定を変えずに動かせます。

| 変更した範囲 | 動かす E2E |
| --- | --- |
| Lambda のコード、`go.mod`、Terraform | Success、Failure、Payload Rejection、Protected Repositories、Repository Policy、Claim Conditions |
| Docker Action | Success、Failure、Cancel、Interval |
| E2E のワークフロー | 変えたワークフロー |

Interval は、Lambda の外部への接続の扱いを変えたときも動かします。

`push` のトリガーを加えたワークフローは、表のブランチへの push で動きます。
同じ内容でもう一度動かすときは、空のコミットを push します。

```bash
git commit --allow-empty -m "chore: run the GATES E2E test"
git push origin HEAD:e2e/failure
```

ワークフローを動かさずに文書だけを push するときは、コミットのメッセージに `[skip ci]` を付けます。
前の試験の履歴が残っていて push が fast-forward にならないブランチは、`git merge -s ours origin/<ブランチ>` でその履歴を内容を変えずに取り込んでから push します。

複数のワークフローを動かすときは、1 つが終わってから次を push します。
同じ `concurrency` のグループで待てる実行は 1 つだけで、新しい実行が待っている実行を取り消すためです（[GitHub — Control the concurrency of workflows and jobs](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-workflow-concurrency)）。

## Checks

ワークフローの成否のほかに、次を確かめます。

| 確認 | 方法 | 期待する結果 |
| --- | --- | --- |
| 失効 | 発行のワークフローの各 `Post Issue token` のステップと、キャンセルのワークフローの `Check job logs` | 発行したトークンの数だけ `revocation succeeded: HTTP status 204` がある |
| 監査記録 | CloudWatch Logs | Action が出した `request_id` ごとに `audit record` の行がちょうど 1 行あり、`caller.run_id` がワークフロー実行の ID と一致する。発行のワークフローでは `result` が `success` で、`request.repositories` が空白を除いた入力の表記と並びのまま、`request.permissions` が要求した権限名と水準の組。`claims_set` があり、その `run_id` が `caller.run_id` と同じ値の文字列で、`head_ref` と `base_ref` の Claim も含む。失敗のワークフローの `authorization` と `installation` では、`result` がエラーコードと一致し、`installation` は `installation` の事例にだけある |
| トークンの不発行 | CloudWatch Logs | 失敗のワークフローの時間帯に、`result` が `success` の監査記録がない |
| 引き受けと Invoke の数 | CloudTrail と CloudWatch Logs | 失敗のワークフローで、成功した `AssumeRoleWithWebIdentity` の記録は `audience`、`function`、`authorization`、`installation` の 4 つの事例の数だけ増え、Lambda の `START` の行は `authorization` と `installation` の 2 つの事例の数だけ増える。`function` の Invoke は IAM が拒否するため、関数に届かない |
| Invoke の間隔と実行時間 | CloudWatch Logs の `REPORT` 行 | 間隔の試験で、2 回目以降の Invoke に `Init Duration` がなく、直前の Invoke からの間隔が 1 分前後である |
| Payload の拒否の監査記録 | CloudWatch Logs | Payload の拒否のワークフローの `request_id` ごとに `audit record` の行がちょうど 1 行あり、`result` が期待したエラーコードと一致する。`invalid_request` は `claims_set`、`caller`、`request`、`installation` がなく、`reason` に未知のフィールドの名前や Payload の断片がない。`invalid_id_token` は `caller` と `installation` がない。`authorization_denied` は `caller` と `request` があり `installation` がない。`github_issuance_rejected` だけに `installation` がある |
| KMS の署名の数 | CloudTrail と CloudWatch Logs | Payload の拒否のワークフローの時間帯の KMS の `Sign` の記録が、`github_issuance_rejected` の事例の数（4）と一致する。ほかの事例は KMS と GitHub API に進まない |
| 保護対象の事例の監査記録 | CloudWatch Logs | 保護対象の事例のワークフローの `request_id` ごとに `audit record` の行がちょうど 1 行あり、`result` が `authorization_denied` で、`installation` がなく、`request.permissions` が要求した水準のまま。`reason` は `matches protected repositories[` を含み、`caller-name-mismatch` と `caller-case-mismatch` は `policy[0] matches the repository id but not the repository full name`、`caller-id-mismatch` は `policy[0] matches the repository full name but not the repository id`、`no-allowed-callers` は `no allowed callers are listed`、`other-caller` と `mixed-other-caller` は `no allowed caller matches the repository id or the repository full name`、上限を超えた 3 つの事例は `allowed callers match all claim conditions, but permissions are not within the union of their permission limits` を含む。どの `reason` にも、保護対象と許可 Caller の ID と名前、Claim の条件の名前と値がない |
| 保護対象の事例の KMS の署名の数 | CloudTrail と CloudWatch Logs | 保護対象の事例のワークフローの時間帯に、KMS の `Sign` の記録がない |
| リポジトリポリシーの事例の監査記録 | CloudWatch Logs | リポジトリポリシーの事例のワークフローの `request_id` ごとに `audit record` の行がちょうど 1 行ある。許可の事例は `result` が `success`、拒否の事例は `authorization_denied`。`protected-only` と `too-many-repositories` を除くどの事例にも `installation` があり、`policy_read_revocation` が `succeeded`。`protected-only` と `too-many-repositories` には `installation` も `policy_read_revocation` もない。`reason` は、`above-policy-limit`、`ref-mismatch`、`policy-only` が `repositories[0]: repository policy has allowed callers matching all claim conditions, but permissions are not within the union of their permission limits`、`mixed-above-policy-limit` が `repositories[1]: ` で始まる同じ文言、`no-policy` が `repositories[0]: repository policy is not found`、`mixed-no-policy` が `repositories[1]: repository policy is not found`、`protected-only` が `matches protected repositories[0]: allowed callers match all claim conditions, but permissions are not within the union of their permission limits`、`too-many-repositories` が `repositories count exceeds the limit under repository policy enforcement` を含む。どの `reason` にも、リポジトリポリシーの許可 Caller の ID と名前、Claim の条件の名前と値、許可 Caller の位置がない |
| Claim の条件の事例の監査記録 | CloudWatch Logs | Claim の条件の事例のワークフローの `request_id` ごとに `audit record` の行がちょうど 1 行あり、`claims_set` がある。許可の事例は `result` が `success`、`protected-ref-match` と `protected-union` は `github_issuance_rejected`、拒否の事例は `authorization_denied`。`claim-mismatch` と `claim-missing` は `installation` がなく、`reason` が `matches protected repositories[<J>]: an allowed caller matches the repository id and full name, but none matches all claim conditions` を含む（`<J>` は一覧の中のその保護対象の位置）。`ref-match-above-limit` と `policy-claim-missing` は `repositories[0]: repository policy has allowed callers matching all claim conditions, but permissions are not within the union of their permission limits` を含む。許可の事例の `claims_set.ref` は `refs/heads/e2e/claim-conditions`、`Reusable workflow` の `claims_set.job_workflow_ref` は 2 つ目の対象の `.github/workflows/_e2e-reusable-issue-token.yml@refs/heads/main` である。どの `reason` にも、Claim の条件の名前と値、許可 Caller の位置がない |
| 適用する設定の監査記録 | CloudWatch Logs | Success、Failure、Payload Rejection の監査記録のうち、`installation` のある記録には `policy_read_revocation` がある。`success` と、GitHub App に付与していない権限の `github_issuance_rejected`（`not-granted`、`partially-not-granted`）では `succeeded`、Installation の対象外の `github_issuance_rejected`（`installation`、`not-installed`、`partially-not-installed`）では、リポジトリポリシーを読むトークンの発行が拒否されるため `not_attempted` |
| 資格情報の非記録 | CloudWatch Logs | 同じ時間帯のロググループに `ghs_`、`eyJ`、`ASIA`、`FwoG`、`IQoJ` の文字列がない |

監査記録は、関数のロググループを `request_id` で検索して引きます。
失敗のワークフローの `request_id` は、`Check job logs` のジョブのログに出ます。
Payload の拒否のワークフローの `request_id` と、試験の時間帯（開始と終了の時刻）は、`Reject` のジョブのログに出ます。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/<GATES_FUNCTION_NAME> \
  --filter-pattern '"<request_id>"'
```

`REPORT` 行と `START` 行は、試験の時間帯をミリ秒の UNIX 時刻で指定して引きます。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/<GATES_FUNCTION_NAME> \
  --start-time <開始> --end-time <終了> --filter-pattern REPORT \
  --query 'events[].[timestamp,message]' --output text
```

`AssumeRoleWithWebIdentity` の記録は、CloudTrail の Event history を試験の時間帯で引きます。

```bash
aws cloudtrail lookup-events --region <GATES_AWS_REGION> \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AssumeRoleWithWebIdentity \
  --start-time <開始> --end-time <終了> \
  --query 'Events[].[EventTime,Username]' --output text
```

KMS の `Sign` は管理イベントのため、同じ Event history から引けます。
時刻を Payload の拒否のワークフローの事例の時刻と並べると、どの事例が KMS に進んだかが分かります。

```bash
aws cloudtrail lookup-events --region <GATES_AWS_REGION> \
  --lookup-attributes AttributeKey=EventName,AttributeValue=Sign \
  --start-time <開始> --end-time <終了> \
  --query 'Events[].EventTime' --output text
```

Payload の拒否のワークフローの監査記録は、試験の時間帯の監査記録をまとめて引き、`Reject` のジョブのログの `request_id` と突き合わせます。
次のコマンドは、監査記録ごとに `request_id`、`result`、記録にある項目、`reason` を 1 行で出します。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/<GATES_FUNCTION_NAME> \
  --start-time <開始> --end-time <終了> --filter-pattern '"audit record"' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson | [.request_id, .result, ([("claims_set", "caller", "request", "installation", "revocation", "policy_read_revocation") as $k | select(has($k)) | $k] | join(",")), .reason] | @tsv'
```

## Troubleshooting

Action が失敗すると、ステップの `::error::` の注釈に、失敗した段階と原因が出ます。
GATES の失敗応答の注釈には `error.code` と `request_id` が入るため、`request_id` で監査記録の `reason` を引いて切り分けます。

`_e2e-success.yml` の `Revoked token` が `the token is still usable` で失敗し、同じジョブの `Post Issue token` に `revocation succeeded: HTTP status 204` があるときは、GitHub 側で失効が効く前に post がトークンを使えた可能性があります（[GitHub Docker Action Failure and Cancellation](../research/github/docker-action-cancellation.md#revocation-not-yet-in-effect)）。
ワークフローを動かし直して、`401` になることを確かめます。
`204` の行がないときは、post-entrypoint の失効そのものが失敗しています。

`Check job logs` が失敗したら、ジョブごとの件数の行で、どの確認が期待と違ったかを確かめます。
`_e2e-reusable-credential-leak.yml` が失敗したら、ジョブごとの件数の行で、どのジョブのログに一致する行があったかを確かめます。
どちらも一致した行そのものはログに出さないため、そのジョブのログを手元に取得して確かめます。

```bash
gh run view <run_id> -R <試験用のリポジトリ> --log > run.log
grep -n -E 'ghs_|eyJ|ASIA|FwoG|IQoJ' run.log
```
