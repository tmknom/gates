# GATES

**GitHub App Token Exchange System**

Give your GitHub Actions workflows short-lived access to other repositories, limited to the repositories and permissions they ask for, without ever handing them a GitHub App private key.

GATES is self-hosted.
An operator deploys it to your own AWS account with the Terraform configuration in this repository, and workflows request tokens from it with the action in this repository.

## Why GATES

The `GITHUB_TOKEN` that GitHub Actions provides can only reach the repository the workflow runs in.
To read or update another repository, such as a shared configuration repository or a private dependency, teams usually reach for one of two workarounds:

- a personal access token stored as a secret, tied to one person's account and often broader and longer-lived than needed
- a GitHub App private key stored as a secret, which lets anyone who obtains it act with every permission of the GitHub App until someone deletes the key from the GitHub App

GATES replaces both.
A workflow asks GATES for the repositories and permissions it needs and receives a GitHub App installation access token for only those repositories and permissions.

## What you get

- **No long-lived secrets in workflows**: Workflows prove who they are with GitHub OIDC. There is no private key, personal access token, or AWS access key to store, rotate, or leak.
- **Private key locked in AWS KMS**: The GitHub App private key is imported into AWS KMS and signs only inside it, so no workflow, runner, secret, or even the GATES Lambda function holds the key.
- **Least-privilege tokens**: Each token covers only the repositories and the repository permissions you list, such as `contents:write` and `pull_requests:read`. GATES never widens a request on its own, and it rejects the whole request if any listed repository or permission is not allowed.
- **Each repository decides who may access it**: A repository states, in a `gates.yaml` file of its own, which workflows may request it and with which permissions. A repository without that file cannot be requested at all.
- **Short-lived tokens, revoked when the job ends**: Tokens expire on GitHub's schedule (one hour), and the action also tries to revoke them when the job ends, even after a failed or canceled step.
- **Fail closed**: If GATES cannot verify the caller, authorize the request, or confirm that the token GitHub issued matches the request, the workflow gets no token.
- **Auditable**: Every request that GATES answers leaves an audit record of its result, with the requested repositories and the calling repository and workflow run once GATES has checked them, never the token itself. Every response carries a request ID that points to its record.
- **One step to use**: Workflow authors add one action and read one output. Authentication, signing, and issuance stay inside GATES.

## How it works

```mermaid
sequenceDiagram
    participant W as Workflow (issue-token action)
    participant S as AWS STS
    participant L as GATES (AWS Lambda)
    participant K as AWS KMS
    participant G as GitHub API

    W->>S: Exchange a GitHub OIDC token for temporary AWS credentials
    W->>L: Request a token with a second GitHub OIDC token
    L->>L: Verify the caller and authorize the repositories and permissions
    L->>K: Sign a GitHub App JWT
    L->>G: Request an installation access token
    L->>L: Check that the token matches the request
    L-->>W: Return the token
    Note over W,G: At the end of the job, the action tries to revoke the token
```

GATES serves the workflows of one GitHub user account or organization, the allowed owner.
It trusts a caller by its immutable GitHub owner ID, not by its name, so renaming or re-creating an account cannot impersonate the allowed owner.
The Lambda function has no endpoint exposed to the internet, and workflows reach it only through an IAM role that the allowed owner's workflows can assume.

A request passes only when all of the following allow it.

| What decides | Who decides | What it allows |
|---|---|---|
| The permissions of the GitHub App and the repositories it is installed on | The administrator of the GitHub App and the owner | The outer bounds of what can be issued |
| The issuable permissions | The operator | The permission names and levels this deployment may issue |
| The repository policy (`gates.yaml`) | The administrator of each requested repository | Which callers may request the repository, and with which permissions |
| The list of protected repositories | The operator | For the listed repositories, a limit that rewriting the repository policy cannot exceed |

## What using it looks like

A workflow adds `id-token: write` and one step, then uses the `token` output in later steps of the same job.

```yaml
name: Read another repository
on: workflow_dispatch

permissions: {}

jobs:
  read-repository:
    runs-on: ubuntu-latest
    permissions:
      id-token: write
    steps:
      - name: Issue token
        id: gates
        uses: tmknom/gates/actions/issue-token@<PINNED_COMMIT_SHA>
        with:
          repositories: example-owner/repo-a
          permissions: contents:read
          role-arn: arn:aws:iam::${{ secrets.GATES_AWS_ACCOUNT_ID }}:role/${{ vars.GATES_ROLE_NAME }}
          function-name: ${{ vars.GATES_FUNCTION_NAME }}
          aws-region: ${{ vars.GATES_AWS_REGION }}
          audience: ${{ vars.GATES_AUDIENCE }}

      - name: Read a file from repo-a
        env:
          GH_TOKEN: ${{ steps.gates.outputs.token }}
        run: gh api repos/example-owner/repo-a/contents/README.md
```

The request passes because `example-owner/repo-a` allows it in `gates.yaml` on its default branch.
Here the workflow lives in `example-owner/app`, whose repository ID is `100`.

