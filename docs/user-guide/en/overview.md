# GATES Overview

This document is for people who are considering adopting GATES. It describes what GATES provides, how it works, the limits to know before adopting it, and what you need to prepare.
It also explains the terms that readers in every role use.

## 1. What GATES Provides

GATES (GitHub App Token Exchange System) issues short-lived tokens to GitHub Actions workflows, each limited to the repositories and permissions the workflow specifies.

To read or update another repository, a workflow needs a credential other than the per-job `GITHUB_TOKEN`.
The two common choices are the following, and both have weaknesses.

- **A personal access token stored in Secrets**: It is tied to one person's account and stops working when that person leaves the organization. It tends to have broad permissions and a long lifetime
- **A GitHub App private key stored in Secrets**: Anyone who obtains the key can use every permission of the GitHub App. Each workflow that holds the key adds another way for it to leak

With GATES, a workflow holds neither credential.
The workflow tells GATES which repositories and permissions it needs, and receives a one-hour token for only those repositories and permissions.
The GitHub App private key never leaves KMS in the operator's AWS account.

## 2. How It Works

A workflow receives a token by adding a single step that runs the GATES action.

```mermaid
sequenceDiagram
    participant W as Workflow (action)
    participant A as Operator's AWS (GATES Lambda)
    participant K as AWS KMS
    participant G as GitHub
    W->>A: Pass the OIDC JWT issued by GitHub, with the repositories and permissions to use
    A->>A: Verify the caller and authorize the request
    A->>K: Ask to sign a GitHub App JWT
    K-->>A: Signature
    A->>G: Request a token
    G-->>A: Installation access token
    A-->>W: Token checked against the request
    Note over W,G: At the end of the job, the action requests revocation of the token
```

GATES verifies the identity of a workflow with the OIDC JWT that GitHub issues for each run.
GATES matches the caller by its immutable owner ID, not by its name, so nobody can impersonate the allowed owner by renaming an account or by taking a name that was given up.
The GATES Lambda function has no endpoint exposed to the internet, and only workflows of the allowed owner can invoke it, through an AWS IAM role.

When GATES authorizes a request, it reads from GitHub, for each requested repository, the repository policy that the repository itself holds.
The token GATES obtains to read the policies never leaves GATES, and GATES tries to revoke it when the reading is done.

## 3. Issued Tokens

- **Repositories**: Only the repositories listed in the request, up to 10 per request
- **Permissions**: Only the permissions listed in the request. GitHub may add `metadata:read`, which reads the basic information of a repository
- **Lifetime**: One hour from issuance. GATES does not extend it
- **Where it can be used**: Only in the later steps of the job that runs the action. It cannot be passed to other jobs
- **Revocation**: The action tries to revoke the token at the end of the job. Even if revocation fails, the token stops working once it expires
- **No partial issuance**: If any one of the requested repositories or permissions is not allowed, GATES returns no token

A request passes only when all of the following allow it.

| What decides | Who decides | What it allows |
|---|---|---|
| The permissions and installation scope of the GitHub App | The administrator of the GitHub App and the owner | The outer bounds of the permissions and repositories that can be issued. Permissions are limited to repository permissions |
| The issuable permissions | The operator | Among the permissions of the GitHub App, the permission names and levels GATES may issue |
| The repository policy | The administrator of the requested repository | Which callers may request the repository, and the permission limit for them |
| The list of protected repositories | The operator | For the repositories on the list, the callers and the permission limit that rewriting the repository policy cannot exceed |

## 4. Limits to Know before Adopting

### 4.1 Each Repository's Policy Decides Who Can Request What

This limit weighs the most when you decide whether to adopt GATES.

A repository that GATES tokens operate on states which callers may request it, and with which permissions, in `gates.yaml` at the repository root on its default branch.
Adding a repository to the installation scope does not make it accessible. It can be requested only after its repository administrator writes an allowed caller.

