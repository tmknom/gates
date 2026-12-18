# Audit Records

A reference for operators on where the audit records are, their main keys, and queries by purpose.

| What you want to find | Query |
|---|---|
| Whether failures are continuing | Failed Requests |
| Which workflows request a repository or a permission | Requests for a Repository, Requests for a Permission |
| Workflows that received write permissions | Requests with Write Levels |
| Requests denied by the list of protected repositories or by a repository policy | Denials by the Protected Repositories, Denials by Repository Policies |
| Requests for more than 10 repositories | Requests for More than 10 Repositories |
| Mismatches after a protected repository is renamed or re-created | Protected Repository Mismatches |
| Issuance to jobs that start from a pull request | Issuance to pull_request_target and workflow_run |

## 1. Where the Records Are

The audit records are the lines whose `msg` is `audit record` in the CloudWatch Logs log group `/aws/lambda/gates`.
The retention period is set by `log_retention_in_days`, and records older than that cannot be found.
The main keys are as follows.

| Key | Meaning |
|---|---|
| `time` | The time the result was determined (UTC) |
| `request_id` | The ID of each request. The same value that appears in the action's annotations and log |
| `result` | `success` on success, or the error code on failure |
| `reason` | The reason for the failure. It does not appear in the response or the annotation |
| `caller.run_id` | The ID of the caller's workflow run. It leads to the run through the URL `.../actions/runs/<ID>` |
| `caller.event_name` | The event that triggered the workflow |
| `caller.workflow_ref` | The caller's workflow file (`<owner name>/<repository name>/.github/workflows/<file>@<ref>`) |
| `request.repositories` | The requested repositories. They are recorded as written in the request |
| `request.permissions` | The requested permissions. An object with permission names as keys and levels as values (such as `{"contents":"write","pull_requests":"read"}`) |
| `revocation` | The result of revocation (`succeeded`, `failed`, or `not_attempted`) when GATES did not return a token GitHub issued because it failed the check against the request |
| `policy_read_revocation` | The result of revoking the token GATES obtained to read repository policies (`succeeded`, `failed`, or `not_attempted`). It is absent from requests for which GATES did not ask GitHub to issue that token |
| `claims_set` | The claims of the OIDC JWT of the caller's job. Use them to compare against the claim conditions of allowed callers. They are also recorded for requests denied by authorization |
| `claims_set.head_ref` | The name of the source branch of the pull request |
| `claims_set.repository` | The full name of the caller repository. Use it to compare against `repository` in the `claims` of an allowed caller |

`caller` is recorded only after GATES has verified the caller.
Failures at an early stage, such as `invalid_request` and `invalid_id_token`, do not appear in queries that filter by `caller`.

## 2. Queries

`<start>` and `<end>` are UNIX times in milliseconds.

### 2.1 Failed Requests

This query lists the requests that failed during the period.
If the same `result` keeps appearing, look up the cause from the error code in [Operator Troubleshooting](troubleshooting-operator.md).

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <start> --end-time <end> \
  --filter-pattern '{ $.msg = "audit record" && $.result != "success" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson | [.time, .request_id, .result, .reason] | @tsv'
```

### 2.2 Requests for a Repository

This query lists the workflows that requested a specific repository.
Use it to find the workflows that request the repository before you remove it from the installation scope or change the list of protected repositories.
The name is compared case-insensitively.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <start> --end-time <end> \
  --filter-pattern '{ $.msg = "audit record" }' \
  --query 'events[].message' --output json \
  | jq -r --arg repo '<owner name>/<repository name>' '.[] | fromjson
      | select((.request.repositories // []) | map(ascii_downcase) | index($repo | ascii_downcase))
      | [.time, .result, .caller.workflow_ref, .caller.run_id] | @tsv'
```

### 2.3 Requests for a Permission

