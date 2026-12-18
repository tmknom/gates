# Security Considerations

For people who decide whether to adopt GATES and for operators, this document describes what the users must protect, what GATES protects, and the risks that remain.

GATES does not eliminate risk. It reduces the damage when something leaks.
It keeps the GitHub App private key away from workflows and narrows the repositories, permissions, and lifetime of the tokens it hands out.
On the other hand, the restrictions of GATES do not reach inside the job that receives a token or inside the AWS account that runs GATES.
The users protect those parts.

This document assumes a deployment that enforces repository policies.
What changes in a deployment without enforcement, and what the operator protects instead, is described in [Without Repository Policy Enforcement](without-policy-enforcement.md).

## 1. What the Users Must Protect

### 1.1 Put Only Repositories That May Be Operated On in the Installation Scope

Responsible: administrator of the GitHub App and the owner

GATES tokens can operate only on repositories in the installation scope.
Select the installation scope with `Only select repositories`, not `All repositories`.
Before adding a repository, consider whether it may be operated on, with the permissions granted to the GitHub App, by the workflows its repository policy allows.
If the repository policy allows broadly, or is changed with a write token, the range of allowed callers and the permissions can widen.
With read permissions only, the criterion is whether private code and secrets committed by mistake may be read.
If write permissions are granted, the criterion also includes whether the content and settings may be changed or deleted.

Do not include the following repositories in the installation scope, whether or not you make them protected repositories.
If their repository policy allows it or is changed, workflows of the allowed owner can request a token that changes GATES itself.

- The repository that holds the GATES action and Terraform code
- A repository trusted by an IAM role that can change the AWS resources of GATES

If the allowed owner is an organization, by GitHub's default, people with admin permission on a repository can also add their own repositories to the installation scope.
Restrict this setting, and control who is given the `installation_repositories:write` permission.

### 1.2 Narrow the Scope and Permissions the Repository Policy Allows

Responsible: repository administrator

A workflow that makes a request the repository policy allows can operate on the repository with the allowed permissions.
How to write the policy, and the reason for each point, is in [Repository Policy](repository-policy.md).

- **`contents:write` and `administration:write` are the same as allowing everything**: A job that matches an allowed caller with these permissions can change the repository policy with the token it receives and allow itself other permissions, even if claim conditions narrow the allowed caller
- **Choose claims that work as restrictions for the conditions**: A claim whose value the requesting side can choose is no restriction even when written as a condition
- **Limit who can write to the default branch**: Anyone who can write to the default branch can change the repository policy
- **Do not make `gates.yaml` a symbolic link**: Anyone who can change the link target can also change the repository policy
- **Check a copied repository policy**: A repository created by copying content, such as from a template, allows the same requests as the source

### 1.3 Decide Limits That Must Not Be Rewritten in the List of Protected Repositories

Responsible: operator

The repository policy can be changed by the people who can write to the default branch and by a workflow that received a `contents:write` or `administration:write` token.
Add to the list of protected repositories the repositories that need limits, on the callers allowed to request and on the permissions, that even such a change must not exceed.
Repositories that hold Secrets and repositories trusted by cloud IAM roles and the like are candidates for protection, because changing them reaches the Secrets and the external permissions.
The format and how to change the list are in [Protected Repositories](protected-repositories.md).

- **Choose claims that work as restrictions for the conditions**: The claim conditions in the list cannot be removed even by people who can change the repository policy. How to choose them is in "Choosing Claims" of Repository Policy
- **Guard the allowed callers' repositories too**: A workflow that received a token that can write to an allowed caller's repository can change the workflows of that repository with `contents:write` and `workflows:write`, and obtain a token for the protected repository with a request that matches the allowed caller. Check how far the repository policy of the allowed caller's repository allows writes, and if it cannot be narrowed, protect the allowed caller's repository too
- **Update the list after a rename**: When a protected repository or an allowed caller's repository is renamed, or the name of the allowed owner changes, issuance stops or requests are denied until the list is updated. In either case the protection stays in place

### 1.4 Do Not Run Untrusted Code in a Job That Receives a Token

Responsible: workflow user

Any code in the job that receives a token can read the token and perform operations, including writes, with its permissions.
The job has `id-token: write`, so code in the job can also get a token from GATES by itself.
That token can include repositories and permissions the workflow did not request, within the permission limits of the allowed callers the job matches.
The boundary that protects credentials is the job.

