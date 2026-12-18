# Operations

運用者に向けて、デプロイの後に行う作業の手順を示します。

| 作業 | 行う時期 |
|---|---|
| インストール対象と、GitHub App の権限と発行上限を変える | 操作させたいリポジトリか、ワークフローに要る権限が変わったとき |
| 保護対象の一覧を変える | リポジトリポリシーの書き換えでも越えさせたくない制限が要るリポジトリか、それを要求するワークフローが変わったとき。保護対象か許可 Caller のリポジトリを改名したとき |
| 監査記録を確かめる | 定期的に。失敗や悪用の疑いを調べるとき |
| `terraform.tfvars` の値を変える | Audience、同時実行数、保持期間を変えるとき。許可オーナーが改名したとき |
| GATES を新しいリリースに更新する | 新しいリリースが出たとき |
| 鍵の更新を行う | 定期の更新の時期。鍵の漏えいが疑われるとき |
| 発行や署名を止める | 悪用が疑われるとき |

Terraform の操作は、デプロイしたときと同じツールと AWS の一時認証情報で、`terraform/local/` を保管した GATES のリポジトリのルートから実行します。

## 1. Managing the Installation Scope and Permissions

### 1.1 Adding and Removing Repositories

インストール対象は、GitHub App とオーナーの管理者が GitHub の画面で変えます。
GATES の設定は変えません。

1. Installation の設定画面を開く。ユーザーアカウントなら `Settings` → `Applications` → `Installed GitHub Apps` で、Organization なら Organization の `Settings` → `GitHub Apps` で、GitHub App の `Configure` をクリックする
2. `Repository access` が `Only select repositories` であることを確かめる
3. `Select repositories` で、リポジトリを加えるか外す
4. `Save` をクリックする

加えたリポジトリは、その管理者がリポジトリポリシーを置くまで、どのワークフローからも要求できません。
加えたことを、そのリポジトリの管理者に伝え、[Repository Policy](repository-policy.md) に従ってリポジトリポリシーを置いてもらいます。

変更は、1 分ほどで発行に反映されます。

**外したリポジトリを要求するワークフローは、ほかのリポジトリと一緒に要求していても、要求全体が失敗します。**
外す前に、そのリポジトリを要求しているワークフローを [Audit Records](audit-records.md) の「Requests for a Repository」のクエリで調べ、ワークフロー利用者に直してもらいます。

インストール対象はトークンで操作される側のリポジトリで、GATES を呼び出す側とは別です。
新しいリポジトリのワークフローから GATES を呼び出せるようにするには、そのリポジトリに接続情報を登録します。

### 1.2 Changing the Permissions

**GitHub App の権限と発行上限の変更は、どのリポジトリのリポジトリポリシーでも許せる権限を変える、認可境界の変更です。**
加えた権限は、リポジトリの管理者がリポジトリポリシーで許せば、運用者のレビューを経ずにワークフローに渡ります。
変更の前に、その権限をリポジトリの管理者の判断で渡してよいかを判断します。

権限を広げるときは、GitHub App の権限と発行上限の両方を変えます。
どちらか一方だけでは、加えた権限は発行されません。

1. GitHub App の設定ページの `Permissions & events` で、Repository permissions に権限を加え、`Save changes` をクリックする
2. Installation の設定画面に出る `Permission updates requested. Review request.` の `Review request` から、加えた権限を承認する。承認するまで、加えた権限は Installation に付与されない
3. `terraform.tfvars` の `issuable_permissions` に同じ権限を加えて適用する。Plan は、`aws_lambda_function.gates` の環境変数 `GATES_ISSUABLE_PERMISSIONS` の変更だけを示す
4. ワークフロー利用者に、使えるようになった権限を伝える。要求するリポジトリのリポジトリポリシーの権限の上限にも、その権限が要る

承認は、GitHub App とオーナーの管理者が行います。
身に覚えのない `Permission updates requested.` は承認しません。

権限を狭めるときは、先に Audit Records の「Requests for a Permission」のクエリで、その権限を要求しているワークフローを調べ、ワークフロー利用者に要求から外してもらいます。
`contents:write` を `contents:read` にするように水準を下げるときは、`write` の要求だけを調べます。
外さないまま狭めると、そのワークフローの要求は全体が失敗します。
そのうえで、発行上限から外して適用し、GitHub App の権限からも外します。
発行上限から外すだけでは、GATES を経ない署名で得られる権限は狭まりません。

