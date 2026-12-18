# Action Reference

A reference for workflow users and operators on the inputs of the action, the requestable permissions, the outputs, and when the token is revoked.

## 1. Inputs

All inputs are required.

| Input | Meaning |
|---|---|
| `repositories` | The repositories the token operates on. A comma-separated list of `owner/repo` |
| `permissions` | The permissions of the token. A comma-separated list of `permission:level` (for example, `contents:read,pull_requests:write`). The accepted pairs are listed in Requestable Permissions |
| `role-arn` | ARN of the IAM role to assume |
| `function-name` | Name of the GATES Lambda function |
| `aws-region` | AWS region of the GATES Lambda function |
| `audience` | Audience of the OIDC JWT sent to GATES |

### 1.1 List Syntax

Whitespace around each element of `repositories` and `permissions` is removed, and letter case is sent to GATES as written.
The following lists fail with an `invalid inputs` annotation before anything is sent to GATES.

- An element is empty
- An element of `repositories` is not in the `owner/repo` form
- An element of `permissions` is not in the `permission:level` form
- The same repository (compared case-insensitively) or the same permission name appears two or more times
- The list is not valid UTF-8

### 1.2 Conditions for Issuance

GATES issues a token only when every element meets the following conditions.
**If any element fails a condition, the whole request fails, and no token is returned for the allowed elements alone.**

- **`repositories`**: Each repository belongs to the allowed owner and is in the installation scope. Up to 10 repositories
- **`permissions`**: Each pair is one of the Requestable Permissions, is granted to the GitHub App, and is allowed by the issuable permissions. The token is issued at the requested level
- **Repository policy**: Every requested repository has a repository policy, the requesting job meets the claim conditions of at least one allowed caller (the repository that holds the workflow, the branch, the reusable workflow, and so on), and every requested permission is within the permission limit of one of the matched allowed callers. The same applies when the workflow requests its own repository. Ask the administrator of the requested repository about the claim conditions and the permission limits
- **When a protected repository is included**: The same conditions also hold for the allowed callers of that protected repository in the list of protected repositories. Ask the operator whether a repository is protected, and about the claim conditions and the permission limits

## 2. Requestable Permissions

The requestable permissions are the following pairs of permission name and level, which correspond to the Repository permissions of a GitHub App.
Organization permissions (such as `members`) and Account permissions (such as `emails`) cannot be requested, even when they are granted to the GitHub App.

| Levels | Permission names |
|---|---|
| `read`, `write` | `actions`, `actions_variables`, `administration`, `agent_secrets`, `agent_tasks`, `agent_variables`, `artifact_metadata`, `attestations`, `checks`, `code_quality`, `codespaces`, `codespaces_lifecycle_admin`, `codespaces_secrets`, `contents`, `copilot_agent_settings`, `dependabot_secrets`, `deployments`, `discussions`, `environments`, `installation_repositories`, `issues`, `license_compliance_alerts`, `merge_queues`, `packages`, `pages`, `pull_requests`, `repo_secret_scanning_dismissal_requests`, `repository_advisories`, `repository_creation`, `repository_custom_properties`, `repository_hooks`, `secret_scanning_alerts`, `secret_scanning_bypass_requests`, `secrets`, `security_events`, `single_file`, `statuses`, `vulnerability_alerts`, `workflows` |
| `read`, `write`, `admin` | `repository_projects` |
| `read` | `codespaces_metadata`, `metadata`, `repository_license_policy` |

- **Write permission names as they appear in the table**: Write `contents`, `pull_requests`, and `statuses`, not the display names on the GitHub App settings page (`Contents`, `Pull requests`, `Commit statuses`, and so on). A display name and its permission name do not always match, as with `Commit statuses` and `statuses`
- **Keep the level at or below the granted level**: GitHub rejects `write` for a permission granted to the GitHub App as `Read-only`
- **The files of `single_file` cannot be chosen**: The paths of the files that can be read or written are set in the GitHub App settings and cannot be specified in a request
- **`metadata` does not need to be listed**: GitHub may add `metadata:read`. When you request it explicitly, the issuable permissions must allow it, as with any other permission

## 3. Outputs

| Output | Meaning |
|---|---|
| `token` | The token. It is masked in logs |
| `expires-at` | Expiration time of the token (RFC 3339). One hour after issuance |
| `repositories` | The repositories the token can operate on. A comma-separated list of `owner/repo` |
| `permissions` | The permissions of the token. A comma-separated list of `permission:level`. In addition to the requested permissions, it may include `metadata:read`, which GitHub adds |

## 4. Token Revocation

When the job ends, the runner runs the `Post <step name>` step, and the action tries to revoke the token.
It also tries when a later step fails or the job is canceled.
When the action ends in a failure or a cancellation after it has received the token, it tries to revoke the token on the spot.
If revocation fails, the action only writes a `::warning::` annotation and does not fail the job.

## 5. References

- [GitHub — Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
