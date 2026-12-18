# Deployment

This document shows operators how to deploy GATES for the first time and check the first token issuance.
Follow it from top to bottom, and the workflows of the allowed owner can receive tokens with the action.
Tasks that only some environments need are in §10 at the end.

## 1. Prerequisites

### 1.1 Local Tools

| Tool | Used for |
|---|---|
| Git | Getting the GATES repository |
| `make` | Running the deployment and the key material import |
| Docker (including Docker Compose) | Running Terraform in a container. A local `terraform` is not used |
| Go | Building the Lambda deployment package |
| `zip`, `shasum` | Creating and checking the deployment package |
| AWS CLI, `jq`, `xxd`, OpenSSL 3 or later | Importing the key material and checking the result. The LibreSSL that ships with macOS does not work |
| GitHub CLI | Verifying the release asset and registering the connection information. Log in with `gh auth login` beforehand |

### 1.2 AWS Credentials

Set temporary AWS credentials (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`) as environment variables in your shell.
Commands such as `make tf-plan` do not run with a long-term access key that has no `AWS_SESSION_TOKEN`.
Set `AWS_REGION` to the region where you deploy GATES.

The principal of the temporary credentials needs the following permissions.

- Creating and changing IAM roles and policies, KMS keys and key policies, the Lambda function, and the CloudWatch Logs log group
- Importing key material into a KMS key
- Read access used for checks (`iam:GetOpenIDConnectProvider`, `kms:DescribeKey`, `lambda:GetFunction`, `logs:FilterLogEvents`)

### 1.3 IAM OIDC Provider

The AWS account needs an IAM OIDC provider that trusts the OIDC JWT of GitHub Actions.
The GATES Terraform does not create the provider, so check that it exists.

```bash
aws iam get-open-id-connect-provider \
  --open-id-connect-provider-arn arn:aws:iam::<AWS account ID>:oidc-provider/token.actions.githubusercontent.com \
  --query ClientIDList
```

If the output array contains `sts.amazonaws.com`, the requirement is met.
If the command fails with a `NoSuchEntity` error, create the provider in §10.1.

### 1.4 OIDC JWT of the Repositories

The OIDC JWT of a repository that calls GATES must have a `sub` in the format that contains immutable IDs (`repo:<owner name>@<Owner ID>/<repository name>@<Repository ID>:...`).
AWS denies calls from a repository that uses the names-only format.
New repositories use this format by default, but older repositories may use the names-only format.

Check each repository with the following command.

```bash
gh api repos/<owner name>/<repository name>/actions/oidc/customization/sub
```

If `use_immutable_subject` in the output is `false` and `sub_claim_prefix` has no `@`, the repository uses the names-only format.
In that case, switch it in §10.2.

## 2. Creating and Installing the GitHub App

### 2.1 Creating the GitHub App

If the allowed owner is a user account, open `Settings` → `Developer settings` → `GitHub Apps` → `New GitHub App`.
If it is an organization, create the app the same way from `Developer settings` in the organization's `Settings`.

| Field | Value |
|---|---|
| GitHub App name | A name that is unique across GitHub |
| Homepage URL | Any URL (the field is required) |
| Webhook | Clear the `Active` checkbox |
| Repository permissions | Select only the permissions the workflows of the allowed owner need, at the level they need. Set permissions that are only read to `Read-only`. Also add `Single file`, which GATES uses to read repository policies (see below) |
| Organization permissions | Select nothing |
| Account permissions | Select nothing |
| Enterprise permissions | Select nothing |
| Where can this GitHub App be installed? | `Only on this account` |

**Once the issuable permissions allow a permission granted to the GitHub App, the repository policy of any repository can allow it.**
The permissions you should avoid granting are listed in [Security Considerations](security-considerations.md).

For `Single file` under Repository permissions, enter the single path `gates.yaml` in the field that appears.
GATES reads repository policies with this permission, and if the path differs or other paths are also listed, it returns no token for any request.
**Set `Single file` to `Read-only`.** With `Read and write`, a `single_file:write` token could rewrite a repository policy.

Click `Create GitHub App`, and note the **Client ID** shown under `General` on the settings page.

### 2.2 Installing the GitHub App

From `Install App` on the settings page, click `Install` for the allowed owner.
A GitHub App installed on an owner is called an installation.
**Select `Only select repositories`, and add only the repositories you want GATES tokens to operate on.**
No workflow can request an added repository until its administrator places a repository policy in it.
After that, only requests that match an allowed caller of the repository policy are allowed.
Decide whether to add a repository by whether it may be operated on within what its repository policy allows.

## 3. Getting and Verifying the Source

Get the GATES repository and check out the tag of the release you deploy.
For `<version>`, use a tag of the form `vX.Y.Z`.
From here on, follow this document as it is at the tag you checked out.

```bash
git clone https://github.com/tmknom/gates.git
cd gates
git switch --detach <version>
```

Next, download the release asset of the same version (the zip of the Lambda function code published on GitHub Releases), and verify its checksum and attestation by following [Release Verification](verify-release.md).
An attestation is a signed record of which commit and which workflow built the release asset.
Keep the release asset, because you compare it with the deployed function code later.

Run the commands that follow from the root of this repository, in the same shell.

## 4. Setting terraform.tfvars

Initialize Terraform and copy the example file.
The initialization also creates `terraform/local/`, which holds `terraform.tfvars` and the Terraform state.

```bash
make -C terraform init
cp terraform/terraform.tfvars.example terraform/local/terraform.tfvars
```

Set the following values in `terraform/local/terraform.tfvars`.
If a value does not meet its conditions, `make tf-plan` stops and shows the variable name and the reason.

### 4.1 Allowed Owner

Set `allowed_owner_id`, `allowed_owner_name`, and `allowed_owner_type` to the immutable owner ID, name, and type of the allowed owner.
The following command prints them in this order.
Write `allowed_owner_id` as a string.

```bash
gh api users/<owner name> --jq '[.id, .login, .type] | @tsv'
```

```text
583231	octocat	User
```

### 4.2 GitHub App and Audience

Set `github_app_client_id` to the Client ID you noted when you created the GitHub App.

For `gates_audience`, choose a string that is dedicated to GATES and is not a URL (for example, `<owner name>-gates`).
This value becomes the audience (the value that shows who an OIDC JWT is intended for), and GATES accepts only OIDC JWTs whose audience is this value.
This prevents an OIDC JWT intended for another service from being used to call GATES.
`sts.amazonaws.com` and values that start with `https://github.com` are rejected.

### 4.3 KMS Keys

Start with a single KMS key named `key-1`, and make it the active key (the KMS key the GATES Lambda signs with).
Set the key spec to `RSA_2048` to match the key length of the private keys GitHub generates.

```hcl
kms_keys = {
  key-1 = "RSA_2048"
}
active_kms_key = "key-1"
```

### 4.4 Issuable Permissions

In `issuable_permissions`, list the permission names that workflows request, out of the Repository permissions granted to the GitHub App, each with the highest level requested, as `permission name:level`.
Write the permission names as they appear under Requestable Permissions in the [Action Reference](action-reference.md), not as the display names on the GitHub App settings page.

```hcl
issuable_permissions = [
  "contents:write",
  "pull_requests:read",
]
```

- **A higher level also allows requests for lower levels**: With `contents:write`, a request for `contents:read` also passes. The token is issued at the requested level. Write `read` for permissions used only for reading
- **Do not include permissions the GitHub App does not have**: If the GitHub App's permissions are widened later, they would be issued without a review of `terraform.tfvars`

**`make tf-plan` stops only on format errors.**
If you apply a list that includes a pair not listed under Requestable Permissions (such as `members:read`), the Lambda function fails to initialize and returns no token for any request.

### 4.5 Protected Repositories

In `protected_repositories`, write the list of protected repositories in YAML.
Start with no protected repositories, and leave the value as it is in the example file.
If you remove the variable, `make tf-plan` stops.

```hcl
protected_repositories = <<-EOT
  repositories: []
EOT
```

If a repository needs a restriction that even people who can rewrite its repository policy must not exceed, make it a protected repository by following [Protected Repositories](protected-repositories.md).
You can also add it after the deployment.

### 4.6 Repository Policy Enforcement

Set `repository_policy_enforcement` to `true`.
It has no default, and `make tf-plan` stops if it is missing.

```hcl
repository_policy_enforcement = true
```

With `true`, every requested repository must allow the request in its own repository policy.

**With `false`, any workflow of the allowed owner can request any repository that is not a protected repository.**
Before choosing `false`, check what changes and what the operator does instead in [Without Repository Policy Enforcement](without-policy-enforcement.md).

### 4.7 Other Variables

You can leave the following variables at their defaults.

- **`region`**: The default is `ap-northeast-1`. If you change it, also change the region in the list of destinations the Terraform container may connect to (`scripts/terraform/proxy/allow-aws.txt`)
- **`lambda_reserved_concurrency`**: The default is `-1` (no reservation)
- **`log_retention_in_days`**: The retention period of logs and audit records. The default is 7 days. Set it to a number of days that CloudWatch Logs accepts (such as 14, 30, 90, or 365) according to your audit policy

## 5. Plan and Apply

### 5.1 Applying

Run `make tf-plan`.
It builds the deployment package (`dist/lambda.zip`) and then creates the plan.

```bash
make tf-plan
```

Check the target AWS account and region in the output.
The plan shows only the creation of 12 resources.

```text
Plan: 12 to add, 0 to change, 0 to destroy.
```

If nothing is wrong, apply it, then run `make tf-plan` again and check that it shows `No changes`.
If `make tf-apply` fails, start again from `make tf-plan`.

```bash
make tf-apply
make tf-plan
```

### 5.2 Checking the Output

Show the Terraform outputs.
You use the values to register the connection information.

```bash
make -C terraform output
```

```text
github_actions_role_name = "gates-github-actions"
kms_key_arn = "arn:aws:kms:<region>:<AWS account ID>:key/<key ID>"
kms_key_arns = {
  "key-1" = "arn:aws:kms:<region>:<AWS account ID>:key/<key ID>"
}
lambda_function_name = "gates"
```

The KMS key is created without key material (the content of the GitHub App private key that is imported into the KMS key), so GATES cannot issue tokens until you import the key material.

### 5.3 Checking the Deployed Function Code

Check that the deployed function code is the same as the release asset you verified.
For `<path to the release asset>`, use the path of `gates-lambda-linux-arm64.zip`.
If the two outputs match, they are the same.

```bash
aws lambda get-function --function-name gates --query Configuration.CodeSha256 --output text
openssl dgst -sha256 -binary <path to the release asset> | openssl base64
```

If they do not match, do not import the key material, and find the cause with [Release Verification](verify-release.md).

### 5.4 Keeping terraform/local/

Keep `terraform/local/` and do not delete it.
If you lose the state, Terraform can no longer manage the resources it created, and you cannot make later changes or updates.

## 6. Importing the Key Material

On the GitHub App settings page, download a private key from `Credentials` → `Key pairs` → `New key`.
Run the following command right away to shorten the time the private key stays on your machine.

```bash
make kms-import-key-material KMS_KEY_NAME=key-1 GITHUB_PRIVATE_KEY_PATH=<path to the downloaded private key>
```

After the import, the command deletes the downloaded private key and shows the result.

```text
KMS key:     key-1 arn:aws:kms:...
Key state:   Enabled KEY_MATERIAL_DOES_NOT_EXPIRE
Fingerprint: SHA256:...
```

The import succeeded if `Key state` is `Enabled` and `Fingerprint` matches the fingerprint of the key shown under `Key pairs`.
Finally, check that `make tf-plan` shows `No changes`.

If the import stops because the key length differs from `key_spec`, see §10.6. If it stops for another reason, see [Key Material Import](import-key-material.md).

## 7. Registering the Connection Information

Register the connection information as GitHub Secrets and Variables.

| Name | Kind | Value |
|---|---|---|
| `GATES_AWS_ACCOUNT_ID` | Secret | The ID of the AWS account GATES was applied to (`aws sts get-caller-identity --query Account --output text`) |
| `GATES_ROLE_NAME` | Variable | `github_actions_role_name` in the outputs |
| `GATES_FUNCTION_NAME` | Variable | `lambda_function_name` in the outputs |
| `GATES_AWS_REGION` | Variable | `region` in `terraform.tfvars` |
| `GATES_AUDIENCE` | Variable | `gates_audience` in `terraform.tfvars` |

If the allowed owner is a user account, register them in each repository that calls GATES.
`gh secret set` prompts for the value, so the AWS account ID does not remain in the shell history.

```bash
gh secret set GATES_AWS_ACCOUNT_ID --repo <owner name>/<repository name>
gh variable set GATES_ROLE_NAME --repo <owner name>/<repository name> --body <github_actions_role_name>
gh variable set GATES_FUNCTION_NAME --repo <owner name>/<repository name> --body <lambda_function_name>
gh variable set GATES_AWS_REGION --repo <owner name>/<repository name> --body <region>
gh variable set GATES_AUDIENCE --repo <owner name>/<repository name> --body <gates_audience>
```

If the allowed owner is an organization, register them in §10.4. If Dependabot workflows use GATES, register them in §10.5.

## 8. Checking the First Issuance

### 8.1 Running a Workflow

In a repository where you registered the connection information, place the minimal workflow from [Using GATES in Workflows](workflow-usage.md).
Replace the following values.

- **`example-owner/repo-a`**: The full name of a repository in the installation scope that is not a protected repository
- **`<commit>`**: The commit SHA of the tag you checked out (the output of `git rev-parse HEAD`)
- **`contents:read`**: If the GitHub App's permissions or the issuable permissions do not allow `contents:read`, a `read` permission that both allow

Place a repository policy (`gates.yaml`) at the repository root on the default branch of the repository you put in place of `example-owner/repo-a`.
Write the repository that holds the workflow as the allowed caller, and the permission you request as the permission limit.

```yaml
version: v1alpha1
policy:
  - claims:
      repository_id: "<repository ID of the repository that holds the workflow>"
      repository: <full name of the repository that holds the workflow>
    permissions:
      contents: read
```

The following command prints the repository ID and the full name of the repository that holds the workflow, in this order.

```bash
gh api repos/<owner name>/<repository name> --jq '[.id, .full_name] | @tsv'
```

Place the workflow on the default branch and run it.

```bash
gh workflow run "<workflow name>" --repo <owner name>/<repository name>
```

The run succeeded if the `Read repository` step prints the full name of the repository.
Note the `request_id` on the `Issued the token:` line in the log of the `Issue token` step.
If the run fails, find the cause from the annotation with [Troubleshooting](troubleshooting.md), and if that does not fix it, investigate the audit records and logs with [Operator Troubleshooting](troubleshooting-operator.md).

### 8.2 Checking the Audit Record

Find the audit record with the `request_id` you noted.

```bash
aws logs filter-log-events --log-group-name /aws/lambda/gates \
  --filter-pattern '{ $.request_id = "<request_id>" }' \
  --query 'events[].message' --output json \
  | jq -c '.[] | fromjson | select(.msg == "audit record")
      | {request_id, result, owner_id: .caller.owner_id, repositories: .request.repositories}'
```

```json
{"request_id":"<request_id>","result":"success","owner_id":<Owner ID>,"repositories":["<requested repository>"]}
```

If `result` is `success` and `owner_id` is `allowed_owner_id`, the deployment is complete.

## 9. Next Steps

- **Repository administrators**: Ask the administrators of the repositories in the installation scope to place a repository policy by following [Repository Policy](repository-policy.md)
- **Workflow users**: Tell them the names of the connection information, the installation scope, the permissions they can use (those granted to the GitHub App and allowed by the issuable permissions), and the commit SHA of the action. Also tell them that each repository they request must allow the request in its repository policy. If you set up protected repositories, also tell them which repositories are protected, and the claim conditions and permission limits of their allowed callers
- **Other repositories that call GATES**: Register the connection information in those repositories too

The tasks after the deployment are in [Operations](operations.md).

## 10. Environment-Specific Tasks

### 10.1 Creating the IAM OIDC Provider

If the provider does not exist, create it.
An account can have only one such provider, and it is shared with other uses.
Creating it requires the `iam:CreateOpenIDConnectProvider` permission.

```bash
aws iam create-open-id-connect-provider \
  --url https://token.actions.githubusercontent.com \
  --client-id-list sts.amazonaws.com
```

If the provider exists but its client IDs do not include `sts.amazonaws.com`, add it with `aws iam add-client-id-to-open-id-connect-provider`.

### 10.2 Switching to the Immutable sub Format

The repository administrator switches a repository that uses the names-only format with the following command.
If the allowed owner is an organization, the organization setting (`use_immutable_subject` in the REST API) switches all repositories at once.

```bash
gh api --method PUT repos/<owner name>/<repository name>/actions/oidc/customization/sub \
  -F use_default=true -F use_immutable_subject=true
```

A repository that customized the `sub` format so that it no longer starts with this format cannot call GATES either.

### 10.3 Accounts that Require a Permissions Boundary

The GATES Terraform attaches `gates-permissions-boundary`, a permissions boundary it creates itself, to the IAM roles it creates.
In an account that requires a specific permissions boundary when creating IAM roles, add `arn:aws:iam::<AWS account ID>:policy/gates-permissions-boundary` to the allowed ones before applying.
Between adding it and applying, another principal can create a policy with the same name and any content.
If the apply fails with `EntityAlreadyExists`, investigate the policy that was created first and the roles it is attached to.

### 10.4 Organization as the Allowed Owner

You can register the connection information once, at the organization level.

```bash
gh secret set GATES_AWS_ACCOUNT_ID --org <owner name>
gh variable set GATES_ROLE_NAME --org <owner name> --body <github_actions_role_name>
gh variable set GATES_FUNCTION_NAME --org <owner name> --body <lambda_function_name>
gh variable set GATES_AWS_REGION --org <owner name> --body <region>
gh variable set GATES_AUDIENCE --org <owner name> --body <gates_audience>
```

Without `--visibility`, only private repositories can read the values.
To limit the repositories, add `--visibility selected` and `--repos`.
For private repositories on GitHub Free, and for repositories where a policy restricts reading organization values, register them in each repository.

### 10.5 Dependabot Workflows

Workflows triggered by Dependabot cannot read GitHub Actions secrets.
To use GATES in Dependabot workflows, register the secret as a Dependabot secret too.

```bash
gh secret set GATES_AWS_ACCOUNT_ID --app dependabot --repo <owner name>/<repository name>
```

### 10.6 When the Key Length Differs from key_spec

The key spec of a KMS key cannot be changed later, so `key-1` cannot be used.
Add `key-2` with a key spec that matches the key length, make it the active key, and schedule `key-1` for deletion.
Scheduling the deletion requires the `kms:ScheduleKeyDeletion` permission.
Check the key length in the output shown when the import stopped.
The example assumes it was 4096 bits.

1. Add `key-2 = "RSA_4096"` to `kms_keys`. Leave `active_kms_key` as `key-1`. Check that `make tf-plan` shows only the creation of `aws_kms_external_key.signing["key-2"]` and a change to the outputs, and apply with `make tf-apply`
2. Generate a new private key in the GitHub App, and import the key material with `KMS_KEY_NAME=key-2`
3. Delete the unusable key you generated first from `Key pairs` in the GitHub App
4. Set `active_kms_key` to `key-2`. Check that `make tf-plan` shows only changes to the Lambda environment variable `GATES_KMS_KEY_ARN`, `aws_iam_policy.lambda_sign`, and the output `kms_key_arn`, and apply
5. Note the ARN of `key-1`, then remove `key-1` from `kms_keys` and remove it from the state. Check that `make tf-plan` shows only a change to the output `kms_key_arns`, and apply

```bash
export OLD_KMS_KEY_ARN="$(jq -r '.outputs.kms_key_arns.value["key-1"]' terraform/local/terraform.tfstate)"
make -C terraform state-rm-kms-key KMS_KEY_NAME=key-1
```

6. Schedule `key-1` for deletion, and check that its state is `PendingDeletion`. It is deleted after 7 days

```bash
aws kms schedule-key-deletion --key-id "$OLD_KMS_KEY_ARN" --pending-window-in-days 7
aws kms describe-key --key-id "$OLD_KMS_KEY_ARN" --query 'KeyMetadata.KeyState' --output text
```

After applying each step, check that `make tf-plan` shows `No changes`.
If, in step 5, the plan shows the deletion of `key-1` and stops with `Instance cannot be destroyed`, the key has not been removed from the state, so do not apply.

## 11. References

- [GATES Overview](overview.md): How GATES works, and the terms this document uses
- [Security Considerations](security-considerations.md): The permissions to grant to the GitHub App, the installation scope, and how to decide the protected repositories and allowed callers
- [Troubleshooting](troubleshooting.md): Causes and fixes of failures, including `AssumeRoleWithWebIdentity failed` and `invalid_id_token`, which are common right after a deployment
- [GitHub — Registering a GitHub App](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/registering-a-github-app)
- [GitHub — Installing your own GitHub App](https://docs.github.com/en/apps/using-github-apps/installing-your-own-github-app)
- [GitHub — REST API endpoints for GitHub Actions OIDC](https://docs.github.com/en/rest/actions/oidc)
- [GitHub CLI — gh secret set](https://cli.github.com/manual/gh_secret_set)
- [GitHub CLI — gh variable set](https://cli.github.com/manual/gh_variable_set)
- [AWS — Create an OpenID Connect (OIDC) identity provider in IAM](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers_create_oidc.html)
