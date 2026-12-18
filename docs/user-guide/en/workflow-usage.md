# Using GATES in Workflows

This document shows workflow users how to write a workflow that operates on another repository with a token received from GATES.
All you add to a workflow is the `id-token: write` permission and one action step.

## 1. Minimal Workflow

The following workflow reads the repository `example-owner/repo-a` of the allowed owner `example-owner`.
Replace `<commit>` and the names after `secrets.` and `vars.` with the ones you received from the operator.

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
        uses: tmknom/gates/actions/issue-token@<commit>
        with:
          repositories: example-owner/repo-a
          permissions: contents:read
          role-arn: arn:aws:iam::${{ secrets.GATES_AWS_ACCOUNT_ID }}:role/${{ vars.GATES_ROLE_NAME }}
          function-name: ${{ vars.GATES_FUNCTION_NAME }}
          aws-region: ${{ vars.GATES_AWS_REGION }}
          audience: ${{ vars.GATES_AUDIENCE }}

      - name: Read repository
        env:
          GH_TOKEN: ${{ steps.gates.outputs.token }}
        run: gh api repos/example-owner/repo-a --jq .full_name
```

- **`id-token: write`**: Required for the action to receive an OIDC JWT. Give it only to the job that contains the action
- **`repositories`**: The repositories the token operates on. Separate multiple repositories with commas
- **`permissions`**: The permissions of the token. List `permission:level` pairs separated by commas (for example, `contents:write,pull_requests:read`). The permission names and levels you can write are in "Requestable Permissions" in the [Action Reference](action-reference.md)
- **`role-arn` through `audience`**: The connection information. Refer to GitHub Secrets and Variables instead of writing the values directly
- **`steps.gates.outputs.token`**: The token. Use it in later steps of the same job

When you run it, the `Read repository` step prints `example-owner/repo-a`.
At the end of the job, the `Post Issue token` step runs and revokes the token.

## 2. What to Arrange before Writing a Workflow

### 2.1 From the Operator

Before writing a workflow, get the following from the operator.

| What you get | Where you use it |
|---|---|
| The names of the Secret and Variables that hold the connection information | `role-arn`, `function-name`, `aws-region`, `audience` |
| The commit SHA of the action | `<commit>` in `uses` |
| The repositories in the installation scope | `repositories`. You cannot request a repository that is not among them. One request can list up to 10 |
| The available permissions (those granted to the GitHub App and allowed by the issuable permissions) | `permissions`. You cannot request a permission that is not among them |

The repository that holds the workflow must also belong to the allowed owner.
Also check with the operator that the connection information can be referenced from that repository.
Dependabot workflows cannot read GitHub Actions secrets, so if you use GATES in a Dependabot workflow, ask the operator to register the connection information as Dependabot secrets too.

### 2.2 From the Repository Administrators

**For each repository you request, you need permission from its repository administrator.**
Ask the repository administrator to add an allowed caller for the repository that holds the workflow to that repository's repository policy, and to include the permissions you need in its permission limit.
You need this even when you request the repository that holds the workflow itself.
A request made before the allowed caller is added, or a request that exceeds the permission limit, fails as a whole with `authorization_denied`, even when it requests other repositories together.

When you request a repository that the operator has made a protected repository, also ask the operator to add the same allowed caller to the list of protected repositories.
Check with the operator whether a repository is protected.

If an allowed caller has claim conditions besides `repository_id` and `repository`, a token is issued only when the workflow is triggered in a way that meets the conditions.

- **Branch (`ref`)**: Make the request from a workflow triggered by, for example, a push to the branch in the condition (main for `refs/heads/main`). The `ref` of a workflow triggered by `pull_request` is `refs/pull/<number>/merge` and does not match
- **Reusable workflow (`job_workflow_ref`)**: Call the reusable workflow written in the condition (usually one provided by the repository you request) with `uses` in a job. Use the same branch as the condition after `@` (`@main` if the condition has `@refs/heads/main`). Give `id-token: write` to the calling job and pass the secrets the reusable workflow requires. Copying the same steps into your own workflow does not match

```yaml
jobs:
  release:
    permissions:
      id-token: write
    uses: example-owner/repo-a/.github/workflows/release.yml@main
    secrets:
      GATES_AWS_ACCOUNT_ID: ${{ secrets.GATES_AWS_ACCOUNT_ID }}
