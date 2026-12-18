# Protected Repositories

運用者に向けて、保護対象の一覧の書式、`make tf-plan` が止める誤りと止めない誤り、置ける件数、変更と改名の手順を示すリファレンスです。
保護対象を置かないデプロイでは、`protected_repositories` を `repositories: []` のままにし、本文書は要りません。

## 1. When to Protect a Repository

リポジトリポリシーは、そのリポジトリの既定ブランチに書き込める人と、`contents:write` か `administration:write` のトークンを受け取ったワークフローが書き換えられます。
その書き換えでも越えさせたくない制限（main ブランチのワークフローにしか書き込ませない、など）が要るリポジトリを、保護対象にします。
保護対象の一覧は運用者が GATES の設定として持つため、リポジトリポリシーを書き換えても変わりません。

保護対象への要求は、次のすべてが許すときだけ通ります。

- GitHub App の権限と発行上限
- 保護対象の一覧の、要求に当てはまった許可 Caller の権限の上限
- そのリポジトリのリポジトリポリシー。保護対象にも、リポジトリポリシーが要る

## 2. Format

`terraform/local/terraform.tfvars` の `protected_repositories` に、YAML で書きます。
変数を消すと `make tf-plan` が止まるため、保護対象を置かないときも `repositories: []` を書きます。

```hcl
protected_repositories = <<-EOT
  repositories:
    # 共通基盤
    - repository:
        id: "200"
        name: platform-infra
      policy:
        - claims:
            repository_id: "100"
            repository: example-owner/deploy-tools
            ref: refs/heads/main
          permissions:
            contents: write
            pull_requests: read
    # どの要求も許さない
    - repository:
        id: "201"
        name: audit-records
      policy: []
EOT
```

| キー | 書くもの |
|---|---|
| `repository` | 保護対象。`id` に Repository ID を、`name` にオーナー名を含まないリポジトリ名を書く |
| `policy` | 保護対象の許可 Caller の列。`[]` は、どの要求も許さないことを示す |
| `claims` | 許可 Caller の Claim の条件。`repository_id` に Caller のリポジトリの Repository ID を、`repository` にオーナー名を含む完全名を書き、要求を絞るならほかの Claim の条件を足す |
| `permissions` | 許可 Caller の権限の上限。権限名をキー、許す最も高い水準を値にして、1 組以上書く。権限名と水準は [Action Reference](action-reference.md) の「Requestable Permissions」にあるものにする |

`policy` の書き方は、リポジトリポリシーの `policy` と同じです。
Claim の条件の意味と、どの Claim が制限として効くかは、[Repository Policy](repository-policy.md) にあります。
保護対象の `repository` と、`claims` の `repository` は、指すリポジトリも比べ方も違います。

- **保護対象の `repository`**：GATES が保護するリポジトリ。`name` はオーナー名を含まず、要求の名前と大文字小文字を区別せずに比べる
- **`claims` の `repository`**：要求するワークフローのリポジトリ。オーナー名を含む完全名で、OIDC JWT の値と大文字小文字まで完全に一致する必要がある

Repository ID と、オーナー名を含む完全名は、次のコマンドがこの順に出力します。
画面の表示や記憶から書かず、出力を写します。

```bash
gh api repos/<オーナー名>/<リポジトリ名> --jq '[.id, .full_name] | @tsv'
```

```text
1296269	octocat/Hello-World
```

書くときは、次を守ります。

- **ID は引用符で囲む**：`id: 200` のように引用符がないと、`make tf-plan` が止まる
- **Claim の値は文字列で書く**：`repository_id: 100` のような数字や、`yes`、`on`、`no`、`off` のような値は、引用符がないと `make tf-plan` が止まる。迷ったら囲む
- **名前は、迷ったら引用符で囲む**：`123` や `true` のように、文字列以外に読める名前は、引用符がないと、適用した後に Lambda の関数が初期化に失敗する。`2001-12-14` のような日付の形の名前は、引用符がないと `make tf-plan` が止まる
- **どの要求も許さないなら `policy: []` にする**：許可 Caller の `permissions` を空にすると、`make tf-plan` が止まる
- **発行上限が許さない権限は、権限の上限に書いても発行されない**
- **コメントも大きさに数える**：一覧はコメントを含めてそのまま Lambda の環境変数に入り、Plan の差分にも出る

## 3. What make tf-plan Catches

`make tf-plan` が止める誤りは、次のとおりです。

- YAML として読めない値
- 構造の誤り（キーの欠落、未知のキー、`policy` を `- ` の並びでなく `キー: 値` で書くような値の形の誤り）
- ID の表記の誤り
- 保護対象の名前と権限の文字種の誤り
- 保護対象の ID と名前の重複
- `repository_id` か `repository` のない `claims`
- 文字列でない Claim の値
- 同じ保護対象の中の、`claims` がまったく同じ許可 Caller の重複
- 空の `permissions`
- 環境変数の大きさの超過

**次の誤りは `make tf-plan` を通り、適用すると Lambda の関数が初期化に失敗して、どの要求にもトークンを返さなくなります。**

- 権限の上限に、「Requestable Permissions」にない組がある（`members: read`、`contents: admin` など）
- 同じまとまり（最上位、一つの保護対象、一つの `repository`、一つの許可 Caller、一つの `claims`、一つの `permissions`）の中に同じキーが 2 つある（`name` を 2 回書くなど）
- アンカー（`&`）、エイリアス（`*`）、マージキー（`<<`）、タグ（`!!str` など）、`%TAG` の行がある
- 文字列以外に読める、引用符のない名前か権限がある（`name: 123`、`contents: true`）
- `claims` に、引用符のない `1:` や `true:` のような、文字列以外に読めるキーがある
- BOM か、NEL（U+0085）、LS（U+2028）、PS（U+2029）の文字がある

