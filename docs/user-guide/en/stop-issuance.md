# Stopping GATES

This document shows operators how to stop GATES from issuing tokens, or stop signing as the GitHub App, when abuse is suspected.

## 1. Choosing How to Stop

The kind of suspicion decides which measure to take first.

- **You suspect unauthorized issuance through GATES** (for example, a `pull_request_target` job is running pull request code): Stop invocations of the Lambda in §2
- **You suspect unauthorized issuance through GATES to one repository**: If you want issuance to other repositories to continue, stop issuance to only that repository in §6
- **You suspect signing that bypasses GATES** (for example, a principal that can change the KMS key or the Lambda in AWS is abusing signing): Disable the KMS key in §3, then delete the private key from GitHub in §5

| Measure | What stops | Who can undo it |
|---|---|---|
| Set reserved concurrency to 0 | Only issuance by GATES. Signing with the KMS key does not stop | A principal that can change the Lambda configuration |
| Make the repository a protected repository with no allowed callers | Only issuance by GATES to that repository. Signing with the KMS key does not stop | A principal that can change the Lambda configuration |
| Disable the KMS key | Signing with the active key, and issuance by GATES | A principal with `kms:EnableKey` |
| Suspend the installation | Access by the GitHub App to the allowed owner's resources, and issuance by GATES | Only the party that suspended it |
| Delete the private key on GitHub | Authentication with the deleted key, and issuance by GATES | Cannot be undone. Resume by rotating the key |

A principal with AWS permissions can undo the disabling of a KMS key.
**Deleting the private key on GitHub is the measure that stops abuse of signing regardless of AWS permissions.**

Whether you stop with reserved concurrency, a protected repository, or the KMS key, tokens issued before the stop remain usable until they expire (one hour after issuance).
This is because these measures do not touch the tokens GitHub has issued.
After suspending the installation or deleting the private key, also treat tokens issued before the stop as usable until they expire.
**Stopping does not undo the changes made with a token.**
If you suspect that a token with write permissions was abused, check the changes left behind in §7.

## 2. Setting Reserved Concurrency to 0

Every invocation of the Lambda function is rejected, and issuance by GATES stops.

```bash
aws lambda put-function-concurrency --function-name gates --reserved-concurrent-executions 0
```

From then on, the action fails with `the Lambda Invoke failed: AWS error code "TooManyRequestsException"`.
These invocations leave no audit record.

This change is made outside Terraform, so if you apply for another reason while issuance is stopped, issuance resumes.
To stop for a long time, also set `lambda_reserved_concurrency` in `terraform/local/terraform.tfvars` to `0` and apply.

To resume, set `lambda_reserved_concurrency` back to its original value, and apply with `make tf-plan` and `make tf-apply`.
Check that issuance succeeds with a workflow that receives a token from GATES.

## 3. Disabling the KMS Key

When you disable the active key, neither GATES nor any other principal can sign with that KMS key.

```bash
aws lambda get-function --function-name gates \
  --query 'Configuration.Environment.Variables.GATES_KMS_KEY_ARN' --output text
aws kms disable-key --key-id <KMS key ARN>
aws kms describe-key --key-id <KMS key ARN> --query 'KeyMetadata.KeyState' --output text
```

Check that the state is `Disabled`.
From then on, the action fails with `error code "internal_error"`.

If there are 2 KMS keys because [Key Rotation](rotate-key.md) is in progress, the KMS key that is not the active key may also hold a private key registered with the GitHub App.
That KMS key can also sign, so disable it with the same commands.
Check the ARNs of the KMS keys in the output `kms_key_arns`.

```bash
jq -r '.outputs.kms_key_arns.value' terraform/local/terraform.tfstate
```

A GitHub App JWT signed before the key was disabled may be accepted by GitHub until it expires (at most 10 minutes).

The state of a KMS key does not appear in the Terraform plan, so the key stays disabled even if you apply.
To resume, enable it with `aws kms enable-key --key-id <KMS key ARN>`.

## 4. Suspending the Installation

When you suspend the installation, the GitHub App can no longer access the allowed owner's resources.
Click `Suspend` on the installation's settings page (for a user account, `Configure` under `Settings` → `Applications` → `Installed GitHub Apps`).
From then on, the action fails with `error code "installation_unavailable"`.

Only the party that suspended the installation can unsuspend it.
If you suspended it on the settings page, unsuspend it with `Unsuspend` on the same page.
Issuance resumes without any change to the GATES settings.

## 5. Deleting the Private Key from GitHub

A GitHub App JWT signed with the deleted key can no longer be used to authenticate as the GitHub App.
**The deletion cannot be undone, so resuming requires rotating the key.**

Identify the private key that corresponds to the active key by the fingerprint of its public key.
Compare the output of the following command with the value after `SHA256:` shown under `Credentials` → `Key pairs` in the GitHub App.

```bash
aws kms get-public-key --key-id <KMS key ARN> --query PublicKey --output text \
  | openssl base64 -d -A | openssl sha256 -binary | openssl base64
```