```

## 3. Rules to Follow

### 3.1 Refer to the Action by Commit SHA

A tag or branch can later be changed to point to a different commit, so you could pull in a tampered action.
Refer to the commit of the same release as the GATES the operator deployed.
When the operator updates GATES, update the commit you refer to, to the one the operator gives you.
Refer to other actions, such as `actions/checkout`, by commit SHA in the same way.

### 3.2 Do Not Run Untrusted Code in a Job That Receives a Token

Any code in the job that receives a token can read the token and perform operations, including writes, with the token's permissions.
Because that job has `id-token: write`, code in the job can also obtain its own token, even one with permissions you did not request.
Run pull request code and artifacts of other workflows in a separate job that does not have `id-token: write`.

In the following example, pull request code runs only in the `test` job, and the `publish` job, which receives a token, runs only on a push to the default branch.
`publish` does not receive and run artifacts from `test`.

```yaml
name: Test and publish
on:
  pull_request:
  push:
    branches:
      - main

permissions: {}

jobs:
  test:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - run: make test

  publish:
    needs: test
    if: github.event_name == 'push'
    runs-on: ubuntu-latest
    permissions:
      id-token: write
    steps:
      - name: Issue token
        id: gates
        uses: tmknom/gates/actions/issue-token@<commit>
        with:
          repositories: example-owner/repo-a
          permissions: contents:read
          role-arn: arn:aws:iam::${{ secrets.GATES_AWS_ACCOUNT_ID }}:role/${{ vars.GATES_ROLE_NAME }}
          function-name: ${{ vars.GATES_FUNCTION_NAME }}
          aws-region: ${{ vars.GATES_AWS_REGION }}
          audience: ${{ vars.GATES_AUDIENCE }}

      - name: Read repository
        env:
          GH_TOKEN: ${{ steps.gates.outputs.token }}
        run: gh api repos/example-owner/repo-a --jq .full_name
```

**Jobs triggered by `pull_request_target` and `workflow_run` can receive a token even when a pull request from a fork started them.**
In these jobs, run neither the head code of the pull request nor the artifacts of the triggering workflow.

### 3.3 Request Only the Permissions the Job Needs

In `permissions`, write only the permissions the job uses, at the levels it uses.
Use `read` when the job only reads, and use `write` only for the permissions that need writes.
This reduces what the token can do if it leaks or if code in the job has been tampered with.
Changes made with a token are not undone, even though the token is short-lived and is revoked at the end of the job.

Every step of the same job can read every token, so splitting tokens by step does not split what can be done in the job.
Move work that needs no writes into a separate job that requests only read permissions.
Request the repositories and permissions used in the same job together in one action step.

## 4. Using the Token

Place each example in this section after the `Issue token` step of §1.

**Do not print even part of the token to the log.**
The action masks the token in logs, but a part cut out of it is not masked.

### 4.1 GitHub CLI

When you pass the token in `GH_TOKEN`, the GitHub CLI uses it for its API calls.

```yaml
      - name: Download a file
        env:
          GH_TOKEN: ${{ steps.gates.outputs.token }}
        run: |
          gh api -H "Accept: application/vnd.github.raw+json" \
            repos/example-owner/repo-a/contents/README.md > README.md
