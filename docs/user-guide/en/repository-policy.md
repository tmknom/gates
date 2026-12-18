# Repository Policy

For administrators of repositories that GATES tokens operate on, this document describes how to write the repository policy, which decides which workflows get which permissions, and what to know before allowing requests.
In a GATES that the operator deployed without repository policy enforcement, this file is not read and restricts nothing.
If the operator has told you that the deployment does not enforce repository policies, ask the operator to make your repository a protected repository.

## 1. What the Repository Policy Decides

GATES reads the repository policy of a repository on every request for that repository.
It issues a token that includes the repository only when the requesting job satisfies the claim conditions of an allowed caller in the repository policy and requests within the permissions allowed to that allowed caller.

- **Without the file, no request gets a token**: A request that includes a repository without a repository policy is denied from any workflow. The same applies when a workflow of the repository requests its own repository
- **It does not exceed the other settings**: Even if the repository policy allows a request, the request does not pass unless the GitHub App permissions, the issuable permissions, the installation scope, and the operator's list of protected repositories allow it
- **If any one is not allowed, the whole request is denied**: When several repositories are requested at once, the whole request fails if the repository policy of any one of them does not allow it
- **Changing it does not revoke issued tokens**: Even after you remove an allowed caller or narrow the permissions, a token issued before that can be used with the permissions it was issued with, until the revocation that the action tries at the end of the job succeeds or the token expires (one hour after issuance)

## 2. Writing the File

Place the file at `gates.yaml` in the root of the repository on the default branch.
It takes effect from the requests made after it reaches the default branch.
Files on other branches and files with other names, such as `gates.yml`, are not read.

The following example allows the workflows of the `tmknom/deploy-tools` repository up to `contents:read` and `pull_requests:write`.

```yaml
version: v1alpha1
policy:
  # Shared build platform
  - claims:
      repository_id: "100"
      repository: tmknom/deploy-tools
    permissions:
      contents: read
      pull_requests: write
```

To allow no request, leave `policy` empty.
An empty file is treated as invalid and the result is also a denial, but write `policy: []` so that it can be told apart from a mistake.

```yaml
version: v1alpha1
policy: []
```

| Key | What to write |
|---|---|
| `version` | The format version. Write `v1alpha1` |
| `policy` | The sequence of allowed callers. `[]` means that no request is allowed |
| `claims` | The claim conditions of the allowed caller. Write each claim name as a key and the value to match as its value. `repository_id` and `repository` are required |
| `permissions` | The permission limit allowed to that allowed caller. Write one or more pairs, each with a permission name as the key and the highest level to allow as the value |

When a GATES release changes the format, the Upgrade notes in its release notes give the new `version` value and how to rewrite the file, and after the deployment is updated to that release, a file that has not been rewritten is treated as invalid.

### 2.1 Claim Conditions

An allowed caller matches a request only when every pair in `claims` matches a claim in the OIDC JWT of the requesting job.
`repository_id` and `repository` are required conditions that identify the repository of the requesting job, and adding conditions on other claims narrows the requests that match.
Write each claim value exactly as the string in the OIDC JWT.
There are no patterns, no prefix matching, and no case-insensitive matching.

- **`repository_id`**: The repository ID of the caller repository. Enclose it in quotes
- **`repository`**: The full name of the caller repository, including the owner name. Write it with the same letter case as shown on GitHub
- **Other claims**: Write them with the names and values in GitHub's [OpenID Connect reference](https://docs.github.com/en/actions/reference/security/oidc). "Choosing Claims" describes which claims work as restrictions
- **An allowed caller with a claim that is not in the OIDC JWT, or a claim whose value is not a string, matches no request**: This covers a misspelled name, a claim the job does not use (such as `environment` for a job that does not reference an environment), and numeric claims (`exp`, `iat`, `nbf`)

The following command prints the repository ID and the full name of the caller repository, in this order.
Copy the output instead of writing them from what a screen shows or from memory.