**Anyone who can write to a repository's default branch can change its repository policy.**
A workflow that received a `contents:write` or `administration:write` token can also use that token to rewrite the repository policy and allow other permissions to its own requests.
For a repository that needs a limit such rewriting cannot exceed, the operator makes it a protected repository.

The list of protected repositories and the repository policy both state allowed callers and permission limits, but they differ in who decides them and in what they cover.
A request for a repository that both apply to passes only when both allow it, and neither overrides the other.

| | Repository policy | List of protected repositories |
|---|---|---|
| Who decides | The repository administrator | The operator |
| Where it is | `gates.yaml` at the repository root on the default branch of that repository | The GATES settings (a Terraform variable) |
| What it covers | Every repository | The repositories on the list |
| How it changes | A write to the repository | Terraform review and plan |

If the claim conditions of an allowed caller are only `repository_id` and `repository`, the allowed caller matches a request from any workflow of the caller repository, and anyone who can run a workflow in that repository can use what the allowed caller permits.
Adding claim conditions such as the branch (`ref`) or the called reusable workflow (`job_workflow_ref`) narrows the requests that match.
However, a claim whose value the requesting side can choose, such as the workflow name or the branch name of a pull request, does not restrict anything even when written as a condition.
Per-team authorization is a candidate for the future, with no timeline yet.

Decide whether to adopt GATES based on whether you can use it under this limit.
What users must do on their side is described in [Security Considerations](security-considerations.md).

### 4.2 Deploying without Repository Policy Enforcement

The operator can also deploy GATES so that it does not authorize requests with repository policies.
**In a deployment without enforcement, every workflow of the allowed owner can operate on any repository in the installation scope that is not a protected repository.**
The user guide assumes a deployment that enforces repository policies, so check what changes without enforcement in [Without Repository Policy Enforcement](without-policy-enforcement.md).

### 4.3 Other Limits

- **GitHub Actions on GitHub.com only**: GATES does not support GitHub Enterprise Server or runtimes other than GitHub Actions
- **Repository permissions only**: GATES does not issue organization, account, or enterprise permissions
- **Linux runners with Docker**: GitHub-hosted `ubuntu-latest` meets this requirement
- **The repository's OIDC JWT must be in the format that includes immutable IDs**: Older repositories switch to it in the repository or organization settings

## 5. Roles and Responsibilities

GATES assumes that each of the following roles fulfills its responsibilities.
What each role must protect is described in Security Considerations.

| Role | Responsibilities |
|---|---|
| **GATES operator** (hereafter, the operator) | Deploys GATES to AWS and operates it. Decides the issuable permissions and the list of protected repositories. Imports the GitHub App private key into KMS and rotates it. Registers the connection information in GitHub |
| **Administrator of the GitHub App and the owner** | Manages the permissions granted to the GitHub App and its installation scope |
| **Repository administrator** | Places a repository policy in a repository that GATES tokens operate on. Limits the allowed callers and permission limits to what is needed, and restricts who can write to the default branch |
| **Workflow user** | Writes workflows that receive tokens from GATES and requests only the permissions the job needs. Does not run untrusted code in a job that receives a token |

## 6. Glossary

The documents in the user guide use the following terms without explaining them.