**発行上限を狭めても、発行済みのトークンは失効しません。**
発行済みのトークンは、期限（発行から 1 時間）まで、発行したときの権限で使えます。
悪用を止めるために狭めるときは、[Stopping GATES](stop-issuance.md) の手段もあわせて検討します。

### 1.3 Changing the Protected Repositories

保護対象の一覧の変更と、保護対象か許可 Caller のリポジトリの改名に伴う修正は、[Protected Repositories](protected-repositories.md) の手順で行います。

## 2. Reviewing Audit Records

定期的に、次を確かめます。
クエリは Audit Records にあります。

- **失敗した要求**：同じエラーコードが続いていないか
- **書き込みの権限を得たワークフロー**：身に覚えのないワークフローが `write` か `admin` を要求していないか
- **`pull_request_target` と `workflow_run` で起動したジョブへの発行**：そのジョブが信頼できないコードを実行していないか

## 3. Changing Settings

### 3.1 Applying a Change

`terraform/local/terraform.tfvars` の値を変えたら、次の順に適用します。

1. いまデプロイしているリリースのタグをチェックアウトしてあることを確かめる。別のリリースのソースでは、関数のコードの差分も Plan に出る
2. `make tf-plan` が、変えた値について以下の節に書いた差分だけを示すことを確かめる
3. `make tf-apply` で適用し、もう一度 `make tf-plan` を実行して `No changes` を確かめる
4. GATES からトークンを受け取るワークフローを実行し、発行が成功することを確かめる

```bash
make tf-plan
make tf-apply
make tf-plan
```

`kms_keys` と `active_kms_key` は、[Key Rotation](rotate-key.md) の手順で変えます。
`issuable_permissions` は、「Changing the Permissions」の手順で GitHub App の権限とあわせて変えます。
`protected_repositories` は、Protected Repositories の手順で変えます。
`repository_policy_enforcement` は `true` のままにします。`false` にすると変わることと、切り替えの手順は、[Without Repository Policy Enforcement](without-policy-enforcement.md) にあります。

### 3.2 Audience

`gates_audience` を変えたら、ワークフローが参照する Variable の `GATES_AUDIENCE` も同じ値に変えます。
GATES は Audience を一つしか受け付けないため、適用と Variable の変更のあいだに動いたワークフローは `error code "invalid_id_token"` で失敗します。
ワークフローが動かない時間帯に、続けて行います。

Plan は、`aws_lambda_function.gates` の環境変数 `GATES_AUDIENCE` の変更だけを示します。

### 3.3 Reserved Concurrency and Log Retention

`lambda_reserved_concurrency` を変えると、Plan は `aws_lambda_function.gates` の `reserved_concurrent_executions` の変更だけを示します。

`log_retention_in_days` を変えると、Plan は `aws_cloudwatch_log_group.lambda` の `retention_in_days` の変更だけを示します。
**保持期間を短くすると、新しい期間を過ぎた記録は削除され、後から延ばしても戻りません。**

### 3.4 Owner Name after a Rename

許可オーナーの名前が変わったら、`allowed_owner_name` を新しい名前にして適用し直します。
適用し直すまで、Action は `AssumeRoleWithWebIdentity failed` で失敗し、発行は止まります。

許可 Caller の `claims` の `repository`（と、書いていれば `job_workflow_ref`）はオーナー名を含むため、保護対象の一覧も直して同じ適用に含め、各リポジトリの管理者にもリポジトリポリシーを直してもらいます。
直すまで、その許可 Caller に当たっていた要求は拒否されます。
ワークフローの `repositories` に古い名前が残っていれば、ワークフロー利用者に直してもらいます。

Plan は、`aws_iam_role.github_actions` の Trust Policy と、`aws_lambda_function.gates` の環境変数 `GATES_ALLOWED_OWNER_NAME` の変更だけを示します。
保護対象の一覧も直したなら、`GATES_PROTECTED_REPOSITORIES` の変更も加わります。