```yaml
version: v1alpha1
policy:
  - claims:
      repository_id: "100"
      repository: example-owner/app
    permissions:
      contents: read
```

The Secret and Variables in `role-arn` through `audience` are the connection information that the operator registers after deploying GATES.

Three rules matter in every workflow that receives a token.

- **Pin the action to a full commit SHA**: A tag or branch can later point to a different commit. Use the commit of the release your operator deployed, because combinations of different releases of the action and the deployed GATES are not verified.
- **Keep untrusted code out of the job**: Any code in the job can read the token and can request its own token from GATES, even with permissions you did not request. Do not run pull request code, such as code checked out under `pull_request_target`, in a job that requests a token.
- **Request only what the job needs**: Changes made with a token, such as pushed commits or added deploy keys, remain after the token expires or is revoked.

## Before you adopt

- **You deploy and operate it**: GATES needs an AWS account (Lambda, KMS, IAM, and CloudWatch Logs, which incur costs), a GitHub App you create, and someone who applies Terraform and rotates the key. There is no hosted service.
- **One owner per deployment**: The calling repositories and the requested repositories all belong to the allowed owner. Tokens for several owners at once are out of scope.
- **GitHub Actions on GitHub.com only**: GATES does not serve GitHub Enterprise Server or clients outside GitHub Actions.
- **Repository permissions only**: GATES does not issue organization, account, or enterprise permissions.
- **Linux runners with Docker**: GitHub-hosted `ubuntu-latest` works. The action does not run on Windows or macOS runners.
- **Immutable OIDC subject claims**: Calling repositories must use the OIDC subject format that contains immutable IDs. Older repositories may need to switch to it in the repository or organization settings.
- **Anyone who can write to a repository's default branch can change its repository policy**: That includes a workflow that received a `contents:write` token for the repository. For a repository that needs a limit such a change cannot exceed, the operator adds it to the list of protected repositories.
- **A caller is a repository unless you narrow it**: An allowed caller with conditions only on the calling repository matches every workflow of that repository. Conditions on claims the caller cannot choose, such as a protected branch or a reusable workflow of the requested repository, narrow it. Per-team authorization is a candidate for the future, with no timeline yet.
- **Repository policy enforcement is the operator's choice**: Without it, any workflow of the allowed owner can request any repository the GitHub App is installed on, unless the repository is protected. The user guide assumes enforcement.
- **Releases are 0.x**: A release can change required settings or the repository policy format. [Operations](docs/user-guide/en/operations.md) describes how to update across such a release.

[GATES Overview](docs/user-guide/en/overview.md) explains these limits, the roles, and the costs, and [Security Considerations](docs/user-guide/en/security-considerations.md) lists what each role must protect and the risks that remain.

## Where to start

| You want to | Start with |
|---|---|
| Decide whether to adopt GATES | [GATES Overview](docs/user-guide/en/overview.md), then [Security Considerations](docs/user-guide/en/security-considerations.md) |
| Deploy and operate GATES | [Deployment](docs/user-guide/en/deployment.md), then [Operations](docs/user-guide/en/operations.md) |
| Receive a token in a workflow | [Using GATES in Workflows](docs/user-guide/en/workflow-usage.md), with the [Action Reference](docs/user-guide/en/action-reference.md) for inputs, requestable permissions, and outputs |
| Fix a failing action step | [Troubleshooting](docs/user-guide/en/troubleshooting.md). Share the `request_id` in the error annotation with your operator |
| Allow workflows to request your repository | [Repository Policy](docs/user-guide/en/repository-policy.md) |
| Understand or change how GATES is built | [Docs](docs/README.md), starting from the [Constitution](docs/CONSTITUTION.md) |

The [User Guide](docs/user-guide/README.md) lists every document by role, in Japanese and in English.
The Japanese documents are the source and the English ones are their translation.
The development documents under `docs/` are in Japanese.

## What is in this repository

| Path | Contents |
|---|---|
| `main.go`, `internal/` | The Lambda function that verifies callers, authorizes requests, and issues tokens (Go) |
| [actions/](actions/README.md) | The `issue-token` Docker action that workflows run |
| `terraform/` | The AWS resources: the Lambda function, the KMS signing keys, and the IAM roles |
| [formal/](formal/README.md) | Alloy and Z3 models that check the authorization, issuance, and OIDC token acceptance rules |
| [docs/](docs/README.md) | The user guide, requirements, design, and research on GitHub and AWS behavior |
| `scripts/` | Containers and settings for the lint, scan, verification, and Terraform tools |
| [llms.txt](llms.txt) | Index of the repository for coding agents |

`make help` lists the build, test, lint, and verification commands.

## Releases

See [GitHub Releases](https://github.com/tmknom/gates/releases).

Each release includes the Lambda deployment package `gates-lambda-linux-arm64.zip`, its `SHA256SUMS`, and a build provenance attestation.
To verify the package, see [Release Verification](docs/user-guide/en/verify-release.md).

## License

[Apache License 2.0](LICENSE)