- **Allowed owner**: The GitHub user account or organization that the operator has configured GATES to issue tokens for
- **Immutable owner ID**: The numeric ID that GitHub assigns to an account. It does not change when the account is renamed
- **Installation scope**: The repositories selected when the GitHub App is installed on the allowed owner. GATES tokens can operate only on repositories within it
- **Issuable permissions**: The list of permission names and levels that may be issued, which the operator decides for the GATES deployment. GATES issues only those permissions granted to the GitHub App that the issuable permissions allow. Levels rise in the order `read`, `write`, `admin`, and a higher level also allows requests for the lower levels of the same permission name (`contents:write` allows a request for `contents:read`). GATES issues the level that was requested
- **Caller**: The party that requested a token from GATES. GATES uses the OIDC JWT to verify the owner and the repository ID of the repository that ran the workflow (the caller repository). The only attribute of the caller itself that GATES uses for authorization is the owner, and whether a request matches an allowed caller is decided by the claims of the request's OIDC JWT
- **Repository ID**: The numeric ID that GitHub assigns to a repository. It does not change when the repository is renamed, and a repository deleted and re-created under the same name gets a different value
- **Repository policy**: The file in which a repository that tokens operate on states the allowed callers that may request it. It is placed in `gates.yaml` at the repository root on the default branch of that repository. GATES does not issue a token for a request that includes a repository without a repository policy
- **Repository administrator**: A person who can write to the default branch of a repository that tokens operate on and who decides its repository policy
- **Allowed caller**: A pair of the callers that claim conditions select and the permission limit for them. It does not refer to one particular caller. It is written in a repository policy or in the list of protected repositories (per protected repository). It matches a request only when the OIDC JWT of the requesting job satisfies all of its claim conditions. When more than one allowed caller matches, the permission limit is their union
- **Claim condition**: A pair of the name and value of an OIDC JWT claim, written in an allowed caller. The repository ID (`repository_id`) and the full name including the owner name (`repository`) of the caller repository are always required, and adding others such as the branch (`ref`) narrows the requests. A value must match exactly, including letter case
- **Permission limit**: The permission names and levels that may be requested for the repository, written per allowed caller. As with the issuable permissions, a higher level also allows requests for the lower levels
- **Protected repository**: A repository for which the operator uses allowed callers to limit which callers may request it and with which permissions. Rewriting the repository policy cannot exceed this limit
- **List of protected repositories**: The GATES setting that states the protected repositories and their allowed callers. The operator decides it with a Terraform variable
- **Token**: The GitHub App installation access token that GATES receives and passes on
- **Action**: The GATES Docker action that a workflow runs to receive a token
- **OIDC JWT**: A token signed by GitHub that shows which repository of which owner a workflow is running in
- **Connection information**: The values the action uses to invoke GATES (the AWS account ID, the IAM role name, the function name, the region, and the audience that names the intended recipient of the OIDC JWT). The operator registers them in GitHub Secrets and Variables
- **Audit record**: A one-line JSON entry that GATES leaves in CloudWatch Logs for each request, with the caller, the request, and the result, and without the token. It can be found by the `request_id` that appears in the response and in the annotation

## 7. What the Operator Prepares and Costs

- **AWS account**: It holds the Lambda function, the KMS key, the IAM role, and the CloudWatch Logs log group. The work uses temporary credentials that include a session token
- **GitHub App**: It is granted the repository permissions that the workflows of the allowed owner need and the `Single file` permission for reading repository policies, and is installed on the allowed owner
- **Repository policy of each repository**: The administrator of each repository in the installation scope places it
- **Local tools**: Git, `make`, Docker, Go, the AWS CLI, the GitHub CLI, and others

The following resources incur costs in the operator's AWS account.
Prices vary by region and over time, so check the pricing page of each service.

| Resource | Billing unit |
|---|---|
| [AWS Lambda](https://aws.amazon.com/lambda/pricing/) | The number of invocations and the execution time. Each token request invokes the function once. The execution time includes reading a repository policy from GitHub for each requested repository |
| [AWS KMS](https://aws.amazon.com/kms/pricing/) | A monthly fee per KMS key, and the number of signing operations. While the GitHub App private key is being rotated, there are two KMS keys |
| [Amazon CloudWatch Logs](https://aws.amazon.com/cloudwatch/pricing/) | The volume of logs ingested and stored. The default retention period is 7 days |

## 8. Further Reading

- [Constitution](../../CONSTITUTION.md) (in Japanese): Why GATES exists and its design principles
- [Scope](../../spec/scope.md) (in Japanese): The current scope, candidates for the future, and what is out of scope
- [System Architecture](../../design/architecture.md) (in Japanese): The components and the processing flow
- [AWS Infrastructure Design](../../design/aws-infrastructure.md) (in Japanese): The AWS resources that are created
