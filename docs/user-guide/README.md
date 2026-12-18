# User Guide

本ディレクトリでは、GATES を導入し、運用し、ワークフローから使う人のための文書を管理します。
日本語の文書は [User Guide (Japanese)](ja/README.md) に、その英語訳は [User Guide (English)](en/README.md) に、同じファイル名で置いています。
読者の役割ごとに表を分け、各表は読む順に並べています。
各文書は、リポジトリポリシーを適用するデプロイを前提に書いています。

This directory holds the documents for people who adopt GATES, operate it, and use it from workflows.
The Japanese documents are in [User Guide (Japanese)](ja/README.md), and their English translations are in [User Guide (English)](en/README.md) under the same file names.

## 日本語

### 導入を検討する

| ファイル | 内容 |
|---|---|
| [GATES Overview](ja/overview.md) | GATES で得られるもの、仕組み、導入の前に知っておく制約、役割、用語、運用者が用意するものと費用 |
| [Security Considerations](ja/security-considerations.md) | 利用者が守ること、GATES が守るもの、残るリスク、監査で追えること |

### ワークフローから使う

| ファイル | 内容 |
|---|---|
| [Using GATES in Workflows](ja/workflow-usage.md) | 最小のワークフロー、運用者とリポジトリの管理者に頼むこと、守ること、トークンの使い方 |
| [Action Reference](ja/action-reference.md) | Action の入力の書式と検証、発行の条件、要求できる権限、出力、トークンの失効の時機 |
| [Troubleshooting](ja/troubleshooting.md) | Action の失敗の注釈から、原因と直し方を引くリファレンス |

### トークンで操作されるリポジトリを管理する

| ファイル | 内容 |
|---|---|
| [Repository Policy](ja/repository-policy.md) | どの要求にどの権限を許すかを決めるファイルの書き方と、許す前に知っておくこと |

### GATES を運用する

初めてデプロイするときに読む文書です。

| ファイル | 内容 |
|---|---|
| [Deployment](ja/deployment.md) | GATES を初めてデプロイし、最初の発行を確かめるまでの手順 |
| [Release Verification](ja/verify-release.md) | 配布物と、デプロイした関数のコードを検証する手順 |
| [Key Material Import](ja/import-key-material.md) | GitHub App Private Key を KMS Key にインポートする手順 |

デプロイの後に、作業が生じたときに読む文書です。

| ファイル | 内容 |
|---|---|
| [Operations](ja/operations.md) | インストール対象と権限の変更、監査記録の確認、設定の変更、リリースの更新 |
| [Key Rotation](ja/rotate-key.md) | GitHub App Private Key を新しい鍵に替える手順 |
| [Stopping GATES](ja/stop-issuance.md) | 悪用が疑われるときに、発行や署名を止める手順 |

必要な箇所だけを引くリファレンスです。

| ファイル | 内容 |
|---|---|
| [Protected Repositories](ja/protected-repositories.md) | 保護対象の一覧の書式、検証で止まる誤りと止まらない誤り、変更と改名の手順 |
| [Audit Records](ja/audit-records.md) | 監査記録の在りか、主なキー、目的ごとのクエリ |
| [Operator Troubleshooting](ja/troubleshooting-operator.md) | ワークフロー利用者から伝えられた失敗の原因と直し方を、監査記録とログから引くリファレンス |
| [Without Repository Policy Enforcement](ja/without-policy-enforcement.md) | リポジトリポリシーを適用しないデプロイで変わること、運用者が代わりに守ること、切り替えの手順 |

## English

### Considering Adoption

| File | Contents |
|---|---|
| [GATES Overview](en/overview.md) | What GATES provides, how it works, the limits to know before adopting it, roles, the glossary, and what the operator prepares and the costs |
| [Security Considerations](en/security-considerations.md) | What users must protect, what GATES protects, the remaining risks, and what audits can trace |

### Using GATES from Workflows

| File | Contents |
|---|---|
| [Using GATES in Workflows](en/workflow-usage.md) | A minimal workflow, what to ask the operator and the repository administrators, the rules to follow, and how to use the token |
| [Action Reference](en/action-reference.md) | The format and validation of the action's inputs, the conditions for issuance, the requestable permissions, the outputs, and when the token is revoked |
| [Troubleshooting](en/troubleshooting.md) | A reference for looking up the cause and fix of an action failure from its annotation |

### Administering a Repository the Tokens Operate On

| File | Contents |
|---|---|
| [Repository Policy](en/repository-policy.md) | How to write the file that decides which requests get which permissions, and what to know before allowing requests |

### Operating GATES

Read these documents when you deploy GATES for the first time.

| File | Contents |
|---|---|
| [Deployment](en/deployment.md) | The steps from deploying GATES for the first time to checking the first issuance |
| [Release Verification](en/verify-release.md) | The steps to verify the release assets and the code of the deployed function |
| [Key Material Import](en/import-key-material.md) | The steps to import the GitHub App private key into a KMS key |

Read these documents after deployment, when a task comes up.

| File | Contents |
|---|---|
| [Operations](en/operations.md) | Changing the installation scope and the permissions, reviewing audit records, changing settings, and updating to a new release |
| [Key Rotation](en/rotate-key.md) | The steps to replace the GitHub App private key with a new key |
| [Stopping GATES](en/stop-issuance.md) | The steps to stop issuance or signing when abuse is suspected |

These are references to consult only where needed.

| File | Contents |
|---|---|
| [Protected Repositories](en/protected-repositories.md) | The format of the list of protected repositories, the mistakes that validation catches and those it does not, and the steps for changes and renames |
| [Audit Records](en/audit-records.md) | Where the audit records are, their main keys, and queries by purpose |
| [Operator Troubleshooting](en/troubleshooting-operator.md) | A reference for looking up, from the audit records and logs, the cause and fix of a failure that a workflow user reports |
| [Without Repository Policy Enforcement](en/without-policy-enforcement.md) | What changes in a deployment that does not enforce repository policies, what the operator does instead, and the steps to switch |