```bash
gh api repos/<owner name>/<repository name> --jq '[.id, .full_name] | @tsv'
```

```text
1296269	octocat/Hello-World
```

You can write the same repository in several allowed callers with different conditions.
When several allowed callers match a request, the permission limit is their union, and the request is allowed if every requested permission is within the permission limit of one of the matched allowed callers.
In the following example, any workflow of `tmknom/deploy-tools` can request `contents:read`, and a workflow on the main branch can request `contents:read` and `pull_requests:write` together.
A request for `pull_requests:write` from a workflow on a branch other than main is denied.

```yaml
version: v1alpha1
policy:
  - claims:
      repository_id: "100"
      repository: tmknom/deploy-tools
    permissions:
      contents: read
  - claims:
      repository_id: "100"
      repository: tmknom/deploy-tools
      ref: refs/heads/main
    permissions:
      pull_requests: write
```

### 2.2 Rules

Follow these rules when you write the file.

- **Use the permission names and levels listed in "Requestable Permissions" of the [Action Reference](action-reference.md)**: Write `pull_requests`, not the display name on the settings page of the GitHub App (such as `Pull requests`)
- **For each permission name, write the lowest level that is needed**: Writing `write` also allows a request for `read` of the same permission name
- **Enclose a value that consists only of digits in quotes**: Write it as `repository_id: "100"`. The same applies to the value of a claim that is a digits-only string in the OIDC JWT, such as `run_attempt`, and an unquoted number is invalid
- **Enclose keys and values that can be read as something other than a string in quotes**: Values such as `true`, `yes`, `on`, and `null`, and keys in `claims` such as `1:` and `true:`, are invalid when written without quotes. When in doubt, quote
- **Write a claim with an empty string as `""`**: `environment: ""` matches only a claim whose value is an empty string. `environment:` with no value is invalid
- **Do not use YAML features such as anchors**: Anchors (`&`), aliases (`*`), merge keys (`<<`), tags (such as `!!str`), duplicate keys, and multiple documents (separated by `---`) are invalid
- **Do not write an allowed caller with exactly the same `claims` twice**: Entries that differ only in the order of keys are also invalid as duplicates. To add permissions, write them in the `permissions` of the same allowed caller
- **Keep the file within 64 KiB**

The result depends on the kind of mistake.

- **Format error**: Any single one invalidates the whole file, including the allowed callers that are written correctly, and requests from every caller are denied. A missing `version` and anything that breaks the rules above fall under this
- **Wrong claim name or value**: The format is valid, so only that allowed caller stops matching requests, and the other allowed callers still work. This is hard to notice, so follow "Checking the File" to confirm that a token is issued under the conditions you wrote

## 3. Choosing Claims

A claim condition can narrow requests only for claims whose values cannot be chosen by the people who can run workflows in the caller repository.
A claim whose value they can choose is no restriction even when written as a condition, because they can make a request that satisfies it.

### 3.1 Claims That Restrict Requests

The following conditions can narrow requests when combined with branch protection or environment protection rules.

- **`ref` (a protected branch)**: `ref: refs/heads/main` matches only requests from workflows on that branch. Unless that branch is protected in the caller repository so that only reviewed code reaches it, anyone who can write to it can place a workflow on that branch. The `ref` of a job triggered by `pull_request_target` or `workflow_run` is also the default branch, and such a job can be triggered just by creating a pull request. Do not run pull request code in these jobs. To narrow requests, combine it with a condition on `event_name` to exclude these events
- **`job_workflow_ref` (a reusable workflow of this repository)**: In a job of a reusable workflow, `job_workflow_ref` gives the path and ref of the called reusable workflow (`tmknom/app/.github/workflows/release.yml@refs/heads/main`). When the caller repository calls a reusable workflow of this repository, the part after `@` is decided by the value the calling workflow writes in `uses`: `refs/heads/<branch>` for a branch, `refs/tags/<tag>` for a tag, and the SHA itself for a commit SHA. For the ref in the condition, write a branch that is protected in this repository. If you write an unprotected branch, anyone who can write to that branch can have callers run a reusable workflow that has not been reviewed
- **`job_workflow_sha`**: The commit SHA of the reusable workflow file. It also matches jobs of other workflows in the same commit, so combine it with `job_workflow_ref`. It must be updated every time the reusable workflow changes
- **`environment` (an environment with protection rules)**: Matches only jobs that passed the protection rules of the environment (required reviewers, branch restrictions). The administrator of the caller repository sets the protection rules, and by default administrators can bypass them, so configure the environment not to allow the bypass. In a private repository, required reviewers and branch restrictions are unavailable on some plans, and on those plans a condition on `environment` is no restriction. When a workflow references an environment that does not exist, an environment without protection rules is created, so the name of an environment without protection rules is no restriction