This query lists the workflows that requested a specific permission, with the requested level.
Use it to find the workflows that use the permission before you narrow the issuable permissions or the permissions of the GitHub App.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <start> --end-time <end> \
  --filter-pattern '{ $.msg = "audit record" }' \
  --query 'events[].message' --output json \
  | jq -r --arg name '<permission name>' '.[] | fromjson
      | select((.request.permissions // {}) | has($name))
      | [.time, .result, .request.permissions[$name], .caller.workflow_ref, .caller.run_id] | @tsv'
```

### 2.4 Requests with Write Levels

This query lists the requests that include at least one level other than `read` (`write` or `admin`).
Use it to check the workflows that received write permissions, and their runs.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <start> --end-time <end> \
  --filter-pattern '{ $.msg = "audit record" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | select((.request.permissions // {}) | any(.[]; . != "read"))
      | [.time, .result, (.request.permissions | to_entries | map("\(.key):\(.value)") | join(",")), .caller.workflow_ref, .caller.run_id] | @tsv'
```

### 2.5 Denials by the Protected Repositories

This query lists the requests denied by the conditions of a protected repository.
`protected repositories[<J>]` in `reason` is the zero-based position in `repositories` of the list, and the words that follow show the reason for the denial.
How to read the reason is described in Reasons for authorization_denied in Operator Troubleshooting.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <start> --end-time <end> \
  --filter-pattern '{ $.msg = "audit record" && $.result = "authorization_denied" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | select(.reason | contains("matches protected repositories"))
      | [.time, .reason, .claims_set.repository, .claims_set.ref, (.claims_set.job_workflow_ref // ""), .caller.run_id] | @tsv'
```

### 2.6 Denials by Repository Policies

This query lists the requests denied by a repository policy.
`repositories[<I>]` in `reason` is the zero-based position in `request.repositories`, and the words that follow, starting with `repository policy `, show the reason for the denial.
How to read the reason, and what to tell the repository administrator, are described in Reasons for authorization_denied in Operator Troubleshooting.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <start> --end-time <end> \
  --filter-pattern '{ $.msg = "audit record" && $.result = "authorization_denied" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | select(.reason | test("repositories\\[[0-9]+\\]: repository policy "))
      | [.time, .reason, (.request.repositories | join(",")), .claims_set.repository, .claims_set.ref, (.claims_set.job_workflow_ref // ""), .caller.run_id] | @tsv'
```

### 2.7 Requests for More than 10 Repositories

This query lists the workflows that requested 11 or more repositories at once.
These requests result in `authorization_denied`.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <start> --end-time <end> \
  --filter-pattern '{ $.msg = "audit record" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | select((.request.repositories // []) | length > 10)
      | [.time, .result, (.request.repositories | length), .caller.workflow_ref, .caller.run_id] | @tsv'
```

### 2.8 Protected Repository Mismatches

This query lists the requests for which no token was returned because the name and repository ID of a protected repository did not match the list.
They show that the list was not updated after a protected repository was renamed or re-created, or that the `id` or `name` in the list was written incorrectly.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <start> --end-time <end> \
  --filter-pattern '{ $.msg = "audit record" && $.result = "issuance_verification_failed" }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | select(.reason | contains("protected repositories["))
      | [.time, .reason, .revocation, (.request.repositories | join(",")), .caller.run_id] | @tsv'
```

### 2.9 Issuance to pull_request_target and workflow_run

This query lists issuance to jobs triggered by `pull_request_target` and `workflow_run`.
If you find any, follow the workflow run to check that the job does not run untrusted code.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <start> --end-time <end> \
  --filter-pattern '{ $.msg = "audit record" && $.result = "success" && ($.caller.event_name = "pull_request_target" || $.caller.event_name = "workflow_run") }' \
  --query 'events[].message' --output json \
  | jq -r '.[] | fromjson
      | [.time, .caller.event_name, .caller.workflow_ref, .caller.run_id, .claims_set.head_ref // ""] | @tsv'
```

## 3. Records Outside GATES

Calls that IAM denies do not reach GATES, so look them up in AWS CloudTrail.
Assuming the IAM role is recorded by default.
Lambda invocations are recorded only when you enable the recording of CloudTrail data events.

## 4. References

- [Operator Troubleshooting](troubleshooting-operator.md): A reference for looking up the cause and the fix from the error code and the `reason`
- [AWS — Filter pattern syntax for metric filters, subscription filters, filter log events, and Live Tail](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/FilterAndPatternSyntax.html)