Run untrusted code, such as pull request code and artifacts of other workflows, in a job separate from the one that receives a token.
**Jobs triggered by `pull_request_target` and `workflow_run` can receive a token even when a pull request from a fork started them.**
GATES does not deny requests by the kind of triggering event, so in these jobs, run neither the head code of the pull request nor the artifacts of the triggering workflow.

### 1.5 Refer to the Action by Commit SHA

Responsible: workflow user

Reference the action by the commit SHA the operator gives you, not by a tag or branch.
A tag or branch can later be changed to point to a different commit.
The action's container runs as root and is in a position to use the runner's Docker socket, so pulling in a tampered action extends the damage to the whole runner.

### 1.6 Limit the GitHub App Permissions, the Issuable Permissions, and the Permission Limits to What Is Needed

Responsible: administrator of the GitHub App and the owner (GitHub App permissions), operator (issuable permissions and permission limits)

**A permission that is granted to the GitHub App and allowed by the issuable permissions reaches workflows without the operator's review, once a repository administrator allows it in a repository policy.**
This is because a deployment has one set of issuable permissions, which allows the same permissions for every repository.
List the permissions the workflows of the allowed owner need, and keep both the Repository permissions of the GitHub App and the issuable permissions within that range.
Keep the issuable permissions within the permissions granted to the GitHub App, and write them as pairs of a permission name and a level.
Check the APIs each permission can use in GitHub's [Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps).

**In the issuable permissions and the permission limits, write the lowest level that is needed for each permission name.**
Writing `write` also allows a request for `read` of the same permission name.
Writing `write` for a permission that only needs reading makes it possible to request writes with that permission too.
Even if `metadata` is not written in the permission limit of an allowed caller, a token for a protected repository may include `metadata:read`, which GitHub adds.

The `write` level of the following permissions has a large impact, so grant it only when automation cannot do without it.

- **`workflows`**: Combined with `contents:write`, it can change the workflows of the repositories in the installation scope. A changed workflow can use the Secrets of that repository and the permissions of cloud IAM roles and the like that trust that repository, as far as branch and environment protection do not stop it
- **`administration`**: It can change the settings of a repository and delete it, change branch protection and rulesets, and add collaborators and deploy keys. If you guard repositories with branch protection and rulesets, do not grant this permission
- **`secrets`**: It cannot read the values of Secrets, but it can overwrite and delete them
- **`actions`**: It can trigger workflows, delete run logs, and change the customization of the `sub` of the OIDC JWT
- **`installation_repositories`**: It can add repositories to the installation scope and remove them
- **`repository_creation`**: It can use the APIs that create and fork repositories (other permissions may also be needed)

The issuable permissions are a safeguard against mistakes in the GitHub App permissions.
The GitHub App permissions can be changed on the GitHub screen alone, without a review.
The issuable permissions are a Terraform variable, so a change goes through a review and a Plan.
Even if a broad permission is granted to the GitHub App by mistake, GATES does not issue a permission the issuable permissions do not allow.

**The issuable permissions have no effect on signing that does not go through GATES.**
When someone signs with the KMS key directly, the GitHub App permissions themselves become the limit.
For this reason, grant the GitHub App only the permissions that are needed, even when the issuable permissions are narrow.

So that GATES can read repository policies, grant `Single file` as `Read-only` with `gates.yaml` as the only path.
Do not grant `Read and write`, because a `single_file:write` token could then change the repository policy.
Do not add paths, because adding one increases the files that can be read with the same signature.
GATES reads with the `Single file` permission, so `Read-only` on `Contents` is not a substitute.

Do not grant Organization permissions, Account permissions, or Enterprise permissions.
GATES does not issue them, so they cannot be used even if granted.
When the allowed owner is an organization, granting Organization permissions extends the permissions obtainable by signing that does not go through GATES to operations on the organization.

### 1.7 Limit the Principals That Can Sign in AWS

Responsible: operator

Being able to sign with the KMS key is the same as being able to authenticate as the GitHub App.
Anyone who can sign can create tokens within the GitHub App permissions, bypassing the authorization of GATES, the issuable permissions, and the list of protected repositories.
GATES is configured so that nothing other than the Lambda function can sign, but a principal with the following permissions in the AWS account can change the configuration and sign.