初期化に失敗すると、どの要求も `the Lambda function returned FunctionError` で失敗します。
誤りの位置は、[Operator Troubleshooting](troubleshooting-operator.md) の手順で、ログの `initialization failed` の行から読みます。

書式としては正しい Claim の名前か値の誤り（`ref` を `refs` と書く、ブランチ名を誤るなど）は、`make tf-plan` も Lambda の関数の初期化も止めません。
その許可 Caller がどの要求にも当てはまらなくなるだけのため、適用した後に、条件を満たすワークフローから発行されるかを確かめます。

## 4. How Many Entries Fit

Lambda の環境変数の合計は 4096 バイトまでで、日本語は 1 文字 3 バイトになります。
超えると、`make tf-plan` が `the environment variables of the Lambda function must total at most 4096 bytes as JSON` で始まるエラーで止まります。

置ける保護対象の数は、名前の長さ、許可 Caller と Claim の条件の数、コメントで変わります。
次の前提では 14 件ほどで、`ref` の条件を 1 行足すと 12 件ほどになります。

- 保護対象の名前は 20 文字
- 許可 Caller は保護対象ごとに 1 件で、`claims` は `repository_id` と `repository` だけ。完全名は 31 文字
- 権限は 1 行で、コメントはない

足りなくなったら、保護対象を、リポジトリポリシーを書き換えられる人にも越えさせたくない制限が要るリポジトリに絞ります。

## 5. Changing the List

**保護対象の一覧の変更は、保護対象を要求できるワークフローと権限を変える、認可境界の変更です。**
保護対象を加える、外す、許可 Caller を加える、外す、Claim の条件を変える、権限の上限を変える、のどれも同じ手順で行います。

1. 保護対象を加えるか、許可 Caller を外すか、Claim の条件を足すか、条件の値を変えるか、権限の上限を狭めるときは、先に [Audit Records](audit-records.md) の「Requests for a Repository」のクエリで、その保護対象を要求しているワークフローを調べる。許されなくなる要求は、ほかのリポジトリと一緒に要求していても全体が失敗するため、ワークフロー利用者に直してもらうか、そのワークフローのリポジトリを許可 Caller に加える
2. `terraform.tfvars` の `protected_repositories` を変える
3. `make tf-plan` が、`aws_lambda_function.gates` の環境変数 `GATES_PROTECTED_REPOSITORIES` の変更だけを示すことを確かめ、`make tf-apply` で適用する。Plan の差分には、コメントを含めた一覧の全体が出る
4. GATES からトークンを受け取るワークフローを実行し、発行が成功することを確かめる
5. 許可 Caller を加えたら、保護対象のリポジトリの管理者に、リポジトリポリシーにも同じ許可 Caller を加えてもらう。許可 Caller のワークフロー利用者には、要求できるようになった保護対象と権限の上限を伝える

適用が完了した後の要求から、新しい一覧で判定されます。

**一覧を変えても、発行済みのトークンは失効しません。**
保護対象を加えたときも、許可 Caller を外したときも、それまでに発行したトークンは、期限（発行から 1 時間）まで発行したときの対象と権限で使えます。
悪用を止めるために変えるときは、発行や署名そのものを止める手段もあわせて検討します。

## 6. Renaming a Protected Repository

保護対象を改名すると、一覧の `name` を新しい名前に直すまで、その保護対象への発行が止まります。
新しい名前の要求は `issuance_verification_failed` に、旧名の要求は `authorization_denied` か `github_issuance_rejected` になります。
新しい名前の要求のたびに、GitHub 側ではトークンが発行され、GATES が失効を試みるため、改名から一覧の更新までの時間を短くします。

1. 改名の時期を、その保護対象を要求するワークフロー利用者と合わせる
2. リポジトリを改名する
3. 一覧の保護対象の `name` を新しい名前にして、「Changing the List」の手順で適用する。`id` は変えない
4. ワークフロー利用者に、`repositories` を新しい名前に直してもらう

保護対象を削除して同じ名前で作り直したリポジトリは、別の Repository ID を持ちます。
一覧を直すまで、作り直したリポジトリへの要求は、どの Caller からでも `authorization_denied` か `issuance_verification_failed` になります。
保護するなら新しい Repository ID を調べて `id` を直し、保護しないなら一覧から外します。

## 7. Renaming an Allowed Caller Repository

許可 Caller のリポジトリを改名すると、一覧の `claims` の `repository` を新しい完全名に直すまで、そのリポジトリのワークフローからの保護対象への要求は `authorization_denied` になります。
許可オーナーの名前を変えたときも、すべての許可 Caller の `repository` が変わるため、`allowed_owner_name` の変更と同じ適用で直します。

1. 改名の時期を、そのリポジトリのワークフロー利用者と合わせる
2. リポジトリを改名する
3. 一覧の、そのリポジトリの許可 Caller の `claims` の `repository` を、大文字小文字を含めて新しい完全名にして、「Changing the List」の手順で適用する。`repository_id` は変えない。`job_workflow_ref` のように完全名を含むほかの Claim の条件も直す。同じリポジトリを複数の保護対象の許可 Caller にしていれば、すべて直す

許可 Caller のリポジトリを削除して同じ名前で作り直したときも、新しいリポジトリは許可を引き継がず、要求は `authorization_denied` になります。
許可するなら、新しい Repository ID を調べて `repository_id` を直します。

## 8. References

- [Repository Policy](repository-policy.md)：Claim の条件の意味と、制限として効く Claim の選び方
- [Operator Troubleshooting](troubleshooting-operator.md)：保護対象の一覧が拒否した要求の `reason` と、初期化の失敗のログの読み方
