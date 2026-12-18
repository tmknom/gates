# Operator Troubleshooting

A reference for operators to look up, from the audit records and logs, the cause and the fix of a failure that a workflow user reports.
Failures that workflow users can fix themselves are in [Troubleshooting](troubleshooting.md).

| Clue | Section to look in |
|---|---|
| The annotation has a `request_id` | Find the audit record in Finding the Audit Record, then look up the error code in Causes and Fixes by Error Code |
| The annotation starts with `AssumeRoleWithWebIdentity failed`, `the Lambda Invoke failed`, or `the Lambda function returned FunctionError` | Failures without a request_id |

## 1. Finding the Audit Record

Run the commands with temporary credentials that can read the logs and settings of the AWS account where GATES is applied, with `AWS_REGION` set to the region of GATES.

If you have a `request_id`, use it to find the audit record.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --filter-pattern '{ $.request_id = "<request_id>" }' \
  --query 'events[].message' --output json \
  | jq '.[] | fromjson | select(.msg == "audit record") | del(.claims_set)'
```

`result` is the error code, and `reason` is the reason for the failure.
`reason` does not appear in the response or the annotation, so the workflow user cannot see it.

If there is no `request_id` and the annotation starts with `GATES returned a failure response`, search by the workflow run ID (the `<ID>` in the URL `.../actions/runs/<ID>`).
Requests that failed before GATES verified the caller (`invalid_request`, `invalid_id_token`, and so on) cannot be found this way, so search for them by time.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --filter-pattern '{ $.caller.run_id = <workflow run ID> }' \
  --query 'events[].message' --output json \
  | jq -c '.[] | fromjson | {time, request_id, result, reason, run_attempt: .caller.run_attempt}'
```

## 2. Causes and Fixes by Error Code

