# Protected Repositories

This reference shows operators the format of the list of protected repositories, the mistakes `make tf-plan` catches and the ones it does not, how many entries fit, and the procedures for changes and renames.
In a deployment with no protected repositories, leave `protected_repositories` as `repositories: []`; you do not need this document.

## 1. When to Protect a Repository

A repository policy can be rewritten by anyone who can write to the repository's default branch, and by a workflow that received a token with `contents:write` or `administration:write`.
Protect a repository that needs a restriction that even such a rewrite must not exceed, such as allowing only workflows on the main branch to write to it.
The operator holds the list of protected repositories as a GATES setting, so rewriting a repository policy does not change it.

A request for a protected repository passes only when all of the following allow it.

- The GitHub App permissions and the issuable permissions
- The permission limits of the allowed callers in the list of protected repositories that the request matches
- The repository policy of that repository. A protected repository also needs a repository policy

## 2. Format

Write the list in YAML in `protected_repositories` in `terraform/local/terraform.tfvars`.
Removing the variable stops `make tf-plan`, so write `repositories: []` even when you have no protected repositories.

```hcl
protected_repositories = <<-EOT
  repositories:
    # Shared platform
    - repository:
        id: "200"
        name: platform-infra
      policy:
        - claims:
            repository_id: "100"
            repository: example-owner/deploy-tools
            ref: refs/heads/main
          permissions:
            contents: write
            pull_requests: read
    # Allow no request
    - repository:
        id: "201"
        name: audit-records
      policy: []
EOT
```

| Key | What to write |
|---|---|
| `repository` | The protected repository. Write the repository ID in `id` and the repository name without the owner name in `name` |
| `policy` | The sequence of allowed callers of the protected repository. `[]` means that no request is allowed |
| `claims` | The claim conditions of the allowed caller. Write the repository ID of the caller repository in `repository_id` and the full name including the owner name in `repository`, and add other claim conditions to narrow the requests |
| `permissions` | The permission limit of the allowed caller. Write one or more pairs with the permission name as the key and the highest allowed level as the value. Use the permission names and levels in "Requestable Permissions" in the [Action Reference](action-reference.md) |

`policy` is written the same way as the `policy` of a repository policy.
What claim conditions mean, and which claims work as restrictions, are in [Repository Policy](repository-policy.md).
The `repository` of a protected repository and the `repository` in `claims` point to different repositories and are compared differently.

- **`repository` of a protected repository**: The repository GATES protects. `name` does not include the owner name and is compared with the name in the request case-insensitively
- **`repository` in `claims`**: The repository of the requesting workflow. It is the full name including the owner name and must match the value in the OIDC JWT exactly, including case

The following command prints the repository ID and the full name including the owner name, in this order.
Copy the output instead of writing from what the screen shows or from memory.

```bash
gh api repos/<owner name>/<repository name> --jq '[.id, .full_name] | @tsv'
```

```text
1296269	octocat/Hello-World
```

Follow these rules when writing the list.

- **Quote IDs**: Without quotes, as in `id: 200`, `make tf-plan` stops
- **Write claim values as strings**: A number such as `repository_id: 100`, or a value such as `yes`, `on`, `no`, or `off`, stops `make tf-plan` unless it is quoted. When in doubt, quote it
- **Quote names when in doubt**: A name that can be read as something other than a string, such as `123` or `true`, makes the Lambda function fail to initialize after the apply unless it is quoted. A name in the form of a date, such as `2001-12-14`, stops `make tf-plan` unless it is quoted
- **Use `policy: []` to allow no request**: Leaving the `permissions` of an allowed caller empty stops `make tf-plan`
- **A permission the issuable permissions do not allow is not issued even if it is in a permission limit**
- **Comments count toward the size**: The list goes into a Lambda environment variable as is, including comments, and also appears in the plan diff

## 3. What make tf-plan Catches

`make tf-plan` catches the following mistakes.

- A value that cannot be read as YAML
- Structural mistakes (a missing key, an unknown key, or a wrongly shaped value, such as writing `policy` as `key: value` instead of a `- ` sequence)
- A wrongly written ID
- Invalid characters in the name of a protected repository or in a permission
- Duplicate IDs or names of protected repositories
- `claims` without `repository_id` or `repository`
- A claim value that is not a string
- Duplicate allowed callers with exactly the same `claims` in the same protected repository
- Empty `permissions`
- Exceeding the size of the environment variables

**The following mistakes pass `make tf-plan`, and once applied, the Lambda function fails to initialize and returns no token for any request.**

- A permission limit has a pair that is not in "Requestable Permissions" (such as `members: read` or `contents: admin`)
- The same key appears twice in the same block (the top level, one protected repository, one `repository`, one allowed caller, one `claims`, or one `permissions`), such as writing `name` twice
- There is an anchor (`&`), an alias (`*`), a merge key (`<<`), a tag (such as `!!str`), or a `%TAG` line
- There is an unquoted name or permission that can be read as something other than a string (`name: 123`, `contents: true`)
- `claims` has an unquoted key that can be read as something other than a string, such as `1:` or `true:`
- There is a BOM, or a NEL (U+0085), LS (U+2028), or PS (U+2029) character