To narrow requests with `job_workflow_ref`, place the reusable workflow in this repository, the one the token operates on.
The people who can change the content of the reusable workflow are those who can write to this repository, the same people who can change the repository policy, so the token is used only within the processing this repository decided, without adding anyone to trust.
A workflow that calls a reusable workflow cannot insert steps into its jobs.
However, if the reusable workflow embeds `inputs` directly in `run`, the calling workflow can inject its own processing.
Pass `inputs` through `env` and use them as shell variables.

To let other repositories call a reusable workflow in a private repository, allow access from repositories of the same owner under Access in Settings → Actions → General of that repository.
With this setting, only private repositories of the same owner can call it.

### 3.2 Claims That Do Not Restrict Requests

The following claims are no restriction even when written as conditions.

- **`workflow_ref` and `job_workflow_ref` of a job triggered by `pull_request`**: `workflow_ref` becomes `...@refs/pull/<number>/merge`, and the `job_workflow_ref` of a job that does not go through a reusable workflow, or of a job that calls a reusable workflow of the same repository by a relative path, has the same ref. The person who created the pull request can change the content of that workflow
- **`sub`**: The administrator of the caller repository can change its format
- **`workflow`**: The name of the workflow, chosen by whoever writes the workflow
- **`head_ref`**: The name of the pull request branch, chosen by whoever creates the pull request

`event_name` can tell `pull_request` from `pull_request_target`, but it alone cannot limit whose code runs in the job.
Use it in combination with another condition such as `ref`.

### 3.3 Finding the Claim Values

You can write the values for the conditions from the claim descriptions in GitHub's [OpenID Connect reference](https://docs.github.com/en/actions/reference/security/oidc).
To check the actual values, ask the workflow user to make one request from that workflow and give the `request_id` in the annotation to the operator, who can then look up the claim values of that job in `claims_set` of the audit record.
`claims_set` is recorded even for a denied request.

## 4. Before Allowing Requests

### 4.1 Anyone Who Can Write to the Default Branch Can Change What Is Allowed

Anyone who can write to the default branch can change the repository policy.
They do not need to be an Admin of the repository, and GATES does not check who made the change.
Those who can change it can also remove claim conditions.
For a condition that must not be removed, ask the operator to write it in the list of protected repositories.
To limit who can change the file, use the following GitHub features.

- **Branch protection or rulesets**: Forbid direct pushes to the default branch and require pull request reviews
- **CODEOWNERS**: Write a line for `/gates.yaml` in the CODEOWNERS file to set its code owners, and require code owner review with branch protection or rulesets. A pull request that changes this file then cannot be merged into the default branch until a code owner approves it

Using branch protection and CODEOWNERS in a private repository of a user account requires GitHub Pro.
For repositories of an organization too, some features are unavailable on some plans.
On a plan without them, limiting who has write permission is the way to guard the repository policy.

If you place a symbolic link at `gates.yaml` and its target is a file, the content of the target is read as the repository policy.
Anyone who can change the target can also change the repository policy, so do not make the file a symbolic link.

### 4.2 Allowing `contents:write` Is the Same as Allowing Everything

