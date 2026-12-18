# Operations

This document shows operators the procedures for the tasks that come after deployment.

| Task | When to do it |
|---|---|
| Change the installation scope, the GitHub App permissions, and the issuable permissions | When the repositories you want operated on, or the permissions workflows need, change |
| Change the list of protected repositories | When the repositories that need a restriction that rewriting the repository policy cannot exceed, or the workflows that request them, change. When a protected repository or an allowed caller repository is renamed |
| Review audit records | Regularly. When investigating a failure or suspected abuse |
| Change values in `terraform.tfvars` | When changing the audience, the concurrency, or the retention period. When the allowed owner is renamed |
| Update GATES to a new release | When a new release is published |
| Rotate the key | At the scheduled rotation time. When a key leak is suspected |
| Stop issuance or signing | When abuse is suspected |

Run Terraform operations from the root of the GATES repository where you keep `terraform/local/`, with the same tools and temporary AWS credentials you used for the deployment.

## 1. Managing the Installation Scope and Permissions

### 1.1 Adding and Removing Repositories

The administrator of the GitHub App and the owner changes the installation scope on GitHub.
The GATES settings do not change.

1. Open the settings page of the installation. For a user account, go to `Settings` → `Applications` → `Installed GitHub Apps`. For an organization, go to the organization's `Settings` → `GitHub Apps`. Then click `Configure` for the GitHub App
2. Check that `Repository access` is `Only select repositories`
3. Add or remove repositories under `Select repositories`
4. Click `Save`

No workflow can request an added repository until its administrator places a repository policy in it.
Tell the administrator of that repository that you added it, and ask them to place a repository policy by following [Repository Policy](repository-policy.md).

The change takes effect on issuance in about one minute.

**A workflow that requests a removed repository fails as a whole request, even when it requests other repositories together with it.**
Before removing a repository, find the workflows that request it with the "Requests for a Repository" query in [Audit Records](audit-records.md), and ask the workflow users to fix them.

The installation scope is the repositories the token operates on, which is separate from the repositories that call GATES.
To let workflows of a new repository call GATES, register the connection information in that repository.

### 1.2 Changing the Permissions

**Changing the GitHub App permissions and the issuable permissions changes the authorization boundary: it changes the permissions that any repository's repository policy can allow.**
Once a repository administrator allows an added permission in a repository policy, it reaches workflows without the operator's review.
Before the change, decide whether that permission may be handed out at the discretion of repository administrators.

To widen the permissions, change both the GitHub App permissions and the issuable permissions.
With only one of them changed, the added permission is not issued.

1. In `Permissions & events` on the settings page of the GitHub App, add the permission to the Repository permissions and click `Save changes`
2. Approve the added permission from `Review request` in `Permission updates requested. Review request.`, which appears on the settings page of the installation. Until it is approved, the added permission is not granted to the installation
3. Add the same permission to `issuable_permissions` in `terraform.tfvars` and apply. The plan shows only a change to the environment variable `GATES_ISSUABLE_PERMISSIONS` of `aws_lambda_function.gates`
4. Tell the workflow users which permission is now available. The permission must also be in the permission limit of the repository policy of each repository they request

The administrator of the GitHub App and the owner approves the request.
Do not approve a `Permission updates requested.` that you do not recognize.

To narrow the permissions, first find the workflows that request the permission with the "Requests for a Permission" query in Audit Records, and ask the workflow users to remove it from their requests.
When you lower a level, such as from `contents:write` to `contents:read`, look only for requests for `write`.
If you narrow the permissions before they remove it, those workflows' requests fail as a whole.
Then remove the permission from the issuable permissions and apply, and also remove it from the GitHub App permissions.
Removing it only from the issuable permissions does not narrow the permissions obtainable by signing that does not go through GATES.

**Narrowing the issuable permissions does not revoke tokens already issued.**
A token already issued works with the permissions it was issued with until it expires (one hour after issuance).
When you narrow the permissions to stop abuse, also consider the measures in [Stopping GATES](stop-issuance.md).

### 1.3 Changing the Protected Repositories

To change the list of protected repositories, or to fix it after a protected repository or an allowed caller repository is renamed, follow the procedures in [Protected Repositories](protected-repositories.md).

## 2. Reviewing Audit Records

Check the following regularly.
The queries are in Audit Records.

- **Failed requests**: Whether the same error code keeps occurring
- **Workflows that obtained write permissions**: Whether a workflow you do not recognize requests `write` or `admin`
- **Issuance to jobs triggered by `pull_request_target` and `workflow_run`**: Whether those jobs run untrusted code

## 3. Changing Settings

### 3.1 Applying a Change

After changing a value in `terraform/local/terraform.tfvars`, apply it in the following order.

