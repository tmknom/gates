# Audit Records

運用者に向けて、監査記録の在りか、主なキー、目的ごとのクエリを示すリファレンスです。

| 調べたいこと | クエリ |
|---|---|
| 失敗が続いていないか | Failed Requests |
| あるリポジトリか権限を、どのワークフローが要求しているか | Requests for a Repository、Requests for a Permission |
| 書き込みの権限を得たワークフロー | Requests with Write Levels |
| 保護対象の一覧かリポジトリポリシーが拒否した要求 | Denials by the Protected Repositories、Denials by Repository Policies |
| 10 件を超えるリポジトリの要求 | Requests for More than 10 Repositories |
| 保護対象の改名や作り直しの後の食い違い | Protected Repository Mismatches |
| Pull Request を起点にしたジョブへの発行 | Issuance to pull_request_target and workflow_run |

## 1. Where the Records Are

監査記録は、CloudWatch Logs のロググループ `/aws/lambda/gates` の、`msg` が `audit record` の行です。
保持期間は `log_retention_in_days` で決まり、過ぎた記録は探せません。
主なキーは次のとおりです。

| キー | 意味 |
|---|---|
| `time` | 結果が確定した時刻（UTC） |
| `request_id` | 要求ごとの ID。Action の注釈とログに出る値と同じ |
| `result` | 成功なら `success`、失敗ならエラーコード |
| `reason` | 失敗した理由。応答と注釈には出ない |
| `caller.run_id` | 呼び出し元のワークフロー実行の ID。`.../actions/runs/<ID>` の URL でたどれる |
| `caller.event_name` | ワークフローを起動したイベント |
| `caller.workflow_ref` | 呼び出し元のワークフローのファイル（`<オーナー名>/<リポジトリ名>/.github/workflows/<ファイル>@<ref>`） |
| `request.repositories` | 要求したリポジトリ。要求の表記のまま記録される |
| `request.permissions` | 要求した権限。権限名をキー、水準を値とするオブジェクト（`{"contents":"write","pull_requests":"read"}` など） |
| `revocation` | GitHub が発行したトークンを照合で返さなかったときの、失効の結果（`succeeded`、`failed`、`not_attempted`） |
| `policy_read_revocation` | リポジトリポリシーを読むために GATES が取得したトークンの失効の結果（`succeeded`、`failed`、`not_attempted`）。GATES がそのトークンの発行を GitHub に求めなかった要求にはない |
| `claims_set` | 呼び出し元のジョブの OIDC JWT の Claim。許可 Caller の Claim の条件と見比べるのに使う。認可で拒否した要求にも記録される |
| `claims_set.head_ref` | Pull Request の元のブランチ名 |
| `claims_set.repository` | 呼び出し元のリポジトリの完全名。許可 Caller の `claims` の `repository` と見比べるのに使う |

`caller` は、GATES が呼び出し元を確かめた後にだけ記録されます。
`invalid_request` や `invalid_id_token` のような早い段階の失敗は、`caller` で絞るクエリには現れません。

## 2. Queries

`<開始>` と `<終了>` は、ミリ秒の UNIX 時刻です。

### 2.1 Failed Requests

期間の中で失敗した要求を出します。
同じ `result` が続いていれば、[Operator Troubleshooting](troubleshooting-operator.md) でエラーコードから原因を引きます。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <開始> --end-time <終了> \
  --filter-pattern '{ $.msg = "audit record" && $.result != "success" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson | [.time, .request_id, .result, .reason] | @tsv'
```

### 2.2 Requests for a Repository

特定のリポジトリを要求したワークフローを出します。
インストール対象から外す前や、保護対象の一覧を変える前に、そのリポジトリを要求しているワークフローを調べるのに使います。
名前の大文字と小文字は区別しません。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <開始> --end-time <終了> \
  --filter-pattern '{ $.msg = "audit record" }' \
  --query 'events[].message' --output json \
  | jq -r --arg repo '<オーナー名>/<リポジトリ名>' '.[] | fromjson
      | select((.request.repositories // []) | map(ascii_downcase) | index($repo | ascii_downcase))
      | [.time, .result, .caller.workflow_ref, .caller.run_id] | @tsv'
```

### 2.3 Requests for a Permission