**If you allow `contents:write` to an allowed caller, a token obtained with a request that matches that allowed caller can change the repository policy and allow other permissions to that allowed caller, even if you wrote claim conditions.**
Allowing `contents:write` is therefore equivalent to allowing every permission on this repository, within what GATES can issue.
The same applies to `administration:write`, because adding a collaborator or removing branch protection makes it possible to write to the default branch.

Branch protection does not necessarily stop this change either.
For a repository that needs a limit that even this change cannot exceed, ask the operator to add it to the list of protected repositories.
The operator holds the list of protected repositories as a GATES setting, and changing the repository policy does not change it.

### 4.3 People Who Can Run Workflows in the Caller Repository

With an allowed caller that has only `repository_id` and `repository`, the people who can run workflows in the caller repository can use everything allowed to that allowed caller, including through workflows run from branches and pull requests.
Before allowing, check who can run workflows in the caller repository, and to narrow the scope, add the conditions in "Choosing Claims".

### 4.4 The File Can Be Read and Copied

Anyone who can read this repository can read the repository policy.
It is not secret information, but it gives a clue to which workflows of which repositories lead to this repository.

When a new repository is created by copying the content of this repository, such as by generating it from a template, the repository policy is copied too, and the new repository has the same allowed callers and allows the same requests.
The administrator of the copied repository checks whether to keep the repository policy.

## 5. When the Caller Repository Is Renamed or Re-created

When the caller repository is renamed or its owner name changes, requests from that repository are denied until you update `repository` to the new full name.
`repository_id` does not change, so leave it as it is.
Also update the other claim conditions that contain the full name of the caller repository (such as a `job_workflow_ref` that points to a reusable workflow of the caller repository).

When the caller repository is deleted and re-created with the same name, the new repository has a different repository ID and does not inherit what was allowed.
To allow it, look up the new repository ID with the command in "Claim Conditions" and update `repository_id`.

If several repositories write the same repository in the conditions of their allowed callers, update the repository policy of each.
If the administrator of the caller repository announces the time of the rename in advance, the administrators of the repositories that allow it can update at the same time, which shortens the period of denials.

## 6. Checking the File

GATES does not show where a mistake in the file is, so check the following before and after a change.

1. Before the file reaches the default branch, review it against "Rules". In particular, watch for a missing `version`, unquoted digits-only values, permission names written as display names, a `repository` that is not a full name, differences in letter case, duplicate keys, and an empty file
2. After the file reaches the default branch, confirm that it is on the default branch and can be read as a file. If the command prints `file`, the location is correct

    ```bash
    gh api repos/<owner name>/<repository name>/contents/gates.yaml --jq .type
    ```

3. Ask the workflow user of the allowed caller to request only this repository from a workflow that satisfies the conditions, and confirm that a token is issued. Also confirming that a workflow that does not satisfy the conditions is denied shows that the conditions work

Even when a workflow user's request fails with `error code "authorization_denied"`, the annotation does not tell what the repository policy did not allow.
To learn the reason, ask the workflow user to give the `request_id` in the annotation to the operator.
From the audit record, the operator can tell the reason for the denial apart: the file is missing or invalid, the request exceeds the permission limit, `repository_id` and `repository` match but another condition is not satisfied, or only one of `repository_id` and `repository` matches (a clue to a rename or a re-creation).
The audit record does not contain the content of the repository policy either.

## 7. References

- [GitHub — OpenID Connect reference](https://docs.github.com/en/actions/reference/security/oidc)
- [GitHub — Using OpenID Connect with reusable workflows](https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/oidc-with-reusable-workflows)
- [GitHub — Managing GitHub Actions settings for a repository](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository)
- [GitHub — Deployments and environments](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments)
- [GitHub — Managing environments for deployment](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)
- [GitHub — About protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches)
- [GitHub — About rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets)
- [GitHub — About code owners](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners)
- [GitHub — GitHub's plans](https://docs.github.com/en/get-started/learning-about-github/githubs-plans)
- [GitHub — Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
