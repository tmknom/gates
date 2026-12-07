# Design

## 概要

本ディレクトリでは、`docs/spec/` の要求と `docs/external/` の外部仕様を満たすための、GATES の設計文書を管理します。

## ドキュメント一覧

| ファイル | 内容 |
|---|---|
| [System Architecture](architecture.md) | コンポーネントの全体構成と処理の流れ、Lambda のアプリケーションの外の Bounded Context と語の意味 |
| [Domain Model](domain.md) | Lambda のアプリケーションが扱う概念の名前、意味、ルール、不変条件 |
| [Domain Strategy](domain-strategy.md) | 問題領域の Subdomain、アプリケーションの前提条件と境界の契約、戦略的な分類、中核的な知識 |
| [Security Design](security.md) | 信頼境界、認証・認可、資格情報の保護、失敗時の扱い |
| [OIDC JWT Profile](oidc-jwt-profile.md) | GATES 用 OIDC JWT の受理条件に共通する方針と、標準仕様の条項で GATES が当たる役割 |
| [OIDC JWT Claims](oidc-jwt-claims.md) | GATES 用 OIDC JWT の Claim の受理条件 |
| [OIDC JWT Signature](oidc-jwt-signature.md) | GATES 用 OIDC JWT の直列化、JOSE Header、Discovery、JWK の受理条件 |
| [Request and Response](request-response.md) | Lambda の Invoke の入出力の契約とエラーコード |
| [Lambda Design](lambda.md) | Lambda のコンポーネント、処理の流れ、外部連携、監査記録 |
| [YAML Formats](yaml-formats.md) | 保護対象の一覧とリポジトリポリシーの YAML の書式 |
| [AWS Infrastructure Design](aws-infrastructure.md) | Terraform で管理する AWS リソースの構成 |
| [GitHub Actions Design](github-actions.md) | Docker Action の入出力と処理手順 |
