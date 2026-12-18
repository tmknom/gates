# Troubleshooting

A reference for workflow users to look up the cause and the fix from the annotation when the action fails.
Report failures you cannot fix yourself to the operator.

When the action fails, an `::error::` annotation appears in the job log and on the workflow run page.
The opening words of the annotation show the stage that failed.

## 1. Failures the Workflow User Can Fix

| Annotation | Cause | Fix |
|---|---|---|
| Starts with `ACTIONS_ID_TOKEN_REQUEST_TOKEN is not set` | The job does not have `id-token: write`. When a job declares `permissions`, the `permissions` of the workflow are not used | Add `id-token: write` to the `permissions` of the job that runs the action |
| Starts with `input <input name> is empty` | The input is empty. The Secret or Variable it refers to does not exist or cannot be read | Check the spelling of the input name and of the Secret and Variable names. If they are correct, ask the operator to check that the values are registered |
| Starts with `invalid inputs` | The format of `repositories` or `permissions` is wrong | Fix it according to the element and the reason shown on the next line of the annotation |
| Starts with `could not get the OIDC JWT for GATES` and contains `HTTP status 400` | `audience` is a value GitHub does not accept | Pass the Variable the operator registered as `audience` |
| Starts with `could not get the OIDC JWT for` and does not contain `HTTP status 400` | A temporary GitHub failure, or the runner cannot reach the endpoint that issues the OIDC JWT | Rerun the job. On a self-hosted runner, check that the network access is allowed |
| Starts with `AssumeRoleWithWebIdentity failed` | `role-arn` is wrong, the repository that holds the workflow does not belong to the allowed owner, or the OIDC JWT of the repository is not in the format that includes immutable IDs | Check that `role-arn` has the form `arn:aws:iam::${{ secrets.GATES_AWS_ACCOUNT_ID }}:role/${{ vars.GATES_ROLE_NAME }}`. If it is correct, go on to §2 |
| Starts with `AssumeRoleWithWebIdentity failed` and occurs only in Dependabot workflows | Dependabot workflows cannot read GitHub Actions Secrets | Ask the operator to register the value as a Dependabot Secret |
| Starts with `the Lambda Invoke failed` and contains `AccessDeniedException` | `function-name` or `aws-region` is wrong | Pass the Variables the operator registered |
| Contains `error code "invalid_request"` | The request is malformed (characters not allowed in names, more than 500 `repositories`, an uppercase permission name, and so on) | Write `repositories` in the `owner/repo` form. Write `permissions` as lowercase `permission:level`, such as `contents:read` |
| Contains `error code "invalid_id_token"` | `audience` does not match the GATES settings | Pass the Variable the operator registered. If you already do, go on to §2 |
| Contains `error code "authorization_denied"` | At least one of the requested repositories or permissions is not allowed. If even one is not allowed, the whole request fails | Check in the order given in When the Request Is Denied |
| Contains `error code "github_issuance_rejected"` | You requested a repository that is not in the installation scope or does not exist. Or you requested a permission that is not granted to the GitHub App, or a level higher than the granted level | Check the spelling of the repository. If it is correct, ask for the repository to be added to the installation scope, or remove it from the request. Change the permissions to the permissions and levels the operator told you are available. If both are correct, go on to §2 |
| A token placed in the job `outputs` comes out empty | GitHub does not pass masked values out of a job | Add a step for the action to each job that needs a token |
| An API called with the token returns `403` | The token lacks a permission the operation needs (a permission you did not request, or a write with a permission you requested as `read`). Or it is a write to a public repository outside the installation scope | If a permission is missing, the `X-Accepted-GitHub-Permissions` response header shows the required permissions in the form `permission=level` (only one of the alternatives separated by `;` needs to be met, and all the permissions joined by `,` within an alternative are required). Rewrite it as `permission:level` and add it to `permissions`. If it is not among the available permissions the operator told you about, consult the operator. If the repository is outside the installation scope, ask for it to be added to the installation scope |
| `git push` is rejected with `refusing to allow a GitHub App to create or update workflow` | A push that changes files under `.github/workflows/` does not have `workflows:write` | If `workflows:write` is among the available permissions, add it. If not, do not change workflow files |
| An API called with the token returns `404` | It is a private repository you did not include in the request (including one outside the installation scope). Or the feature is disabled in the repository settings (when the Pull requests feature is disabled, the Pull Request APIs return `404` even with the `pull_requests` permission) | If the repository is in the installation scope, add it to `repositories`. If it is not, ask for it to be added to the installation scope, and add it to `repositories` once it is. If the feature is disabled, ask the repository administrator to enable it |

### 1.1 When the Request Is Denied

An annotation with `error code "authorization_denied"` does not tell you which repository or what part of the request was not allowed.
Check in the following order.

1. If `repositories` has 11 or more entries, split the request into requests of 10 or fewer
2. If you request more than one repository, request them one at a time to find the repository that is denied
3. Ask the administrator of the denied repository to check that its repository policy has an allowed caller that meets all of the following
    - Its claim conditions name the repository that holds the workflow
    - The way the workflow is triggered meets its other claim conditions (the branch, the reusable workflow, and so on)
    - Its permission limit allows the requested permissions
4. Check that the request contains only repositories of the allowed owner and permissions the operator told you are available. Permission names and levels that are not in Requestable Permissions in the [Action Reference](action-reference.md) (such as `members` of the Organization permissions) cannot be requested
5. If you request a protected repository, ask the operator to check that an allowed caller in the list of protected repositories meets the same three points

If the request is still denied, give the `request_id` in the annotation to the operator.
The operator can find the reason for the denial from the `request_id`.

## 2. Reporting a Failure to the Operator

Report to the operator any failure that §1 does not cover, and any failure that the fixes in §1 do not resolve.
However, a failure whose annotation `message` ends with `Retry later.` is a temporary failure, so rerun the job first.
`the job was canceled` only means that the job was canceled.

Give the operator the following.
The annotation contains no token and no credentials, so you can pass it on as it is.

- The full text of the annotation
- The `request_id`, if the annotation has one
- The URL of the workflow run, and which attempt it was
- The time of the failure (the time of the `Invoking the Lambda function at` line in the log, or the time of the annotation if there is no such line)

## 3. Revocation Warning

A `::warning::` that starts with `revocation failed:` means that the token could not be revoked when the job ended.
The job does not fail, and the token stops working once it expires (one hour after issuance).
A token left behind can operate only on the requested repositories, within the requested permissions.
If you requested write permissions, it can write until it expires.

On a self-hosted runner, check that network access to `api.github.com` is allowed.
If the warning keeps appearing on a GitHub-hosted runner, give the full text of the annotation and the URL of the workflow run to the operator.

If the same step also has an `::error::` annotation, look that one up first.

## 4. References

- [Action Reference](action-reference.md): The format and validation of the action's inputs, and the requestable permissions