```

### 4.2 actions/checkout

Use `path` to specify a directory that does not overlap with the workflow's repository.
Set `persist-credentials: false` so that the token is not left in a file on the runner.
With the default `true`, the token is written to a file on the runner, and Git in every later step can use it.
Keep it `false` even when you push, and use `gh auth setup-git`, described next.

```yaml
      - name: Check out repo-a
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          repository: example-owner/repo-a
          token: ${{ steps.gates.outputs.token }}
          path: repo-a
          persist-credentials: false
```

### 4.3 Git

Use `gh auth setup-git` to make Git use the token through the GitHub CLI.
Do not put the token in the URL, as in `https://x-access-token:<token>@github.com/...`, because the token then remains in the `.git/config` of the cloned repository.

```yaml
      - name: Clone repo-a
        env:
          GH_TOKEN: ${{ steps.gates.outputs.token }}
        run: |
          gh auth setup-git
          git clone https://github.com/example-owner/repo-a.git
```

### 4.4 Writing and Multiple Permissions

The following example lists the pull requests of `example-owner/repo-a` and pushes a new branch.
Set `permissions` of the `Issue token` step of §1 to the following value.

```yaml
          permissions: contents:write,pull_requests:read
```

The `permissions` output of the action may be the requested `contents:write,pull_requests:read` with `metadata:read` added by GitHub (`contents:write,metadata:read,pull_requests:read`).

```yaml
      - name: List pull requests
        env:
          GH_TOKEN: ${{ steps.gates.outputs.token }}
        run: gh api repos/example-owner/repo-a/pulls --jq '.[].title'

      - name: Check out repo-a
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          repository: example-owner/repo-a
          token: ${{ steps.gates.outputs.token }}
          path: repo-a
          persist-credentials: false

      - name: Push a branch
        working-directory: repo-a
        env:
          GH_TOKEN: ${{ steps.gates.outputs.token }}
        run: |
          gh auth setup-git
          git config user.name "github-actions[bot]"
          git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
          git switch -c update-example
          date -u > example.txt
          git add example.txt
          git commit -m "Update example.txt"
          git push origin update-example
```

If you push with `persist-credentials: false` and without `gh auth setup-git`, Git has no credentials and fails.

### 4.5 What the Token Cannot Do

- **Operations with permissions and on repositories you did not request**: GitHub denies anything you did not include in the request, even if the permission is granted to the GitHub App or the repository is in the installation scope. How to fix a workflow from the denial response is in [Troubleshooting](troubleshooting.md)
- **Use in other jobs**: Even if you put the token in the job's `outputs`, GitHub does not pass masked values. Place an action step in each job that needs a token

## 5. When the Action Fails

The action shows the stage and cause of a failure in an `::error::` annotation.
Look up the fix in Troubleshooting from the annotation, and if you cannot fix it, report it to the operator.

## 6. Self-Hosted Runners

GitHub-hosted `ubuntu-latest` needs no preparation.
On a self-hosted runner, provide Linux and Docker, and allow network access to the following destinations.
The action does not run on Windows or macOS runners.

- **Building the image** (done in every job): Docker Hub and `proxy.golang.org`
- **Receiving the token**: The endpoint that provides the OIDC JWT (the destination in the environment variable `ACTIONS_ID_TOKEN_REQUEST_URL`), and the AWS STS and Lambda APIs of the `GATES_AWS_REGION` region
- **Revocation**: `api.github.com`

On a runner with many jobs, prepare Docker Hub authentication or a mirror in case you reach the Docker Hub pull rate limit.

## 7. References

- [Action Reference](action-reference.md): The format and validation of the action's inputs, the conditions for issuance, the outputs, and when the token is revoked
- [Security Considerations](security-considerations.md): Why you should not run untrusted code in the job that receives a token
- [GitHub — OpenID Connect reference](https://docs.github.com/en/actions/reference/security/oidc)
- [GitHub — Workflow syntax: permissions](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#permissions)
- [GitHub CLI — gh auth setup-git](https://cli.github.com/manual/gh_auth_setup-git)
- [actions/checkout](https://github.com/actions/checkout)