- Permission to change the key policy of the KMS key (`kms:PutKeyPolicy`)
- Permission to update the code or configuration of the Lambda function
- Permission to pass the Lambda execution role to another function (`iam:PassRole`)
- Permission to change the conditions for assuming the Lambda execution role (`iam:UpdateAssumeRolePolicy`)

These overlap with the permissions needed to apply GATES with Terraform, so they cannot be removed.
A principal that can update the configuration of the Lambda function can also change the issuable permissions, the list of protected repositories, and repository policy enforcement.
Limit the principals that can apply Terraform, and review changes.
GATES has no mechanism to detect and report unauthorized signing.

### 1.8 Guard Copies of the Private Key and the KMS Key

Responsible: operator

- After the import, do not keep a copy of the private key locally. The import command deletes the downloaded file, but it cannot delete what was copied to backups and the like
- If the deletion of a KMS key appears in a Terraform Plan, do not apply it. The key material of a deleted KMS key cannot be recovered

## 2. What GATES Protects

- **It does not hand out the private key**: The GitHub App private key cannot be taken out of KMS. No workflow, runner, or Lambda function holds the private key
- **It verifies the caller**: It verifies the signature and content of the OIDC JWT, and matches the caller against the allowed owner by the immutable owner ID
- **It does not issue beyond the request**: The token covers only the requested repositories and only the requested permissions (except `metadata:read`, which GitHub adds), and there is no way to cover all repositories
- **It denies the whole request if it includes a permission that is not allowed**: A request that includes even one permission that is not a Repository permission, or that the issuable permissions do not allow, is denied instead of being reduced to the allowed permissions. Even when the issuable permissions allow a higher level, the level issued is the requested one
- **It does not issue for a repository without a repository policy**: For every requested repository, it decides by the claim conditions and permission limits of the allowed callers in that repository's policy. A repository policy that is missing, is not a file, is too large, or has any mistake is treated as allowing no caller. When the policy cannot be read, GATES does not use content it read earlier and does not issue
- **It limits requests for protected repositories to allowed callers**: A request that includes a protected repository passes only when the OIDC JWT of the requesting job exactly matches all the claim conditions of one of the allowed callers, and every requested permission is within the union of the permission limits of the matched allowed callers. An allowed caller with a condition on a claim that is not in the OIDC JWT matches no request. A request that includes even one protected repository whose conditions are not met is denied as a whole, including the repositories that are not protected
- **A rename or re-creation does not remove protection**: It returns no token when a protected repository is renamed and requested by the new name, or when a repository deleted and re-created with the same name is requested. When an allowed caller's repository is renamed or re-created, requests from that repository do not match the allowed caller until the list is updated
- **It does not let the token that reads repository policies out**: The token obtained to read a repository policy has only the permission to read `gates.yaml`, appears in no response, log, or audit record, and GATES tries to revoke it after reading
- **It checks the issued token**: If the repositories and permissions of the token GitHub returned do not match the request, or a pair of repository ID and name of a covered repository contradicts the list of protected repositories, GATES does not return the token and tries to revoke it. It also does not return a token for a repository whose repository ID differs from the repository whose policy it read
- **It returns nothing it cannot confirm**: If any of verification, authorization, signing, or checking does not hold, it returns no token
- **It does not record credentials**: It writes the private key, OIDC JWTs, tokens, and temporary AWS credentials to neither audit records nor logs

## 3. Remaining Risks

### 3.1 Risks That Come with Repository Policies

- **GATES does not check changes to a repository policy**: Anyone who can write to the default branch can change it without being an Admin, and GATES does not check who made the change
- **Allowed writes can reach Secrets and cloud permissions**: A token for a request to which the repository policy allowed `contents:write` and `workflows:write` can reach, through the workflows of that repository, its Secrets and the cloud permissions that trust it
- **Claim conditions can narrow requests only so far**: An allowed caller with conditions only on `repository_id` and `repository` matches any request from that repository. A condition on `ref` for the default branch also matches jobs of `pull_request_target` and `workflow_run`, which a person creating a pull request can trigger
- **Repository policies can be read**: Anyone who can read the repository can read which repositories are written in the conditions of its allowed callers, and can choose a target for a route through an allowed caller
- **A change after the read is not reflected in that request**: Even if the repository policy changes after GATES read it, GATES decides that request by the old content
- **The token that reads repository policies can remain on GitHub**: It does not leave GATES, but if its revocation fails or the Lambda function stops partway, it remains valid on GitHub until it expires. What it can read is mainly `gates.yaml` and the target of a symbolic link placed there
- **Whether a repository is in the installation scope can be told**: A workflow of the allowed owner can tell, by the error code, a request for a repository outside the installation scope (`github_issuance_rejected`) from a request for a repository in the installation scope that its repository policy denied (`authorization_denied`). It cannot obtain the content of the repository policy
- **Even denied requests increase GitHub API calls**: GATES reads one file from GitHub for each requested repository, so one request consumes up to 12 calls of the installation's rate limit (5,000 or more per hour), and even a denied request consumes up to 11. If workflows of the allowed owner repeat denied requests, issuance for other workflows can stop