特定の権限を要求したワークフローを、要求した水準とともに出します。
発行上限や GitHub App の権限を狭める前に、その権限を使っているワークフローを調べるのに使います。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <開始> --end-time <終了> \
  --filter-pattern '{ $.msg = "audit record" }' \
  --query 'events[].message' --output json \
  | jq -r --arg name '<権限名>' '.[] | fromjson
      | select((.request.permissions // {}) | has($name))
      | [.time, .result, .request.permissions[$name], .caller.workflow_ref, .caller.run_id] | @tsv'
```

### 2.4 Requests with Write Levels

`read` でない水準（`write` と `admin`）を一つでも含む要求を出します。
書き込みの権限を得たワークフローと、その実行を確かめるのに使います。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <開始> --end-time <終了> \
  --filter-pattern '{ $.msg = "audit record" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | select((.request.permissions // {}) | any(.[]; . != "read"))
      | [.time, .result, (.request.permissions | to_entries | map("\(.key):\(.value)") | join(",")), .caller.workflow_ref, .caller.run_id] | @tsv'
```

### 2.5 Denials by the Protected Repositories

保護対象の条件で拒否した要求を出します。
`reason` の `protected repositories[<J>]` は、一覧の `repositories` の 0 から数えた位置で、続く文言が拒否の理由を示します。
理由の読み方は、Operator Troubleshooting の「Reasons for authorization_denied」にあります。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <開始> --end-time <終了> \
  --filter-pattern '{ $.msg = "audit record" && $.result = "authorization_denied" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | select(.reason | contains("matches protected repositories"))
      | [.time, .reason, .claims_set.repository, .claims_set.ref, (.claims_set.job_workflow_ref // ""), .caller.run_id] | @tsv'
```

### 2.6 Denials by Repository Policies

リポジトリポリシーで拒否した要求を出します。
`reason` の `repositories[<I>]` は `request.repositories` の 0 から数えた位置で、続く `repository policy ` で始まる文言が拒否の理由を示します。
理由の読み方と、リポジトリの管理者に伝えることは、Operator Troubleshooting の「Reasons for authorization_denied」にあります。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <開始> --end-time <終了> \
  --filter-pattern '{ $.msg = "audit record" && $.result = "authorization_denied" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | select(.reason | test("repositories\\[[0-9]+\\]: repository policy "))
      | [.time, .reason, (.request.repositories | join(",")), .claims_set.repository, .claims_set.ref, (.claims_set.job_workflow_ref // ""), .caller.run_id] | @tsv'
```

### 2.7 Requests for More than 10 Repositories

11 件以上のリポジトリを一度に要求したワークフローを出します。
これらの要求は `authorization_denied` になります。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <開始> --end-time <終了> \
  --filter-pattern '{ $.msg = "audit record" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | select((.request.repositories // []) | length > 10)
      | [.time, .result, (.request.repositories | length), .caller.workflow_ref, .caller.run_id] | @tsv'
```

### 2.8 Protected Repository Mismatches

保護対象の名前と Repository ID が一覧と食い違って、トークンを返さなかった要求を出します。
保護対象の改名か作り直しの後に一覧を直していないか、一覧の `id` か `name` を書き誤ったことを示します。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <開始> --end-time <終了> \
  --filter-pattern '{ $.msg = "audit record" && $.result = "issuance_verification_failed" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | select(.reason | contains("protected repositories["))
      | [.time, .reason, .revocation, (.request.repositories | join(",")), .caller.run_id] | @tsv'
```

### 2.9 Issuance to pull_request_target and workflow_run

`pull_request_target` と `workflow_run` で起動したジョブへの発行を出します。
見つかったら、そのジョブが信頼できないコードを実行していないかを、ワークフロー実行をたどって確かめます。

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <開始> --end-time <終了> \
  --filter-pattern '{ $.msg = "audit record" && $.result = "success" && ($.caller.event_name = "pull_request_target" || $.caller.event_name = "workflow_run") }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | [.time, .caller.event_name, .caller.workflow_ref, .caller.run_id, .claims_set.head_ref // ""] | @tsv'
```

## 3. Records Outside GATES

IAM が拒否した呼び出しは GATES に届かないため、AWS CloudTrail で調べます。
IAM Role の引き受けは既定で記録されます。
Lambda の呼び出しは、CloudTrail のデータイベントの記録を有効にしたときだけ記録されます。

## 4. References

- [Operator Troubleshooting](troubleshooting-operator.md)：エラーコードと `reason` から、原因と直し方を引くリファレンス
- [AWS — Filter pattern syntax for metric filters, subscription filters, filter log events, and Live Tail](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/FilterAndPatternSyntax.html)
