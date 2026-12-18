# Without Repository Policy Enforcement

For people who decide whether to adopt GATES and for operators, this document describes what changes in a deployment that does not enforce repository policies, what the operator does instead, and how to switch enforcement on and back.

The other documents of the user guide assume a deployment that enforces repository policies.
The operator decides enforcement for each deployment with the Terraform variable `repository_policy_enforcement`.
Choose a deployment without enforcement only when every repository in the installation scope may be operated on by any workflow of the allowed owner.

## 1. What Changes

**In a deployment without enforcement, any workflow of the allowed owner can operate on a repository that is in the installation scope and is not a protected repository, with the permissions that are granted to the GitHub App and allowed by the issuable permissions.**
This is because, for requests to those repositories, GATES distinguishes callers only by the allowed owner.
If the permissions include write levels, any workflow can change these repositories, and the changes remain after the token expires.
If you grant permissions such as `contents:write` and `workflows:write`, workflows of the allowed owner can also use, through the workflows of these repositories, the Secrets of those repositories and the cloud permissions that trust them.

| | Deployment with enforcement | Deployment without enforcement |
|---|---|---|
| Request to a repository that is not protected | Passes only when the repository policy of that repository allows it | Passes from any workflow of the allowed owner |
| Repository just added to the installation scope | No workflow can request it until a repository policy is placed | Any workflow can request it from the moment it is added |
| Request to a protected repository | Passes only when both the list of protected repositories and the repository policy allow it | Passes only when the list of protected repositories allows it |
| Repository policy (`gates.yaml`) | Read on every request | Not read. It has no effect even if it exists |
| Role of the repository administrator | Decides the allowed callers and permission limits of their own repository | None. The operator decides with the list of protected repositories |
| `Single file` permission of the GitHub App | Required | Not required |
| Number of repositories in one request | Up to 10 | No limit of 10 |

## 2. What the Operator Does Instead

In a deployment without enforcement, the only means to limit who can request what are the installation scope, the GitHub App permissions and the issuable permissions, and the list of protected repositories.

- **Put in the installation scope only repositories that any workflow of the allowed owner may operate on**: Select them with `Only select repositories`. With read permissions only, the criterion is whether private code and secrets committed by mistake may be read. If write permissions are granted, the criterion also includes whether the content and settings may be changed or deleted
- **Protect a repository you want to guard before adding it to the installation scope**: Any workflow can request a repository that is not in the list of protected repositories from the moment it is added to the installation scope. First add it to the list and apply the change, following [Protected Repositories](protected-repositories.md)
- **Guard the allowed callers' repositories too**: If an allowed caller's repository is in the installation scope and is not protected, any workflow of the allowed owner can change the workflows of that repository with a `contents:write` and `workflows:write` token, and obtain a token for the protected repository with a request that matches the allowed caller. If the GitHub App permissions and the issuable permissions include write levels, protect the allowed callers' repositories too, or remove them from the installation scope
- **Limit the GitHub App permissions and the issuable permissions to those that may be given to every workflow**: The issuable permissions allow the same permissions to every caller, so every workflow of the allowed owner can request an added permission for repositories that are not protected

The deployment procedure changes in the following points.

- Set `repository_policy_enforcement` to `false` in `terraform.tfvars`
- Do not grant the `Single file` permission to the GitHub App
- Write the repositories you want to guard in the list of protected repositories and apply it before importing the key material. GATES issues no token until the key material is imported, so no token is issued in the meantime even if the GitHub App is installed before the list is applied
- Do not place a repository policy when checking the first issuance

## 3. Switching to Enforcement

**At the moment of the switch, all issuance to repositories without a repository policy stops.**
There is no trial stage that only records without denying, so place the repository policies first, then switch.

1. Show [Repository Policy](repository-policy.md) to the administrators of the repositories in the installation scope, and tell them when the switch will happen. Protected repositories need a repository policy too
2. In `Permissions & events` on the settings page of the GitHub App, set `Single file` under Repository permissions to `Read-only`, enter only `gates.yaml` as the path, and click `Save changes`
3. Approve `Single file` from `Review request` on the settings page of the installation. If you switch without approving it, every request that passes authorization fails with `github_issuance_rejected`
4. Ask the administrator of each repository to place a repository policy on the default branch. To check that it is in place, confirm for each repository that the following command prints `file`

    ```bash
    gh api repos/<owner name>/<repository name>/contents/gates.yaml --jq .type
    ```

5. With the query in "Requests for More than 10 Repositories" of [Audit Records](audit-records.md), check whether any workflow requests 11 or more repositories at once. If one does, ask the workflow user to split the request into requests of 10 repositories or fewer. After the switch, GATES reads one repository policy for each requested repository, so the consumption of the installation's GitHub API rate limit increases. Also check whether any workflow requests many repositories frequently
6. Set `repository_policy_enforcement` to `true` in `terraform.tfvars`
7. Confirm that `make tf-plan` shows only the change of the environment variable `GATES_REPOSITORY_POLICY_ENFORCEMENT` of `aws_lambda_function.gates` from `"false"` to `"true"`, and apply it with `make tf-apply`
8. Run a workflow that requests a repository with a repository policy in place, and confirm that issuance succeeds

After the switch, a change to a repository policy is also a change to the authorization boundary.
Those who change it are the people who can write to the default branch and the workflows that received a `contents:write` or `administration:write` token, and the change goes through neither the operator's review nor a Plan.
For a repository that needs a limit the repository policy must not exceed, make it a protected repository and decide the limit in the list of protected repositories.

## 4. Switching Back

**After you return to a deployment without enforcement, any workflow of the allowed owner can again request repositories that are not protected.**

1. Reduce the installation scope to protected repositories and repositories that any workflow of the allowed owner may operate on
2. Set `repository_policy_enforcement` to `false` in `terraform.tfvars`
3. Confirm that `make tf-plan` shows only the change of the environment variable `GATES_REPOSITORY_POLICY_ENFORCEMENT` of `aws_lambda_function.gates` from `"true"` to `"false"`, and apply it with `make tf-apply`
4. If you keep using the deployment without enforcement, remove the `Single file` permission from the GitHub App

## 5. References

- [Repository Policy](repository-policy.md): How to write the repository policy that the repository administrator places
- [Protected Repositories](protected-repositories.md): The format of the list of protected repositories and how to change it