### 3.5 Values Fixed at Deployment

`allowed_owner_id`、`allowed_owner_type`、`github_app_client_id` は、デプロイのときに決めて変えない値です。
許可オーナーや GitHub App を別のものに変える手順は用意していません。

## 4. Updating GATES

### 4.1 Order of the Update

Lambda の関数と、ワークフローが参照する Action は、同じリリースにそろえます。
Lambda を先に更新し、ワークフロー利用者が Action の参照先を後から更新します。
そろうまでのあいだは、ワークフローが失敗することがあるため、更新の時期を事前にワークフロー利用者に伝えておきます。

### 4.2 Before the Update

リリースのページ（`https://github.com/tmknom/gates/releases`）で、更新先の変更点を読みます。
Terraform の変数の追加は、次の差分でも確かめられます。
加わった変数があれば、`terraform/local/terraform.tfvars` に値を足します。

```bash
git fetch --tags
git diff <更新前のバージョン> <更新後のバージョン> -- terraform/terraform.tfvars.example
```

更新先の配布物をダウンロードし、[Release Verification](verify-release.md) の手順でチェックサムと Attestation を検証します。
検証に失敗したリリースには更新しません。

必須の変数か、保護対象の一覧とリポジトリポリシーの書式が変わったリリースをまたいで更新するときは、先に「Upgrading across Format Changes」を確かめます。

### 4.3 Applying the New Release

更新先のタグをチェックアウトし、Plan を確かめます。

```bash
git switch --detach <更新後のバージョン>
make tf-plan
```

Terraform の定義が変わっていないリリースなら、Plan は `aws_lambda_function.gates` の `source_code_hash` の変更だけを示します。
リリースの変更点にない差分が現れたら、適用しません。

`make tf-plan` が `Instance cannot be destroyed` で止まったら、Plan が KMS Key の削除か置換を含んでいます。
出力で `aws_kms_external_key.signing` の `# forces replacement` の行を探し、原因の値を元に戻します。
**`prevent_destroy` を外して適用してはいけません。** KMS Key を削除すると、インポートした鍵素材も失われます。

Plan に問題がなければ、適用します。

```bash
make tf-apply
make tf-plan
```

### 4.4 Checking the Updated Deployment

[Release Verification](verify-release.md) の手順で、関数のコードが更新先の配布物と同じであることを確かめます。
続けて、GATES からトークンを受け取るワークフローの Action の参照先を、更新先のタグのコミットの SHA（`git rev-parse HEAD`）に変えて実行し、成功を確かめます。
成功したら、ワークフロー利用者に、Action の参照先を同じコミットに更新するよう伝えます。

### 4.5 Returning to the Previous Release

更新の後に問題が見つかったら、更新前のタグをチェックアウトし、更新と同じ手順で適用し直します。
Plan に KMS Key の削除や置換が含まれていれば、適用しません。
リポジトリポリシーか保護対象の一覧の書式が変わるリリースから戻すときは、`protected_repositories` と各リポジトリの `gates.yaml` も、戻す先のリリースの書式に戻します。
ワークフロー利用者が Action の参照先を更新済みなら、更新前のコミットに戻してもらいます。

## 5. Rotating the Key

手順は [Key Rotation](rotate-key.md) にあります。
次のときに、鍵の更新を行います。

- **定期の更新**：GitHub App の秘密鍵には有効期限がない。間隔は、自組織の鍵の管理の方針に合わせる
- **秘密鍵のコピーが残った疑い**：インポートのときの秘密鍵のファイルが、削除されずに残ったか、バックアップなどに写った疑いがあるとき
- **鍵を扱う権限を持つ人の交代**：Terraform を適用する権限、Key Policy を書き換える権限、鍵素材をインポートする権限を持っていた人が外れたとき。その人は秘密鍵を手元に持っていたか、KMS Key に自分の署名を許す Grant を作れた。新しい KMS Key には、それまでの Grant はない

外れた人の AWS の権限は、鍵の更新とは別に取り除きます。

## 6. When Abuse Is Suspected

発行や署名を止める手順は、[Stopping GATES](stop-issuance.md) にあります。

## 7. Upgrading across Format Changes