### 3.2 Other Risks

- **Right after a protected repository is renamed, tokens are issued on GitHub**: From the rename of a protected repository until the list is updated, GitHub issues a token for every request by the new name, and GATES tries to revoke it without returning it. A token whose revocation failed remains valid until it expires, without reaching the caller
- **There is no safeguard against reassignment of a repository ID**: GitHub does not state that it never reassigns a repository ID to another repository. If a repository with a reassigned ID has the same full name as an allowed caller, requests from that repository match the allowed caller
- **The list of protected repositories is not secret**: Anyone who can read the configuration of the Lambda function or the Terraform State and Plan can read which repositories are protected repositories and allowed callers, and can choose a target for a route through an allowed caller
- **Changing the list or a repository policy does not revoke issued tokens**: Even after a protected repository is added or an allowed caller is removed, tokens issued before that can be used until they expire, with the repositories and permissions they were issued with
- **Changes made with a token remain after the token is revoked**: Changed code and workflows, and added deploy keys, webhooks, and collaborators are not undone, however short the token lifetime is and even when the token is revoked at the end of the job
- **Revocation is not certain**: The action tries to revoke the token at the end of the job, but if that fails, or the runner is killed, the token can be used until it expires (one hour after issuance). During that time, it allows operations with the requested permissions on the requested repositories
- **Reuse of leaked credentials cannot be prevented**: A leaked OIDC JWT and leaked temporary AWS credentials may be usable to call GATES from outside the job until each expires. Detecting reuse of the same OIDC JWT and limiting the number of requests are candidates for the future
- **A grant remains after the key policy is restored**: A principal that was able to change the key policy can create a grant that allows it to sign with the KMS key. If you suspect this, check the grants with `aws kms list-grants --key-id <KMS key ARN>`, and revoke any grant you do not recognize with `aws kms revoke-grant --key-id <KMS key ARN> --grant-id <grant ID>`

## 4. What Auditing Can Trace

GATES leaves an audit record for every request that reaches the Lambda function.
An audit record contains the result and the reason for a failure, the calling repository, the workflow run ID, the triggering event, and the requested repositories and permissions.
The workflow run ID leads to the workflow run on GitHub.
The default retention period is 7 days, so extend it to fit your audit policy.
The keys of the records and the queries are in [Audit Records](audit-records.md).

Some things cannot be traced with the audit records of GATES.

- **Calls that IAM denied**: They do not reach the Lambda function, so investigate them with AWS CloudTrail. Assuming the IAM role is recorded by default, but invocations of the Lambda function are recorded only when the recording of CloudTrail data events is enabled
- **The origin of `pull_request_target` and `workflow_run`**: The ref and commit in these records are those of the default branch, and they do not always identify a single originating pull request or workflow run. Find the origin by following the workflow run ID on GitHub
- **Operations performed with a token**: An audit record covers only the requested repositories and permissions and the result of issuance. Find which operations were performed with a token in the records on GitHub

## 5. Further Reading

- [Security Design](../../design/security.md) (in Japanese): Trust boundaries, authorization conditions, handling of credentials, and the accepted risks with their reasons
- [Requirements](../../spec/requirements.md) (in Japanese): Requirements such as fail closed and protection of secrets, and the responsibilities of each role
- [Scope](../../spec/scope.md) (in Japanese): Candidates for the future, such as authorization per team, detection of OIDC JWT reuse, and rate limiting
- [Formal Models](../../../formal/README.md) (in Japanese): The models that formally verify the authorization and issuance rules and the acceptance rules of the OIDC JWT, and the scope of the verification
- [Alloy Models](../../../formal/alloy/README.md) (in Japanese): The scope in which the rules for protected repositories were checked, and what the models do not guarantee, such as reassignment of a repository ID and loading of the list of protected repositories