1. Check that the tag of the currently deployed release is checked out. With the source of another release, the plan also shows a diff of the function code
2. Check that `make tf-plan` shows only the diff described in the sections below for the value you changed
3. Apply with `make tf-apply`, then run `make tf-plan` again and check that it shows `No changes`
4. Run a workflow that receives a token from GATES and check that issuance succeeds

```bash
make tf-plan
make tf-apply
make tf-plan
```

Change `kms_keys` and `active_kms_key` by following [Key Rotation](rotate-key.md).
Change `issuable_permissions` together with the GitHub App permissions by following "Changing the Permissions".
Change `protected_repositories` by following Protected Repositories.
Keep `repository_policy_enforcement` set to `true`. What changes when it is `false`, and how to switch it, are in [Without Repository Policy Enforcement](without-policy-enforcement.md).

### 3.2 Audience

After changing `gates_audience`, change the Variable `GATES_AUDIENCE` that workflows refer to, to the same value.
GATES accepts only one audience, so a workflow that runs between the apply and the change to the Variable fails with `error code "invalid_id_token"`.
Do both in succession at a time when no workflow runs.

The plan shows only a change to the environment variable `GATES_AUDIENCE` of `aws_lambda_function.gates`.

### 3.3 Reserved Concurrency and Log Retention

When you change `lambda_reserved_concurrency`, the plan shows only a change to `reserved_concurrent_executions` of `aws_lambda_function.gates`.

When you change `log_retention_in_days`, the plan shows only a change to `retention_in_days` of `aws_cloudwatch_log_group.lambda`.
**When you shorten the retention period, records older than the new period are deleted, and extending it later does not bring them back.**

### 3.4 Owner Name after a Rename

When the name of the allowed owner changes, set `allowed_owner_name` to the new name and apply again.
Until you apply again, the action fails with `AssumeRoleWithWebIdentity failed` and issuance stops.

The `repository` in the `claims` of an allowed caller (and `job_workflow_ref`, if written) contains the owner name, so also fix the list of protected repositories in the same apply, and ask the administrator of each repository to fix its repository policy.
Until they are fixed, requests that matched those allowed callers are denied.
If the old name remains in the `repositories` of a workflow, ask the workflow user to fix it.

The plan shows only changes to the trust policy of `aws_iam_role.github_actions` and to the environment variable `GATES_ALLOWED_OWNER_NAME` of `aws_lambda_function.gates`.
If you also fixed the list of protected repositories, a change to `GATES_PROTECTED_REPOSITORIES` is added.

### 3.5 Values Fixed at Deployment

`allowed_owner_id`, `allowed_owner_type`, and `github_app_client_id` are decided at deployment and do not change.
There is no procedure for changing the allowed owner or the GitHub App to a different one.

## 4. Updating GATES

### 4.1 Order of the Update

Keep the Lambda function and the action that workflows refer to on the same release.
Update the Lambda function first, and have the workflow users update the reference to the action afterward.
Until the two match, workflows may fail, so tell the workflow users in advance when the update will happen.

### 4.2 Before the Update

Read the changes of the target release on the releases page (`https://github.com/tmknom/gates/releases`).
You can also check for added Terraform variables with the following diff.
If a variable was added, add a value for it to `terraform/local/terraform.tfvars`.

```bash
git fetch --tags
git diff <current-version> <new-version> -- terraform/terraform.tfvars.example
```

Download the release assets of the target release and verify the checksum and the attestation by following [Release Verification](verify-release.md).
Do not update to a release that fails verification.

When updating across a release that changed the required variables or the format of the list of protected repositories and the repository policy, check "Upgrading across Format Changes" first.

### 4.3 Applying the New Release

Check out the tag of the target release and check the plan.

```bash
git switch --detach <new-version>
make tf-plan
```

For a release that did not change the Terraform definitions, the plan shows only a change to `source_code_hash` of `aws_lambda_function.gates`.
If a diff appears that is not in the changes of the release, do not apply.

If `make tf-plan` stops with `Instance cannot be destroyed`, the plan includes deleting or replacing a KMS key.
Look for the `# forces replacement` line of `aws_kms_external_key.signing` in the output and restore the value that caused it.
**Do not remove `prevent_destroy` and apply.** Deleting the KMS key also loses the imported key material.

If the plan has no problem, apply.

```bash
make tf-apply
make tf-plan
```

### 4.4 Checking the Updated Deployment

Check that the function code is the same as the release asset of the target release by following [Release Verification](verify-release.md).
Then change the action reference of a workflow that receives a token from GATES to the commit SHA of the target release's tag (`git rev-parse HEAD`), run it, and check that it succeeds.
Once it succeeds, tell the workflow users to update their action references to the same commit.

### 4.5 Returning to the Previous Release