更新前のリリースが次のどれかに当たるときだけ、更新の前に確かめます。

保護対象の一覧を持たないリリースから更新するときは、次を確かめます。

- **`protected_repositories` が必須になる**：既定値がないため、`terraform.tfvars` に書くまで `make tf-plan` が止まる。保護対象を置かないなら `repositories: []` を書く。書き方は Protected Repositories にある。Plan は、`aws_lambda_function.gates` の `source_code_hash` に加えて、環境変数 `GATES_PROTECTED_REPOSITORIES` の追加を示す
- **発行上限の高い水準が、低い水準の要求も許すようになる**：`contents:write` だけを含めた発行上限では、これまで拒否していた `contents:read` の要求も発行されるようになる。高い水準だけを含めた権限名ごとに、低い水準の要求が発行されてよいかを確かめる。`contents:read` と `contents:write` の両方を書いた発行上限は、`contents:write` だけを書いたものと同じ意味になる

リポジトリポリシーを持たないリリースから更新するときは、次を確かめます。

- **`repository_policy_enforcement` が必須になる**：既定値がないため、`terraform.tfvars` に書くまで `make tf-plan` が止まる。これまでと同じ動作にするなら `false` を書いて更新し、更新を終えてから Without Repository Policy Enforcement の「Switching to Enforcement」の手順で `true` に切り替える。Plan は、`aws_lambda_function.gates` の `source_code_hash` に加えて、環境変数 `GATES_REPOSITORY_POLICY_ENFORCEMENT` の追加と、`timeout` の 45 から 75 への変更を示す

許可 Caller を `callers` と `repository_name` で書くリリースから更新するときは、次を確かめます。

- **古い書式の `protected_repositories` は受け付けない**：`make tf-plan` が止まる。エントリを `repository`（`id` と `name`）と `policy` に分け、許可 Caller を `claims`（`repository_id` と、オーナー名を含む完全名の `repository`）と `permissions` で書き直す。書き方は Protected Repositories にある
- **古い書式の `gates.yaml` は不正として扱われる**：書き換えていないリポジトリへの要求は、どの Caller からも拒否される。先頭に `version: v1alpha1` を書き、`callers` を `policy` に、各許可 Caller の `repository_id` と `repository_name` を `claims` の `repository_id` と完全名の `repository` にする。書き方は Repository Policy にある
- **名前の比べ方が変わる**：許可 Caller のリポジトリの名前は、大文字小文字を区別しない比較から、完全名の完全一致になる。`gh api repos/<オーナー名>/<リポジトリ名> --jq .full_name` の出力を写す

新しい書式の `gates.yaml` を既定ブランチに入れてから新しいリリースを適用するまで、そのリポジトリへの発行が止まります。
次の順で進めると、止まる時間を短くできます。

1. インストール対象のリポジトリの管理者に、新しい書式の `gates.yaml` を用意してもらい、既定ブランチに入れる時期と、適用の時期を合わせる
2. `terraform.tfvars` の `protected_repositories` を新しい書式に書き換え、「Applying the New Release」の Plan を取る。Plan は `source_code_hash` と環境変数 `GATES_PROTECTED_REPOSITORIES` の変更を示す
3. 各リポジトリの `gates.yaml` を既定ブランチに入れる。ここから、それらのリポジトリへの要求は拒否される
4. Plan を取り直して適用する。適用した後の要求から、新しい書式で判定される

## 8. References

- [Security Considerations](security-considerations.md)：インストール対象に加えてよいリポジトリと、付与を避ける権限
- [Audit Records](audit-records.md)：監査記録のキーと、目的ごとのクエリ
- [GitHub — Reviewing and modifying installed GitHub Apps](https://docs.github.com/en/apps/using-github-apps/reviewing-and-modifying-installed-github-apps)
- [GitHub — Modifying a GitHub App registration](https://docs.github.com/en/apps/maintaining-github-apps/modifying-a-github-app-registration)
- [GitHub — Approving updated permissions for a GitHub App](https://docs.github.com/en/apps/using-github-apps/approving-updated-permissions-for-a-github-app)
- [AWS — Change log data retention in CloudWatch Logs](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/Working-with-log-groups-and-streams.html)
