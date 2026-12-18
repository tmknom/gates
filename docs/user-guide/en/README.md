# User Guide

This directory holds the documents for people who adopt GATES, operate it, and use it from workflows.
The tables are split by reader role, and each table lists the documents in reading order.
Every document assumes a deployment that enforces repository policies.

## Considering Adoption

| File | Contents |
|---|---|
| [GATES Overview](overview.md) | What GATES provides, how it works, the limits to know before adopting it, roles, the glossary, and what the operator prepares and the costs |
| [Security Considerations](security-considerations.md) | What users must protect, what GATES protects, the remaining risks, and what audits can trace |

## Using GATES from Workflows

| File | Contents |
|---|---|
| [Using GATES in Workflows](workflow-usage.md) | A minimal workflow, what to ask the operator and the repository administrators, the rules to follow, and how to use the token |
| [Action Reference](action-reference.md) | The format and validation of the action's inputs, the conditions for issuance, the requestable permissions, the outputs, and when the token is revoked |
| [Troubleshooting](troubleshooting.md) | A reference for looking up the cause and fix of an action failure from its annotation |

## Administering a Repository the Tokens Operate On

| File | Contents |
|---|---|
| [Repository Policy](repository-policy.md) | How to write the file that decides which requests get which permissions, and what to know before allowing requests |

## Operating GATES

Read these documents when you deploy GATES for the first time.

| File | Contents |
|---|---|
| [Deployment](deployment.md) | The steps from deploying GATES for the first time to checking the first issuance |
| [Release Verification](verify-release.md) | The steps to verify the release assets and the code of the deployed function |
| [Key Material Import](import-key-material.md) | The steps to import the GitHub App private key into a KMS key |

Read these documents after deployment, when a task comes up.

| File | Contents |
|---|---|
| [Operations](operations.md) | Changing the installation scope and the permissions, reviewing audit records, changing settings, and updating to a new release |
| [Key Rotation](rotate-key.md) | The steps to replace the GitHub App private key with a new key |
| [Stopping GATES](stop-issuance.md) | The steps to stop issuance or signing when abuse is suspected |

These are references to consult only where needed.

| File | Contents |
|---|---|
| [Protected Repositories](protected-repositories.md) | The format of the list of protected repositories, the mistakes that validation catches and those it does not, and the steps for changes and renames |
| [Audit Records](audit-records.md) | Where the audit records are, their main keys, and queries by purpose |
| [Operator Troubleshooting](troubleshooting-operator.md) | A reference for looking up, from the audit records and logs, the cause and fix of a failure that a workflow user reports |
| [Without Repository Policy Enforcement](without-policy-enforcement.md) | What changes in a deployment that does not enforce repository policies, what the operator does instead, and the steps to switch |