| Error code | Cause | What to check and how to fix it |
|---|---|---|
| `invalid_request` | The request is malformed. This also happens when the action and GATES are from different releases | See the invalid field in `reason`. Tell the workflow user the fix in Troubleshooting. Check that the action is referenced at the same release as the deployed GATES |
| `invalid_id_token` | The OIDC JWT for GATES is not accepted. The audience does not match, the token has expired, the signature is invalid, and so on | Check that the Variable `GATES_AUDIENCE` is the same as `gates_audience` |
| `authorization_denied` | A request for a repository outside the allowed owner, or for a permission that cannot be requested. A request that a repository policy or the list of protected repositories does not allow (it meets the claim conditions of no allowed caller, or exceeds the permission limit). A request for 11 or more repositories. Tell the causes apart by `reason` | Follow the tables in Reasons for authorization_denied |
| `identity_verification_unavailable` | The public keys of GitHub OIDC are temporarily unavailable | A rerun may resolve it. If it keeps happening, see [GitHub Status](https://www.githubstatus.com/) |
| `signing_unavailable` | Signing by AWS KMS failed temporarily | A rerun may resolve it. If `reason` is `ThrottlingException` and it keeps happening, check the KMS quotas |
| `installation_unavailable` | GATES cannot use the installation. The GitHub App was uninstalled (`status 404`), the installation is suspended (`installation is suspended`), `github_app_client_id` is wrong, the active key does not match a key of the GitHub App, or the key was deleted from GitHub | If the GitHub App was uninstalled, reinstall it with `Only select repositories`. If the installation is suspended, check that it was not suspended on purpose in response to abuse before you unsuspend it. Check for a key mismatch as described below |
| `github_api_unavailable` | The GitHub API failed temporarily. This includes a temporary failure to issue the token that reads repository policies or to read a repository policy, and a case where reading the repository policies of all the repositories did not finish in time (`reason` starts with `issue policy read token: ` or `fetch repository policy: `) | A rerun may resolve it. If it keeps happening, see GitHub Status |
| `github_issuance_rejected` | A request for a repository that is not in the installation scope or does not exist. Or a request for a permission that is not granted to the GitHub App, or for a level higher than the granted level. When the `Single file` permission is not granted to the GitHub App or is not approved on the installation, every request that passes authorization also results in `github_issuance_rejected` (`reason` starts with `issue policy read token: `) | Compare `request.repositories` with the repositories on the installation page. Compare `request.permissions` with the Repository permissions of the GitHub App. If `reason` starts with `issue policy read token: ` and the repositories are correct, check that `Single file` is granted to the GitHub App and approved. If everything is correct and the request is still rejected, note the GitHub request ID in `reason` and contact GitHub |
| `issuance_verification_failed` | The token GitHub returned does not match the request. If `reason` contains `protected repositories[<J>]`, the pair of name and repository ID of a protected repository does not match the list of protected repositories. If `reason` contains `single_file_paths`, the `Single file` path of the GitHub App is not `gates.yaml` alone. If it contains `does not match the repository whose repository policy was read`, the repository was re-created, or another repository took its name, right after its repository policy was read | If it contains `protected repositories[<J>]`, fix the list of protected repositories as described in Protected Repository Mismatch. If it contains `single_file_paths`, set the `Single file` path of the GitHub App to `gates.yaml` alone. A mismatch with the repository whose repository policy was read may be resolved by a rerun. If it is none of these, note `reason` and the GitHub request ID, and report them to the GATES developers. In every case, if `revocation` is `failed`, the token may remain until it expires (one hour after issuance). For a verification failure whose `reason` starts with `issue policy read token: `, the result of revoking the token that reads repository policies is in `policy_read_revocation`, and if it is `failed`, that token may remain in the same way |
| `internal_error` | A failure that fits no other code. The active KMS key cannot be used (disabled, scheduled for deletion, or key material not yet imported), the Lambda function lacks a permission, the Lambda function panicked, and so on. This includes a case where GitHub answered a repository policy read with a response that does not show whether the file exists, and a request for a repository named `.` or `..` (`reason` starts with `fetch repository policy: `) | If `reason` starts with `fetch repository policy: `, ask the workflow user to fix a request for a repository named `.` or `..`. Otherwise, note `reason` and report it to the GATES developers. For the other causes, check the state of the KMS key as described below. If it is `Disabled`, check that it was not disabled on purpose in response to abuse or during key rotation before you enable it. If it is `PendingDeletion`, cancel the scheduled deletion. If it is `PendingImport`, import the key material as described in [Key Material Import](import-key-material.md). For a panic, see the `panic recovered` line with the same `request_id` |

If `github_issuance_rejected` or `issuance_verification_failed` continues after you add a permission to the GitHub App, check whether the installation settings page shows `Permission updates requested. Review request.`.
A permission added to the GitHub App is not granted to the installation until it is approved on the installation side.

Check the state of the active KMS key.

```bash
aws lambda get-function --function-name gates \
  --query 'Configuration.Environment.Variables.GATES_KMS_KEY_ARN' --output text
aws kms describe-key --key-id <KMS key ARN> --query 'KeyMetadata.KeyState' --output text
```

To check that the active key matches a key of the GitHub App, compare the following output with the value after `SHA256:` under `Credentials` → `Key pairs` of the GitHub App.
If no key matches, replace the key with a new one through key rotation.

```bash
aws kms get-public-key --key-id <KMS key ARN> --query PublicKey --output text \
  | openssl base64 -d -A | openssl sha256 -binary | openssl base64
```

### 2.1 Reasons for authorization_denied

The `reason` of `authorization_denied` starts with `authorization denied: `, and the words that follow show the condition that was not met.
The form of the words tells you which setting denied the request.

- **Starts with `repositories[<I>]: repository policy `**: The repository policy of the `<I>`th repository in `request.repositories` denied the request. Look it up in the second table
- **Starts with `repositories[<I>] matches protected repositories[<J>]: `**: The list of protected repositories denied the request. Look it up in the first table
- **Neither**: The allowed owner, the requestable permissions, the issuable permissions, or the number of repositories denied the request. Look it up in the first three rows of the first table and the first row of the second table

`<I>` is the zero-based position in `request.repositories`, and `<J>` is the zero-based position in `repositories` of `protected_repositories`.
`policy[<K>]` is the position in the `policy` of that protected repository.
`reason` shows no repository ID, name, or claim condition, so find the element of the list of protected repositories by its position, and compare it with the values of `claims_set` in the audit record.
The full name of the caller repository is in `claims_set.repository`, and its repository ID is in `claims_set.repository_id`.
`...` in the table stands for `repositories[<I>] matches protected repositories[<J>]`.

| Words after `authorization denied: ` | Cause | Fix |
|---|---|---|
| `repositories[<I>] owner name does not match allowed owner name` | The request names a repository outside the allowed owner | Ask the workflow user to request only repositories of the allowed owner |
| `permissions are not within allowed permissions` | The request names a permission name or level that is not in Requestable Permissions in the Action Reference | Tell the workflow user the fix in Troubleshooting |
| `permissions are not within issuable permissions` | The request names a permission name or level that the issuable permissions do not allow (such as `write` for a permission name whose issuable permissions include only `read`) | If the workflow needs it, decide whether to add it to both the issuable permissions and the permissions of the GitHub App. Once added, the permission reaches workflows without the operator's review whenever a repository administrator allows it in a repository policy |
| `...: no allowed callers are listed` | The request names a protected repository that has no allowed callers | Ask the workflow user to remove it from the request. To allow it, check that it was not stopped on purpose in response to abuse, and then add an allowed caller |
| `...: allowed callers match all claim conditions, but permissions are not within the union of their permission limits` | Some allowed callers have all their claim conditions met, but the request names a permission name or level that the union of their permission limits does not allow | Decide whether to ask the workflow user to fix the request or to widen the permission limit |
| `...: an allowed caller matches the repository id and full name, but none matches all claim conditions` | An allowed caller matches on `repository_id` and `repository`, but no allowed caller has all its claim conditions met (a condition such as `ref` does not match). The way the workflow is triggered (the branch, or how the reusable workflow is called) or the value of a condition is wrong | Compare the values of `claims_set` with the conditions. If the conditions are correct, ask the workflow user to request from a workflow that meets them. If the conditions are wrong, fix them |
| `...: policy[<K>] matches the repository id but not the repository full name` | The `repository_id` of the allowed caller matches, and its `repository` does not. The allowed caller's repository was renamed, the name of the allowed owner changed, or the full name in the list was written incorrectly (including a difference in letter case) | Change the `repository` of the allowed caller to the value of `claims_set.repository` |
| `...: policy[<K>] matches the repository full name but not the repository id` | The `repository` of the allowed caller matches, and its `repository_id` does not. The allowed caller's repository was deleted and re-created, or the ID in the list was written incorrectly | Check that the caller repository is one you may allow, and change the `repository_id` of the allowed caller to the value of `claims_set.repository_id` |
| `...: no allowed caller matches the repository id or the repository full name` | No allowed caller matches on `repository_id` and `repository` | Decide whether to allow it. To allow it, add to the list of protected repositories an allowed caller whose conditions name the caller repository |

After you fix the list, check the diff with `make tf-plan` and then apply it.

When a repository policy denied the request, the words that follow start with `repositories[<I>]: `.
`reason` shows neither the content of the repository policy, nor the position of the allowed caller, nor the line.
The operator tells the administrator of the `<I>`th repository in `request.repositories` that repository, the caller repository (`claims_set.repository`), its repository ID (`claims_set.repository_id`), and the values of the claims the conditions involve (such as `claims_set.ref`), and asks them to check the file against [Repository Policy](repository-policy.md).

| Words after `authorization denied: ` | Cause | Fix |
|---|---|---|
| `repositories count exceeds the limit under repository policy enforcement` | The request names 11 or more repositories | Ask the workflow user to split the request into requests of 10 or fewer |
| `repositories[<I>]: repository policy is not found` | There is no repository policy. This includes a file placed under another name, such as `gates.yml` | Ask the repository administrator to place it at `gates.yaml` in the root of the repository on the default branch |
| `repositories[<I>]: repository policy is not a file` | The path is a directory, or a symbolic link to a target that does not exist | Ask the repository administrator to place it again as a file |
| `repositories[<I>]: repository policy is too large` | The repository policy exceeds 64 KiB | Ask the repository administrator to reduce the allowed callers |
| `repositories[<I>]: repository policy is invalid` | The format or the content is wrong. Where the error is is not recorded | Ask the repository administrator to fix the file against Repository Policy |
| `repositories[<I>]: repository policy lists no allowed callers` | The file has `policy: []` and allows no request | Ask the repository administrator to decide whether to allow the request |
| `repositories[<I>]: repository policy has allowed callers matching all claim conditions, but permissions are not within the union of their permission limits` | Some allowed callers have all their claim conditions met, but the request names a permission name or level that the union of their permission limits does not allow | Ask the workflow user to fix the request, or ask the repository administrator to decide whether to widen the permission limit |
| `repositories[<I>]: repository policy has an allowed caller matching the repository id and full name, but none matching all claim conditions` | An allowed caller matches on `repository_id` and `repository`, but no allowed caller has all its claim conditions met (a condition such as `ref` does not match). The way the workflow is triggered (the branch, or how the reusable workflow is called) or the value of a condition is wrong | Ask the repository administrator to compare the values of `claims_set` with the conditions. If the conditions are correct, ask the workflow user to request from a workflow that meets them |
| `repositories[<I>]: repository policy has an allowed caller matching the repository id but not the repository full name` | The `repository_id` of the allowed caller matches, and its `repository` does not. The caller repository was renamed, the name of the allowed owner changed, or the full name was written incorrectly (including a difference in letter case) | Ask the repository administrator to change `repository` to the value of `claims_set.repository` |
| `repositories[<I>]: repository policy has an allowed caller matching the repository full name but not the repository id` | The `repository` of the allowed caller matches, and its `repository_id` does not. The caller repository was deleted and re-created, or the ID was written incorrectly | Ask the repository administrator to check whether the repository of `claims_set.repository_id` may be allowed, and if so, to change `repository_id` to that value |
| `repositories[<I>]: repository policy has no allowed caller matching the repository id or the repository full name` | No allowed caller matches on `repository_id` and `repository` | Ask the repository administrator to decide whether to allow the request |

If, after you update GATES, every request for a repository that has a repository policy is denied with `repository policy is invalid`, the format changed in the new release and `gates.yaml` is still in the old format.
Ask the administrator of each repository to rewrite the file according to the Upgrade notes in the release notes.

### 2.2 Protected Repository Mismatch

When the `reason` of `issuance_verification_failed` contains `protected repositories[<J>]`, the pair of name and repository ID of the repository on GitHub does not match the list of protected repositories.
GitHub issued a token once, and GATES tried to revoke it without returning it.
Requests for that protected repository keep failing until you fix the list.

| Words in `reason` | Cause | Fix |
|---|---|---|
| `protected repositories[<J>] matches the repository id but not the repository name` | The protected repository was renamed, or the `name` in the list was written incorrectly | Change `name` to the current name |
| `protected repositories[<J>] matches the repository name but not the repository id` | The protected repository was deleted and re-created under the same name, or the `id` in the list was written incorrectly | To keep it protected, change `id` to the current repository ID. Otherwise, remove it from the list |

The requested repositories are in `request.repositories`.
Use the full name to look up the current repository ID and name.

```bash
gh api repos/<owner name>/<repository name> --jq '[.id, .name] | @tsv'
```

After you fix the list, check the diff with `make tf-plan` and then apply it.

## 3. Failures without a request_id

In these failures, the request did not reach GATES, or GATES could not write a response.

### 3.1 AssumeRoleWithWebIdentity failed

The action could not assume the IAM role.
In addition to the causes listed in Troubleshooting, check the following.

- The AWS account has an IAM OIDC provider, and its client IDs include `sts.amazonaws.com`
- `allowed_owner_id` and `allowed_owner_name` match the values of the allowed owner. If the allowed owner was renamed, set `allowed_owner_name` to the new name and apply again

Look up the records of role assumption in CloudTrail around the time of the failure.
Set `--region` to the region of the workflow's `aws-region`.

```bash
aws cloudtrail lookup-events --region <region> \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AssumeRoleWithWebIdentity \
  --start-time <start> --end-time <end> \
  --query 'Events[].CloudTrailEvent' --output json \
  | jq -r '.[] | fromjson | [.eventTime, (.errorCode // "success"), .userIdentity.userName] | @tsv'
```

`userIdentity.userName` is the `sub` of the OIDC JWT.

- No `@` and owner ID after `repo:`: The OIDC JWT of the repository is in the names-only format. Switch the format in the repository or organization settings
- The owner is not the allowed owner: The call came from a repository outside the allowed owner
- No record: `role-arn` points to another account, or `aws-region` is wrong

### 3.2 the Lambda Invoke failed

AWS Lambda did not pass the request to the function.
Nothing is left in the function log or in the default CloudTrail records, so tell the causes apart by the AWS error code in the annotation.

| AWS error code | Cause | Fix |
|---|---|---|
| `AccessDeniedException` | `function-name` or `aws-region` is wrong. A function that does not exist also results in this code | Ask the workflow user to check that they pass the registered Variables |
| `TooManyRequestsException` | The concurrency limit was exceeded | Check the reserved concurrency with `aws lambda get-function-concurrency --function-name gates`. If it is `0`, check that issuance was not stopped on purpose in response to abuse, and then review `lambda_reserved_concurrency` and apply it |

### 3.3 the Lambda function returned FunctionError

The function ran, but ended without being able to write a response.
Tell the causes apart by `errorType` in the annotation.

| `errorType` | Cause | Fix |
|---|---|---|
| `Runtime.ExitError` | Initialization of the function failed. It happens when an environment variable in the function configuration is missing or has an invalid value (the issuable permissions in `issuable_permissions` include a pair GATES cannot issue, `protected_repositories` has an error that passes `make tf-plan`, and so on) | The `initialization failed` line in the log shows the name of the setting and the condition it did not meet. How to read errors in the issuable permissions and the list of protected repositories is described below. Check the diff with `make tf-plan` and then apply again |
| `Sandbox.Timedout` | The function timed out | The `REPORT` line in the log shows `Status: timeout`. If the timeout has changed from the Terraform value (75 seconds), apply again |

Search the log by time.
`<start>` and `<end>` are UNIX times in milliseconds.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --start-time <start> --end-time <end> \
  --query 'events[].message' --output text
```

For an error in the issuable permissions, the `error` of the `initialization failed` line has the following form.

```text
invalid config: GATES_ISSUABLE_PERMISSIONS: invalid issuable permissions: entries[1] is not in allowed permissions; entries[2] is not in allowed permissions
```

`entries[N]` is the zero-based position in the `issuable_permissions` list in `terraform.tfvars`.
The log does not show the values, so find the element of the list by its position.
However many pairs are wrong, they are listed on one line, separated by `; `.
`is not in allowed permissions` means that the pair is not in Requestable Permissions in the Action Reference (a permission that is not a Repository permission, such as `members:read`, a level such as `contents:admin`, or a misspelling).
Remove or fix the pair, and apply again.

For an error in the list of protected repositories, `error` has the following form.

```text
invalid config: GATES_PROTECTED_REPOSITORIES: invalid protected repositories: repositories[0].policy[0].permissions: invalid permission limit: entries[1] is not in allowed permissions
```

The position of an error is shown as the path of an element, such as `repositories[0].policy[0].permissions`, or as a line, such as `line 5:`.
The line is the one-based line within the heredoc of `protected_repositories`.
`entries[N]` of `permissions` and `claims` is the zero-based position of the pair in the order written.
Character errors (invalid UTF-8, or invisible characters such as a BOM) are shown without a position.
The log does not show repository IDs, names, or permission values.
However many errors there are, they are listed on one line, separated by `; `, and if the issuable permissions also have errors, the errors are separated by a line break for each environment variable.

| Words | Error |
|---|---|
| `is not in allowed permissions` | A permission limit has a pair that is not in Requestable Permissions in the Action Reference |
| `is a duplicate key` | The same key appears twice within one group (the top level, one protected repository, one `repository`, one allowed caller, one `claims`, or one `permissions`) |
| `must not have an anchor`, `must not be an alias`, `must not have a merge key`, `must not have an explicit tag`, `must not have a directive` | There is an anchor, an alias, a merge key, a tag, or a line such as `%TAG` |
| `must be a string` | An unquoted name reads as something other than a string (`123`, `true`, and so on). Put the name in quotes |
| `entries[N] has a value that is not a string` | A level in a permission limit or a value of a claim condition reads as something other than a string (`contents: true`, `run_attempt: 1`, and so on). Change a permission to a level in Requestable Permissions, and put a claim value in quotes |
| `has a key that is not a string` | A key of `claims` reads as something other than a string (`1:`, `true:`, and so on). Put the key in quotes, or change it to the name of a claim |
| `is a duplicate allowed caller` | The `policy` of one protected repository has two allowed callers with exactly the same `claims`. To add permissions, put them together in the `permissions` of one allowed caller |
| `must be valid UTF-8`, `must not contain a byte order mark`, `must not contain NEL, LS, or PS` | There are characters that are not valid UTF-8, or invisible characters. Retype the list of protected repositories in UTF-8 |
| `GATES_PROTECTED_REPOSITORIES: is not set` | The function configuration has no list. The function configuration may have been changed outside Terraform |

### 3.4 Other Annotations

An annotation that starts with `the Lambda response` or `the success response has no usable` means that the action could not read the response from GATES.
Check that the action is referenced at a commit of the same release as the deployed GATES.

The following annotations show a failure in the runner environment or an unexpected failure of the action, and AWS holds no clue to them.

- **Runner environment**: `ACTIONS_ID_TOKEN_REQUEST_URL is not set`, `GITHUB_OUTPUT is not set`, `GITHUB_STATE is not set`, `invalid ACTIONS_ID_TOKEN_REQUEST_URL`, `could not write to GITHUB_STATE`, `could not write to GITHUB_OUTPUT`
- **Unexpected failure of the action**: `the Lambda Invoke returned StatusCode`, `the child process could not be started`, `the child process terminated unexpectedly`, `an unexpected failure occurred`

Give the full text of the annotation and the URL of the workflow run to the administrator of the runner or to the GATES developers.

## 4. References

- [Troubleshooting](troubleshooting.md): Failures that workflow users can fix themselves, and how to report a failure to the operator
- [Action Reference](action-reference.md): The format and validation of the action's inputs, and the requestable permissions
