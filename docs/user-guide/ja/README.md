# User Guide

本ディレクトリでは、GATES を導入し、運用し、ワークフローから使う人のための文書を管理します。
読者の役割ごとに表を分け、各表は読む順に並べています。
各文書は、リポジトリポリシーを適用するデプロイを前提に書いています。
各文書の英語訳は [User Guide (English)](../en/README.md) にあります。

## 導入を検討する

| ファイル | 内容 |
|---|---|
| [GATES Overview](overview.md) | GATES で得られるもの、仕組み、導入の前に知っておく制約、役割、用語、運用者が用意するものと費用 |
| [Security Considerations](security-considerations.md) | 利用者が守ること、GATES が守るもの、残るリスク、監査で追えること |

## ワークフローから使う

| ファイル | 内容 |
|---|---|
| [Using GATES in Workflows](workflow-usage.md) | 最小のワークフロー、運用者とリポジトリの管理者に頼むこと、守ること、トークンの使い方 |
| [Action Reference](action-reference.md) | Action の入力の書式と検証、発行の条件、要求できる権限、出力、トークンの失効の時機 |
| [Troubleshooting](troubleshooting.md) | Action の失敗の注釈から、原因と直し方を引くリファレンス |

## トークンで操作されるリポジトリを管理する

| ファイル | 内容 |
|---|---|
| [Repository Policy](repository-policy.md) | どの要求にどの権限を許すかを決めるファイルの書き方と、許す前に知っておくこと |

## GATES を運用する

初めてデプロイするときに読む文書です。

| ファイル | 内容 |
|---|---|
| [Deployment](deployment.md) | GATES を初めてデプロイし、最初の発行を確かめるまでの手順 |
| [Release Verification](verify-release.md) | 配布物と、デプロイした関数のコードを検証する手順 |
| [Key Material Import](import-key-material.md) | GitHub App Private Key を KMS Key にインポートする手順 |

デプロイの後に、作業が生じたときに読む文書です。

| ファイル | 内容 |
|---|---|
| [Operations](operations.md) | インストール対象と権限の変更、監査記録の確認、設定の変更、リリースの更新 |
| [Key Rotation](rotate-key.md) | GitHub App Private Key を新しい鍵に替える手順 |
| [Stopping GATES](stop-issuance.md) | 悪用が疑われるときに、発行や署名を止める手順 |

必要な箇所だけを引くリファレンスです。

| ファイル | 内容 |
|---|---|
| [Protected Repositories](protected-repositories.md) | 保護対象の一覧の書式、検証で止まる誤りと止まらない誤り、変更と改名の手順 |
| [Audit Records](audit-records.md) | 監査記録の在りか、主なキー、目的ごとのクエリ |
| [Operator Troubleshooting](troubleshooting-operator.md) | ワークフロー利用者から伝えられた失敗の原因と直し方を、監査記録とログから引くリファレンス |
| [Without Repository Policy Enforcement](without-policy-enforcement.md) | リポジトリポリシーを適用しないデプロイで変わること、運用者が代わりに守ること、切り替えの手順 |
