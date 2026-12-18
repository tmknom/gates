# Troubleshooting

ワークフロー利用者に向けて、Action が失敗したときに、注釈から原因と直し方を引くためのリファレンスです。
自分で直せない失敗は、運用者に伝えます。

Action が失敗すると、ジョブのログとワークフロー実行のページに `::error::` の注釈が出ます。
注釈の先頭の文言が、失敗した段階を示します。

## 1. Failures the Workflow User Can Fix

| 注釈 | 原因 | 直し方 |
|---|---|---|
| `ACTIONS_ID_TOKEN_REQUEST_TOKEN is not set` で始まる | ジョブに `id-token: write` がない。ジョブに `permissions` を書くと、ワークフローの `permissions` は使われない | Action を置いたジョブの `permissions` に `id-token: write` を書く |
| `input <入力名> is empty` で始まる | 入力が空。参照した Secret か Variable がないか、参照できない | 入力名と、Secret と Variable の名前の綴りを見直す。正しければ、運用者に登録を確かめてもらう |
| `invalid inputs` で始まる | `repositories` か `permissions` の書式の誤り | 注釈の次の行に出る要素と理由に従って直す |
| `could not get the OIDC JWT for GATES` で始まり、`HTTP status 400` を含む | `audience` が、GitHub が受け付けない値 | `audience` に、運用者が登録した Variable を渡す |
| `could not get the OIDC JWT for` で始まり、`HTTP status 400` を含まない | GitHub の一時的な障害か、Runner から OIDC JWT の取得先に届かない | 再実行する。セルフホストの Runner なら、通信の許可を確かめる |
| `AssumeRoleWithWebIdentity failed` で始まる | `role-arn` の誤り、ワークフローを置くリポジトリが許可オーナーのものでない、またはリポジトリの OIDC JWT が不変の ID を含む形式でない | `role-arn` が `arn:aws:iam::${{ secrets.GATES_AWS_ACCOUNT_ID }}:role/${{ vars.GATES_ROLE_NAME }}` の形かを見直す。正しければ §2 に進む |
| `AssumeRoleWithWebIdentity failed` で始まり、Dependabot のワークフローでだけ起きる | Dependabot のワークフローは GitHub Actions の Secrets を参照できない | 運用者に、Dependabot の Secrets への登録を頼む |
| `the Lambda Invoke failed` で始まり、`AccessDeniedException` を含む | `function-name` か `aws-region` の誤り | 運用者が登録した Variables を渡す |
| `error code "invalid_request"` を含む | 要求の形が正しくない（名前に使えない文字、500 を超える `repositories`、大文字の権限名など） | `repositories` は `owner/repo` の形で書く。`permissions` は `contents:read` のように小文字の `権限名:水準` で書く |
| `error code "invalid_id_token"` を含む | `audience` が GATES の設定と一致しない | 運用者が登録した Variable を渡す。渡しているなら §2 に進む |
| `error code "authorization_denied"` を含む | 要求したリポジトリか権限のうち、一つ以上が許可されていない。一つでも許可されないと、要求全体が失敗する | 「When the Request Is Denied」の順に確かめる |
| `error code "github_issuance_rejected"` を含む | インストール対象にないか、存在しないリポジトリを要求した。または、GitHub App に付与されていない権限か、付与された水準より高い水準を要求した | リポジトリの綴りを確かめる。正しければ、インストール対象に加えるよう頼むか、要求から外す。権限は、運用者から受け取った使える権限と水準に直す。どちらも正しいなら §2 に進む |
| ジョブの `outputs` に置いたトークンが空になる | GitHub はマスクされた値をジョブの外に渡さない | トークンが要るジョブごとに Action のステップを置く |
| トークンで呼んだ API が `403` を返す | トークンに、その操作に要る権限がない（要求しなかった権限か、`read` で要求した権限の書き込み）。または、インストール対象外の公開リポジトリへの書き込み | 権限の不足なら、応答の `X-Accepted-GitHub-Permissions` ヘッダーが要る権限を `権限名=水準` の形で示す（`;` で区切った候補はどれか一つを満たせばよく、候補の中で `,` でつないだ権限はすべて要る）。`権限名:水準` に直して `permissions` に加える。運用者から受け取った使える権限になければ、運用者に相談する。インストール対象外のリポジトリなら、インストール対象に加えるよう頼む |
| `git push` が `refusing to allow a GitHub App to create or update workflow` で拒否される | `.github/workflows/` のファイルを変える push に、`workflows:write` がない | 使える権限に `workflows:write` があれば加える。なければ、ワークフローのファイルを変えない |
| トークンで呼んだ API が `404` を返す | 要求に含めなかったプライベートリポジトリ（インストール対象外のものを含む）。または、リポジトリの設定でその機能が無効（Pull requests の機能が無効なら、`pull_requests` の権限があっても Pull Request の API は `404`） | インストール対象のリポジトリなら `repositories` に加える。対象外なら、インストール対象に加えるよう頼み、加わったら `repositories` に加える。機能が無効なら、リポジトリの管理者に有効にしてもらう |

