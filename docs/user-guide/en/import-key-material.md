# Key Material Import

This document shows operators how to generate a GitHub App private key and import it into a KMS key as key material.
Both the first deployment and key rotation use this procedure.

## 1. Running the Import

Before you start, make sure of the following.

- The KMS key to import into is listed in `kms_keys` in `terraform/local/terraform.tfvars` and has been created with `make tf-apply`
- Temporary AWS credentials are set in your shell
- AWS CLI, `jq`, `xxd`, and OpenSSL 3 or later are installed. The LibreSSL that ships with macOS does not work

On the GitHub App settings page, click `Credentials` → `Key pairs` → `New key` and download a private key.
Run the following command from the repository root right away to shorten the time the private key stays on your machine.
For `KMS_KEY_NAME`, specify the name in `kms_keys` of the KMS key to import into.

```bash
make kms-import-key-material KMS_KEY_NAME=key-2 GITHUB_PRIVATE_KEY_PATH=<path to the downloaded private key>
```

At the end, the command prints the state of the KMS key and the fingerprint of the public key.

```text
KMS key:     key-2 arn:aws:kms:...
Key state:   Enabled KEY_MATERIAL_DOES_NOT_EXPIRE
Fingerprint: SHA256:...
```

The import succeeded if `Fingerprint` matches the fingerprint of the key newly added to `Key pairs` in the GitHub App.

## 2. What the Command Does

- Checks that the KMS key to import into is a signing key without key material (`PendingImport`). It does not import into a KMS key that already has key material
- Checks that the key length of the private key matches the key spec (`key_spec`) of the KMS key
- Encrypts the key material and imports it. The key material does not expire
- **Deletes the downloaded private key**. It also deletes it when the command stops partway or is interrupted with Ctrl-C
- Checks that the public key of the imported KMS key matches that of the private key

## 3. When the Import Stops

What to do when the import stops depends on where it stopped.

| Where it stopped | Private key file | What to do |
|---|---|---|
| Before reading the private key (the name or state of the KMS key, a missing tool, and so on) | Remains | Fix the cause and run the command again |
| After reading the private key, before the import | Deleted | Fix the cause, generate a new key, and run the command again. Delete the key that can no longer be used from `Key pairs` in the GitHub App |
| The key length differs from `key_spec` | Deleted | That KMS key cannot be used. Add a KMS key with a `key_spec` that matches the key length to `kms_keys`, apply, and run the command again with its name. Remove the KMS key that can no longer be used from Terraform's management and schedule it for deletion |
| After the import (the state or the fingerprint differs) | Deleted | The key material has been imported. Do not make that KMS key the active key, and investigate the cause |

GitHub does not let you delete the last key of a GitHub App, so delete a key that can no longer be used after you generate a new one.
`kms_keys` can hold at most 2 KMS keys, so if it already has 2, remove the KMS key that can no longer be used before adding one.

A file that cannot be read as a private key is not deleted, so that a mistyped path does not delete an unrelated file.
Symbolic links are not accepted, because the private key they point to cannot be deleted.

## 4. References

- [GitHub — Managing private keys for GitHub Apps](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
- [AWS — Importing key material for AWS KMS keys](https://docs.aws.amazon.com/kms/latest/developerguide/importing-keys.html)
