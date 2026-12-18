# Release Verification

This document shows operators how to check that a release asset on GitHub Releases was built by the GATES release workflow, and that the deployed function code is the same as the release asset.
Operators check for themselves, with the attestation, whether a release asset can be trusted.

## 1. Release Assets

| File | Content |
|---|---|
| `gates-lambda-linux-arm64.zip` | The release asset. The code of the Lambda function |
| `SHA256SUMS` | The SHA-256 of the release asset |

## 2. Checking the Checksum

Download the release asset and check it against `SHA256SUMS`.
For `<version>`, use a tag of the form `vX.Y.Z`.
Log in to GitHub CLI beforehand.

```bash
gh release download <version> --repo tmknom/gates
sha256sum -c SHA256SUMS        # on macOS: shasum -a 256 -c SHA256SUMS
```

The checksum matches if the line of the release asset shows `OK`.
This check only detects corruption during the download. Tampering is checked by verifying the attestation next.

## 3. Verifying the Attestation

Find the SHA of the commit the release tag points to.
The first column of the output is the commit SHA.

```bash
git ls-remote https://github.com/tmknom/gates.git refs/tags/<version>
```

Put that SHA in `<commit>` and verify the attestation.

```bash
gh attestation verify gates-lambda-linux-arm64.zip \
  --repo tmknom/gates \
  --signer-workflow tmknom/gates/.github/workflows/reusable-build.yml \
  --signer-digest <commit> \
  --source-ref refs/heads/main \
  --source-digest <commit> \
  --deny-self-hosted-runners
```

This command checks that the release asset was built by the build workflow of the GATES repository, from the commit of the release tag, on a GitHub-hosted runner.
An exit code of 0 means success.
**Do not deploy a release asset that fails verification.**

## 4. Checking the Deployed Function Code

Compare the `CodeSha256` of the Lambda function with the SHA-256 of the release asset.
`<function name>` is the value of `lambda_function_name` in `make -C terraform output`.

```bash
aws lambda get-function --function-name <function name> --query Configuration.CodeSha256 --output text
openssl dgst -sha256 -binary <path to the release asset> | openssl base64
```

If the two outputs match, the function runs the same code as the release asset you verified.
The GATES Terraform builds the deployment package from the local source and uploads it to the function.
When built from the release tag, the deployment package is byte-for-byte identical to the release asset, which is why this comparison works.

If they do not match, check out the tag of the release you deployed, rebuild only the deployment package, and compare it with the release asset.

```bash
make lambda-package
openssl dgst -sha256 -binary dist/lambda.zip | openssl base64
```

| Rebuilt value and release asset | Possible causes |
|---|---|
| Match | The source or the `zip` command at deployment time differed from the current one (another commit, or uncommitted changes). Or the function code was rewritten outside Terraform |
| Do not match | The local source or `zip` command differs from the build of the release asset (`zip` on Ubuntu 24.04). Tags v0.1.2 and earlier do not match, because they build with settings that differ from the release asset |

## 5. References

- [GitHub — Using artifact attestations to establish provenance for builds](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations)
- [GitHub CLI — gh attestation verify](https://cli.github.com/manual/gh_attestation_verify)