GitHub does not let you delete the last key, so if `Key pairs` has only one key, first generate a new key with `New key`.
If you are not going to use it for key rotation right away, delete the downloaded file, and generate a key again when you rotate the key later.
Then `Delete` the corresponding key.

## 6. Stopping Issuance to One Repository

When you make a repository a protected repository with no allowed callers, every request that includes that repository is denied, and issuance to other repositories continues.
Because this goes through a Terraform apply, it takes longer to stop than §2.

Add the repository with `policy: []` to the list of protected repositories (`protected_repositories`) in `terraform/local/terraform.tfvars`.
If it is already a protected repository, set its `policy` to `[]`.
Look up the repository ID with `gh api repos/<owner name>/<repository name> --jq .id`, and write it in quotation marks.

```yaml
    - repository:
        id: "<Repository ID>"
        name: <repository name>
      policy: []
```

Check that `make tf-plan` shows only a change to the environment variable `GATES_PROTECTED_REPOSITORIES` of `aws_lambda_function.gates`, and apply with `make tf-apply`.
From then on, requests that include that repository fail with `error code "authorization_denied"`.
To resume, restore the list and apply with the same procedure.

If the administrator of that repository sets its repository policy to `policy: []`, issuance stops in the same way, without waiting for a Terraform apply.
However, people who can write to the default branch, and callers that hold a `contents:write` token, can undo it, so use the list of protected repositories to stop abuse.

## 7. Investigating

Look up the KMS signing records in CloudTrail, and count them by principal.
`<start>` and `<end>` are times of the form `YYYY-MM-DDThh:mm:ssZ`.

```bash
aws cloudtrail lookup-events --region <region of the KMS key> \
  --lookup-attributes AttributeKey=EventName,AttributeValue=Sign \
  --start-time <start> --end-time <end> \
  --query 'Events[].CloudTrailEvent' --output json \
  | jq -r '.[] | fromjson | [.userIdentity.arn, .resources[0].ARN] | @tsv' | sort | uniq -c
```

The principal that signs for the GATES Lambda is `arn:aws:sts::<AWS account ID>:assumed-role/gates-lambda/<session name>`.
If another principal has signed, signing that bypasses GATES is suspected.
Investigate issuance through GATES by tracing the workflow that triggered it from `caller.event_name` and `caller.run_id` in the audit record.

If `request.permissions` in the audit record of a suspicious issuance contains `write` or `admin`, check the changes left with the token in each repository in `request.repositories`.
If you suspect signing that bypasses GATES, every repository in the installation scope is in scope, with the write permissions granted to the GitHub App.
Run the following commands with GitHub CLI logged in through `gh auth login` with the permissions of a repository administrator.

```bash
gh api repos/<owner name>/<repository name>/keys --jq '.[] | [.id, .title, .created_at, .read_only] | @tsv'
gh api repos/<owner name>/<repository name>/hooks --jq '.[] | [.id, .config.url, .created_at] | @tsv'
gh api "repos/<owner name>/<repository name>/collaborators?affiliation=direct" --jq '.[] | [.login, .role_name] | @tsv'
gh api repos/<owner name>/<repository name>/branches --jq '.[].name'
gh api "repos/<owner name>/<repository name>/commits?path=.github/workflows&since=<start>" --jq '.[] | [.sha, .commit.committer.date, .commit.author.name] | @tsv'
gh api "repos/<owner name>/<repository name>/commits?path=gates.yaml&since=<start>" --jq '.[] | [.sha, .commit.committer.date, .commit.author.name] | @tsv'
```

- **Deploy keys, webhooks, and collaborators**: Delete any you do not recognize. Access through them continues even after the token is revoked
- **Branches**: Delete branches you do not recognize after checking their content
- **Workflow files**: Check the commits that changed workflow files on the default branch. A rewritten workflow can use the secrets of that repository and the cloud permissions that trust that repository, so also check the records of its runs
- **Repository policy**: Also check the commits that changed `gates.yaml`. A repository policy rewritten with a `contents:write` token keeps the allowances added by the rewrite even after the token is revoked. Ask the repository administrator to revert changes you do not recognize

## 8. Resuming after Disabling the Key or Deleting It

**Before resuming, remove the AWS permissions of the principal that abused the key.**
If the permissions remain, signing with the new KMS key can be abused too.

After you disabled the KMS key or deleted the private key on GitHub, resume by replacing the key with a new one, following [Key Rotation](rotate-key.md).
When you do, read the procedure with the following differences.

- Among the prerequisites, the one that a workflow succeeds cannot be met. Issuance keeps failing until you switch the active key to the new KMS key
- Do not roll back to the old key
- Skip disabling the old KMS key and deleting the old private key if they are already done

## 9. References

- [GitHub — Suspending a GitHub App installation](https://docs.github.com/en/apps/maintaining-github-apps/suspending-a-github-app-installation)
- [GitHub — Managing private keys for GitHub Apps](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
- [AWS — Logging AWS KMS API calls with AWS CloudTrail](https://docs.aws.amazon.com/kms/latest/developerguide/logging-using-cloudtrail.html)