### 1.1 When the Request Is Denied

`error code "authorization_denied"` の注釈からは、どのリポジトリの何が許可されなかったかを見分けられません。
次の順に確かめます。

1. `repositories` が 11 件以上なら、10 件以下に分ける
2. 複数のリポジトリを要求しているなら、1 件ずつ要求して、拒否されるリポジトリを見つける
3. 拒否されるリポジトリの管理者に、リポジトリポリシーに次の許可 Caller があるかを確かめてもらう
    - ワークフローを置くリポジトリを Claim の条件に書いている
    - ほかの Claim の条件（ブランチ、Reusable Workflow など）を、ワークフローの起動の仕方が満たす
    - 権限の上限が、要求した権限を許す
4. 要求が、許可オーナーのリポジトリと、運用者から受け取った使える権限だけかを確かめる。[Action Reference](action-reference.md) の「Requestable Permissions」にない権限名と水準（Organization permissions の `members` など）は要求できない
5. 保護対象を要求しているなら、運用者に、保護対象の一覧の許可 Caller が同じ 3 点を満たすかを確かめてもらう

直らなければ、注釈の `request_id` を運用者に伝えます。
運用者は、`request_id` から拒否の理由を調べられます。

## 2. Reporting a Failure to the Operator

§1 に当たらない失敗と、§1 の直し方で解消しない失敗は、運用者に伝えます。
ただし、注釈の `message` が `Retry later.` で終わる失敗は一時的な障害のため、まず再実行します。
`the job was canceled` は、ジョブがキャンセルされただけです。

運用者には、次を伝えます。
注釈はトークンも認証情報も含まないため、そのまま渡せます。

- 注釈の全文
- 注釈にあれば、`request_id`
- ワークフロー実行の URL と、何回目の実行か
- 失敗した時刻（ログの `Invoking the Lambda function at` の行の時刻。なければ注釈の時刻）

## 3. Revocation Warning

`revocation failed:` で始まる `::warning::` は、ジョブの終了時にトークンを失効できなかったことを示します。
ジョブは失敗せず、トークンは期限（発行から 1 時間）を過ぎれば使えなくなります。
残ったトークンで操作できるのは、要求したリポジトリに対する、要求した権限の範囲です。
書き込みの権限を要求していれば、期限まで書き込めます。

セルフホストの Runner では、`api.github.com` への通信の許可を確かめます。
GitHub がホストする Runner で繰り返し出るときは、注釈の全文とワークフロー実行の URL を運用者に伝えます。

同じステップに `::error::` の注釈もあれば、そちらを先に引きます。

## 4. References

- [Action Reference](action-reference.md)：Action の入力の書式と検証、要求できる権限
