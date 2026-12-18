# Key Rotation

This document shows operators how to rotate the key, that is, replace the GitHub App private key with a new one.
Imported key material cannot be replaced, so you add a new KMS key, import the new key into it, switch the active key, and then retire the old KMS key.
Issuance does not stop, and the workflows and the connection information do not change.

## 1. Order of the Work

The example calls the old key `key-1` and the new key `key-2`.
Give the new key the next number that has never been used.

| Step | Operation | Rollback |
|---|---|---|
| 1 | Add the new KMS key | Not needed |
| 2 | Generate and import the new private key | Not needed |
| 3 | Switch the active key to the new KMS key | Set `active_kms_key` back to the old key and apply |
| 4 | Check issuance with the new key | Check only |
| 5 | Disable the old KMS key | Enable it again with `aws kms enable-key` |
| 6 | Delete the old private key from the GitHub App | **Cannot be rolled back** |
| 7 | Check issuance after the deletion | Check only |
| 8 | Retire the old KMS key | Can be canceled with `aws kms cancel-key-deletion` for 7 days |

**Do step 6 only after the checks in step 4 and step 5 have both passed.**
If you find a problem after step 6, run this procedure again with a key of the next number.
If you want to watch for a few days before deleting the old private key, wait between step 5 and step 6.

## 2. Prerequisites

- `kms_keys` contains only the old key, and `active_kms_key` points to the old key
- `make tf-plan` shows `No changes`
- A workflow that receives a token from GATES succeeds in a repository of the allowed owner
- You have the same tools and temporary AWS credentials as when you deployed
- The temporary credentials also have the `kms:GetPublicKey`, `kms:DisableKey`, `kms:EnableKey`, `kms:ScheduleKeyDeletion`, `kms:CancelKeyDeletion`, and `cloudtrail:LookupEvents` permissions

Run the commands from the repository root, in the same shell.
Set the ARN of the old key in an environment variable.

```bash
export OLD_KMS_KEY_ARN="$(jq -r '.outputs.kms_key_arns.value["key-1"]' terraform/local/terraform.tfstate)"
```

If `make tf-apply` fails at any stage, start again from `make tf-plan`.

## 3. Adding the New KMS Key

Add the new key to `kms_keys` in `terraform/local/terraform.tfvars`.
Use the same key spec as the old key.
Leave `active_kms_key` as the old key.

```hcl
kms_keys = {
  key-1 = "RSA_2048"
  key-2 = "RSA_2048"
}
active_kms_key = "key-1"
```

Check that the plan shows only the creation of `aws_kms_external_key.signing["key-2"]` and a change to the output `kms_key_arns`, then apply.
Check that `make tf-plan` after the apply shows `No changes`.

```bash
make tf-plan
make tf-apply
make tf-plan
```

Set the ARN of the new key in an environment variable, and check that its state is `PendingImport`.

```bash
export NEW_KMS_KEY_ARN="$(jq -r '.outputs.kms_key_arns.value["key-2"]' terraform/local/terraform.tfstate)"
aws kms describe-key --key-id "$NEW_KMS_KEY_ARN" \
  --query 'KeyMetadata.[KeyState,Origin,KeyUsage,KeySpec]' --output text
```

## 4. Importing the New Private Key

Generate a new private key and import it into `key-2` by following [Key Material Import](import-key-material.md).

```bash
make kms-import-key-material KMS_KEY_NAME=key-2 GITHUB_PRIVATE_KEY_PATH=<path to the downloaded private key>
```

Check that `Fingerprint` in the output matches the key newly added to `Key pairs`.
Check that `make tf-plan` after the import shows `No changes`.

If the import stops because the key length differs from `key_spec`, `key-2` cannot be used.
Delete the generated key from the GitHub App, and retire `key-2` with the same procedure as §10.
When you do, remove `key-2` from `kms_keys`, leave `active_kms_key` as `key-1`, and use `KMS_KEY_NAME=key-2` and `NEW_KMS_KEY_ARN`.
Then add `key-3` with a key spec that matches the key length, and start this procedure again from the beginning.

## 5. Switching the Active Key

Set `active_kms_key` to the new key.

```hcl
active_kms_key = "key-2"
```

Check that the plan shows only the following changes, then apply, and check that `make tf-plan` after the apply shows `No changes`.