If you find a problem after the update, check out the tag of the previous release and apply again with the same procedure as the update.
If the plan includes deleting or replacing a KMS key, do not apply.
When returning from a release that changes the format of the repository policy or the list of protected repositories, also return `protected_repositories` and each repository's `gates.yaml` to the format of the release you return to.
If workflow users have already updated their action references, ask them to return to the previous commit.

## 5. Rotating the Key

The procedure is in [Key Rotation](rotate-key.md).
Rotate the key in the following cases.

- **Scheduled rotation**: A GitHub App private key has no expiration. Choose the interval according to your organization's key management policy
- **A copy of the private key may remain**: When the private key file used for the import may have been left undeleted or copied into a backup or similar
- **A change of people with permissions over the key**: When someone who had permission to apply Terraform, rewrite the key policy, or import key material leaves that role. That person either held the private key locally or could create a grant that allows them to sign with the KMS key. A new KMS key has none of the earlier grants

Remove the AWS permissions of the person who left separately from the key rotation.

## 6. When Abuse Is Suspected

The procedures for stopping issuance or signing are in [Stopping GATES](stop-issuance.md).

## 7. Upgrading across Format Changes

Check this section before the update only when the release you update from falls under one of the following.

When updating from a release that does not have the list of protected repositories, check the following.

- **`protected_repositories` becomes required**: It has no default value, so `make tf-plan` stops until you write it in `terraform.tfvars`. If you have no protected repositories, write `repositories: []`. The format is in Protected Repositories. The plan shows the addition of the environment variable `GATES_PROTECTED_REPOSITORIES`, in addition to `source_code_hash` of `aws_lambda_function.gates`
- **A higher level in the issuable permissions now also allows requests for the lower levels**: With issuable permissions that include only `contents:write`, requests for `contents:read`, which were denied before, are now issued. For each permission name that includes only a higher level, check whether requests for the lower levels may be issued. Issuable permissions that list both `contents:read` and `contents:write` mean the same as those that list only `contents:write`

When updating from a release that does not have the repository policy, check the following.

- **`repository_policy_enforcement` becomes required**: It has no default value, so `make tf-plan` stops until you write it in `terraform.tfvars`. To keep the same behavior as before, write `false` and update, and after the update is finished, switch to `true` by following "Switching to Enforcement" in Without Repository Policy Enforcement. The plan shows the addition of the environment variable `GATES_REPOSITORY_POLICY_ENFORCEMENT` and a change of `timeout` from 45 to 75, in addition to `source_code_hash` of `aws_lambda_function.gates`

When updating from a release that writes allowed callers with `callers` and `repository_name`, check the following.

- **`protected_repositories` in the old format is not accepted**: `make tf-plan` stops. Split each entry into `repository` (`id` and `name`) and `policy`, and rewrite the allowed callers with `claims` (`repository_id` and `repository`, the full name including the owner name) and `permissions`. The format is in Protected Repositories
- **`gates.yaml` in the old format is treated as invalid**: Requests for a repository whose file has not been rewritten are denied for every caller. Write `version: v1alpha1` at the top, change `callers` to `policy`, and change the `repository_id` and `repository_name` of each allowed caller to `repository_id` and the full-name `repository` in `claims`. The format is in Repository Policy
- **Names are compared differently**: The name of an allowed caller repository changes from a case-insensitive comparison to an exact match of the full name. Copy the output of `gh api repos/<owner name>/<repository name> --jq .full_name`

Issuance to a repository stops from the time the `gates.yaml` in the new format enters its default branch until you apply the new release.
Proceeding in the following order shortens the time it is stopped.

1. Ask the administrators of the repositories in the installation scope to prepare a `gates.yaml` in the new format, and agree on when to put it into the default branch and when to apply
2. Rewrite `protected_repositories` in `terraform.tfvars` in the new format and take the plan in "Applying the New Release". The plan shows changes to `source_code_hash` and the environment variable `GATES_PROTECTED_REPOSITORIES`
3. Put each repository's `gates.yaml` into its default branch. From this point, requests for those repositories are denied
4. Take the plan again and apply. Requests after the apply are judged in the new format

## 8. References

- [Security Considerations](security-considerations.md): Which repositories may be added to the installation scope, and which permissions to avoid granting
- [Audit Records](audit-records.md): The keys of audit records and queries by purpose
- [GitHub — Reviewing and modifying installed GitHub Apps](https://docs.github.com/en/apps/using-github-apps/reviewing-and-modifying-installed-github-apps)
- [GitHub — Modifying a GitHub App registration](https://docs.github.com/en/apps/maintaining-github-apps/modifying-a-github-app-registration)
- [GitHub — Approving updated permissions for a GitHub App](https://docs.github.com/en/apps/using-github-apps/approving-updated-permissions-for-a-github-app)
- [AWS — Change log data retention in CloudWatch Logs](https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/Working-with-log-groups-and-streams.html)