When initialization fails, every request fails with `the Lambda function returned FunctionError`.
Find the position of the mistake from the `initialization failed` line in the log by following [Operator Troubleshooting](troubleshooting-operator.md).

A wrong claim name or value that is valid as a format, such as writing `ref` as `refs` or mistyping a branch name, stops neither `make tf-plan` nor the initialization of the Lambda function.
The allowed caller simply stops matching any request, so after the apply, check that a workflow that meets the conditions gets a token.

## 4. How Many Entries Fit

The Lambda environment variables can total at most 4096 bytes, and a Japanese character takes 3 bytes.
When the total exceeds the limit, `make tf-plan` stops with an error that begins with `the environment variables of the Lambda function must total at most 4096 bytes as JSON`.

The number of protected repositories that fit depends on the length of the names, the number of allowed callers and claim conditions, and the comments.
Under the following assumptions, about 14 fit, and about 12 fit when one line of a `ref` condition is added to each.

- The name of each protected repository is 20 characters
- Each protected repository has one allowed caller, and its `claims` has only `repository_id` and `repository`. The full name is 31 characters
- The permissions take one line, and there are no comments

When you run out of room, limit the protected repositories to those that need a restriction that even people who can rewrite the repository policy must not exceed.

## 5. Changing the List

**Changing the list of protected repositories changes the authorization boundary: it changes which workflows can request a protected repository and with which permissions.**
Adding or removing a protected repository, adding or removing an allowed caller, changing a claim condition, and changing a permission limit all follow the same procedure.

1. Before you add a protected repository, remove an allowed caller, add a claim condition, change the value of a condition, or narrow a permission limit, find the workflows that request the protected repository with the "Requests for a Repository" query in [Audit Records](audit-records.md). A request that is no longer allowed fails as a whole even when it requests other repositories together, so ask the workflow users to fix their workflows, or add the repositories of those workflows to the allowed callers
2. Change `protected_repositories` in `terraform.tfvars`
3. Check that `make tf-plan` shows only a change to the environment variable `GATES_PROTECTED_REPOSITORIES` of `aws_lambda_function.gates`, and apply with `make tf-apply`. The plan diff shows the whole list, including comments
4. Run a workflow that receives a token from GATES and check that issuance succeeds
5. If you added an allowed caller, ask the repository administrator of the protected repository to add the same allowed caller to its repository policy. Tell the workflow users of the allowed caller which protected repository they can now request and the permission limit

Requests after the apply completes are judged with the new list.

**Changing the list does not revoke tokens already issued.**
Whether you added a protected repository or removed an allowed caller, tokens issued before then work with the repositories and permissions they were issued with until they expire (one hour after issuance).
When you change the list to stop abuse, also consider the measures that stop issuance or signing itself.

## 6. Renaming a Protected Repository

When a protected repository is renamed, issuance to it stops until you fix `name` in the list to the new name.
Requests with the new name result in `issuance_verification_failed`, and requests with the old name result in `authorization_denied` or `github_issuance_rejected`.
On every request with the new name, GitHub issues a token and GATES tries to revoke it, so keep the time between the rename and the update of the list short.

1. Agree on the time of the rename with the workflow users who request the protected repository
2. Rename the repository
3. Set `name` of the protected repository in the list to the new name and apply by following "Changing the List". Do not change `id`
4. Ask the workflow users to fix `repositories` to the new name

A repository re-created with the same name after a protected repository is deleted has a different repository ID.
Until you fix the list, requests for the re-created repository result in `authorization_denied` or `issuance_verification_failed` for every caller.
To protect it, look up the new repository ID and fix `id`. Otherwise, remove it from the list.

## 7. Renaming an Allowed Caller Repository

When an allowed caller repository is renamed, requests for the protected repository from workflows of that repository result in `authorization_denied` until you fix `repository` in `claims` in the list to the new full name.
When the name of the allowed owner changes, the `repository` of every allowed caller changes too, so fix them in the same apply as the change to `allowed_owner_name`.

1. Agree on the time of the rename with the workflow users of that repository
2. Rename the repository
3. Set `repository` in the `claims` of that repository's allowed caller in the list to the new full name, including case, and apply by following "Changing the List". Do not change `repository_id`. Also fix other claim conditions that contain the full name, such as `job_workflow_ref`. If the same repository is an allowed caller of several protected repositories, fix all of them

When an allowed caller repository is deleted and re-created with the same name, the new repository does not inherit the permission either, and its requests result in `authorization_denied`.
To allow it, look up the new repository ID and fix `repository_id`.

## 8. References

- [Repository Policy](repository-policy.md): What claim conditions mean, and how to choose claims that work as restrictions
- [Operator Troubleshooting](troubleshooting-operator.md): The `reason` of requests denied by the list of protected repositories, and how to read the log of an initialization failure