- The environment variable `GATES_KMS_KEY_ARN` of `aws_lambda_function.gates` changes to the ARN of the new key
- `Resource` of `aws_iam_policy.lambda_sign` changes to the ARN of the new key
- The output `kms_key_arn` changes to the ARN of the new key

```bash
make tf-plan
make tf-apply
make tf-plan
```

## 6. Checking Issuance with the New Key

Run a workflow that receives a token from GATES, and check that it succeeds.
Then look up the KMS signing records for that period in CloudTrail, and check that every key used for signing is the new key.
`<start>` and `<end>` are times of the form `YYYY-MM-DDThh:mm:ssZ`.

```bash
aws cloudtrail lookup-events --region <region of the KMS key> \
  --lookup-attributes AttributeKey=EventName,AttributeValue=Sign \
  --start-time <start> --end-time <end> \
  --query 'Events[].CloudTrailEvent' --output json \
  | jq -r '.[] | fromjson | [.eventTime, .resources[0].ARN] | @tsv'
```

If issuance fails or the ARN of the old key still appears, do not go further.
Set `active_kms_key` back to the old key, apply, and investigate the cause.

## 7. Disabling the Old KMS Key

Note the fingerprint of the old key's public key so that you can identify the key on GitHub.
The output corresponds to the part after `SHA256:` in the value shown under `Key pairs`.

```bash
aws kms get-public-key --key-id "$OLD_KMS_KEY_ARN" --query PublicKey --output text | openssl base64 -d -A | openssl sha256 -binary | openssl base64
```

Disable the old key, and check that its state is `Disabled`.

```bash
aws kms disable-key --key-id "$OLD_KMS_KEY_ARN"
aws kms describe-key --key-id "$OLD_KMS_KEY_ARN" --query 'KeyMetadata.KeyState' --output text
```

Check that `make tf-plan` shows `No changes` and that the workflow succeeds.
If it fails, enable the old key again with `aws kms enable-key --key-id "$OLD_KMS_KEY_ARN"`, set `active_kms_key` back to the old key, and apply.

## 8. Deleting the Old Private Key from GitHub

**After this operation, you cannot roll back to the old key.**

On the GitHub App settings page, open `Credentials` → `Key pairs`, and `Delete` the key with the fingerprint of the old key that you noted.
Check that the fingerprint of the remaining key matches that of the new key.

```bash
aws kms get-public-key --key-id "$NEW_KMS_KEY_ARN" --query PublicKey --output text | openssl base64 -d -A | openssl sha256 -binary | openssl base64
```

## 9. Checking Issuance after Deleting the Old Private Key

Run the workflow again, and check that it succeeds.

## 10. Retiring the Old KMS Key

The KMS keys have a setting that refuses deletion by Terraform (`prevent_destroy`).
For that reason, do not let Terraform delete the old key. Remove it from the state, then schedule its deletion.

Remove the old key from `kms_keys`.

```hcl
kms_keys = {
  key-2 = "RSA_2048"
}
active_kms_key = "key-2"
```

Remove the old key from the state.
The state before the removal remains in `terraform/local/terraform.tfstate.key-1.backup`.

```bash
make -C terraform state-rm-kms-key KMS_KEY_NAME=key-1
```

Check that the plan changes no resources and shows only the old key disappearing from the output `kms_key_arns`, then apply.
Check that `make tf-plan` after the apply shows `No changes`.

```bash
make tf-plan
make tf-apply
make tf-plan
```

If the plan stops with `Instance cannot be destroyed`, you have not removed the old key from the state. If it shows the creation of the old key, you have not removed it from `kms_keys`.
Do not apply in either case.

Finally, schedule the old key for deletion, and check that its state is `PendingDeletion`.

```bash
aws kms schedule-key-deletion --key-id "$OLD_KMS_KEY_ARN" --pending-window-in-days 7
aws kms describe-key --key-id "$OLD_KMS_KEY_ARN" --query 'KeyMetadata.KeyState' --output text
```

After 7 days, KMS deletes the old key.
The state backup is no longer needed once the old key has been deleted.

## 11. References

- [GitHub — Managing private keys for GitHub Apps](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
- [AWS — Deleting AWS KMS keys](https://docs.aws.amazon.com/kms/latest/developerguide/deleting-keys.html)
- [AWS — CloudTrail log entry for Sign](https://docs.aws.amazon.com/kms/latest/developerguide/ct-sign.html)
- [Terraform — Remove a resource from state](https://developer.hashicorp.com/terraform/language/state/remove)
