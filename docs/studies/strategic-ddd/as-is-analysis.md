# As-Is Analysis

Strategic DDD の導入にあたって行った As-Is Analysis の記録です。
Lambda のアプリケーションが、問題領域の知識をどのモデル、責務、境界、依存で実現しているかを、対象のリビジョンについて残します。
本ドキュメントは分析の記録であり、現在有効な定義ではありません。
理想像と改善の方式は扱いません。

## Basis

| 項目 | 内容 |
|---|---|
| 対象のリビジョン | `2798bd9daebba681cf7a6edf3ff852fc492f9fe5` |
| 分析の対象 | Lambda のアプリケーション（`main.go`、`internal/`）と、その境界の契約 |
| 対象外 | Docker Action、Terraform、リリースのワークフローの内部の構造。[Domain Strategy](../../design/domain-strategy.md) が前提条件と境界の契約として扱う領域である |
| 入力 | [Domain Discovery](domain-discovery.md)、Domain Strategy、[Domain Model](../../design/domain.md)、[Lambda Design](../../design/lambda.md)、[Security Design](../../design/security.md) |

分析の深さは、領域ごとに変えました。

| 深さ | 対象 | 方法 |
|---|---|---|
| 規則と不変条件の実装箇所まで | 委譲の認可と、発行と照合に当たる package（`authz`、`permission`、`allowedcaller`、`protected`、`repositorypolicy`、`strictyaml`、`tokenissuer`、`github` の発行と発行結果） | 本体のコードを読み、発行処理を入力から応答まで追った |
| モデルと境界まで | `handler`、`audit`、`config`、`authn` の入口、`main.go` | 公開する操作と依存を読んだ |
| 全体の把握まで | `authn` の JOSE と鍵の取得、`signer`、`github` の Installation、取得、失効 | package の依存、行数、Domain Discovery の調査の結果を使った |

package の依存は `go list`、依存の制約は golangci-lint の設定（`scripts/golangci-lint/.golangci.yml`）、変更の履歴は `git log` から取得しました。
テストと lint は実行していません。
lint が Pull Request で実行されないことは、リポジトリの案内（`llms.txt` の Tooling）によります。

## Current Model

### 発行処理の流れ

発行処理は、次の順に進みます。
括弧の中は、判定を持つ箇所です。

1. Payload の形式検証（`request.Validate`）。発行要求と未検証の GATES 用 OIDC JWT を取り出す
2. 認証（`authn.Verifier.Authenticate`）。Caller と署名検証済みの Claims Set を確定する
3. 事前認可（`authz.Authorize`）
4. 署名と Installation の解決（`tokenissuer.TokenIssuer` が `signer` と `github.Client` を呼ぶ）
5. 適用時だけ、ポリシー読み取り許可の確定（`authz.GrantPolicyRead`）、ポリシー読み取りトークンの発行と照合、リポジトリポリシーの取得、失効（`tokenissuer` の `readRepositoryPolicies`）
6. 発行許可の確定（`authz.Grant` か `authz.GrantWithRepositoryPolicies`）
7. 発行と照合（`tokenissuer` の `issue`、`verify`）。照合に失敗すれば失効を試みる
8. 監査記録の出力と応答（`handler.Handler.Handle`）

手順 1 から 3 と 8 は `handler` が、手順 4 から 7 は `tokenissuer` が進めます（`internal/handler/handler.go` の 102 行から 123 行、`internal/tokenissuer/token_issuer.go` の 62 行から 130 行）。
手順 5 と 6 の認可の確定は、`tokenissuer` が `Authorization` という interface を通して `handler` へ呼び戻し、`handler` が `authz` の関数を呼びます（`internal/tokenissuer/token_issuer.go` の 37 行から 44 行、`internal/handler/issuance_authorization.go`）。

### 概念の表現

Domain Model の概念が、コードでどう表現されているかです。

| 概念 | 表現 | 状態 |
|---|---|---|
| 発行要求、Permissions、完全名 | `request.TokenRequest`、`permission.Permissions`、`repository.FullName`。非公開のフィールドと、不変条件を確かめる構築関数 | 明示的。INV-001 と INV-002 を構築の時点で確かめる |
| Caller | `caller.Caller`。構築関数を呼べる package を lint で `authn` に限る | 明示的。認可で使うのは Owner ID だけで、ほかの値は監査記録だけが使う（`internal/authz/authorize.go` の 23 行） |
| 署名検証済みの Claims Set、文字列の Claim の集合 | `claimsset.SignatureVerified`、`stringclaims.StringClaims`。前者だけが後者を作れ、`authz` は後者だけを受け取る | 明示的。import できる package を lint で限る |
| 許可権限、発行上限、権限の上限、水準の包含 | `permission` の非公開の表、`IssuablePermissions`、`Limit`、`UnionContains` | 明示的。一つの package に集まる |
| 許可 Caller、許可 Caller の集合、判定結果 | `allowedcaller.Set`、`allowedcaller.Verdict` | 明示的。照合の規則（RULE-017）は一か所にある。値は YAML の節からしか作れない（[許可 Caller のモデルと書式の読み取りの結合](#許可-caller-のモデルと書式の読み取りの結合)） |
| Claim の条件 | `allowedCaller` の中の、`repository_id` の値、`repository` の値、残りの組（`strictyaml.ClaimConditionPair` の列） | 独立した型がない。必須の 2 つの組を欠く値を作れない形にはなっている |
| 保護対象の一覧 | `protected.Repositories`。発行前の判定（`Authorize`）と発行後の照合（`Verify`）を持つ | 明示的。対になる二つの判定が一つの型にある |
| リポジトリポリシー、取得の結果 | `repositorypolicy.FetchResult`。文書の読み取りと判定は `FetchResult.Authorize` の中で行う | 取得の結果は明示的。リポジトリポリシーそのものの型は公開されず、読み取りと判定が一つの操作になっている |
| 発行許可、ポリシー読み取り許可 | `authz.TokenGrant`、`authz.PolicyReadGrant`。`authz` の確定の関数でしか作れない | 明示的。INV-011 と INV-020 を確定の関数が単独で守る |
| Installation | `authz.Installation`。有効性（RULE-011）は `verifyUsableBy` | 明示的。`authz` にある |
| 発行結果、実効対象、対象の選び方 | `github.IssuanceResult`、`github.EffectiveRepository`、`github.RepositorySelection`。項目ごとに、読み取れたかを添える | 明示的。`github` にあり、発行応答の JSON からしか作れない |
| 返却可能な発行結果、照合済みのポリシー読み取りトークン | `tokenissuer.ReturnableIssuanceResult`、`tokenissuer.verifiedPolicyReadToken`。照合の関数でしか作れない | 明示的。INV-012 と INV-019 を `internal/tokenissuer/verify.go` が確かめる |
| 資格情報 | `request.UnverifiedOIDCJWT`、`github.AppJWT`、`github.InstallationAccessToken`、`github.PolicyReadToken`。値を取り出せる package を lint で限る | 明示的 |
| 失敗の種別 | package ごとの sentinel error と、`handler` の対応表 | 単一の表現がない（[失敗の種別の表現の分散](#失敗の種別の表現の分散)） |
| 拒否の理由 | 各 package がエラーの文言として組み立て、`handler` が監査記録に書く（`internal/handler/audit_result.go` の 16 行） | 暗黙的。文言に含めない値の規則は、文言を作る箇所ごとに守る |
| 発行処理と、その段階 | `handler` と `tokenissuer` の手続きの順序 | 暗黙的。Domain Model の Lifecycle の状態に当たる型はない |
| 上限の重なり | `authz.Authorize` の条件の並びと、確定の関数の中の繰り返し | 暗黙的。「どの上限も条件を加えるだけ」は、条件をすべて連言で判定する書き方で成り立っている |
| 監査記録 | `audit.Record`、`audit.Result` | 明示的。資格情報の型を import できないよう lint で限る |

### 言語

コードの名前は Domain Model の英語名に従っています（Documentation Policy の Concept Names and domain.md）。
Domain Discovery が挙げた語の点は、コードにもそのまま現れます。

- `allowedcaller.Set.Authorize` の引数は文字列の Claim の集合と Permissions で、`caller.Caller` を受け取らない（`internal/allowedcaller/authorize.go` の 32 行）。「Caller が許可 Caller に当たる」の判定に、Caller の値は使われていない
- `tokenissuer` という名前の部品が、認可の確定の呼び出し、リポジトリポリシーの取得、照合、失効を進める。名前が指す発行は、その一部である
- 鍵管理の語の食い違い（Domain Discovery）は、Lambda のコードにはない

## Model Areas and Boundaries

### 文書が定める境界

Domain Model は、Lambda の中に **認証** と **発行** の二つの Bounded Context を定めます。
発行は、Issuer と GATES 用 Audience を除くすべての概念を含みます。
Lambda Design は、七つの論理コンポーネントを定め、package への一対一の対応を求めません。

### コードの領域

コードの package を、扱う意味でまとめると、次の領域になります。
名前は分析のための仮称です。

| 領域 | package | 目的と主要な知識 | 境界の状態 |
|---|---|---|---|
| 要求の受理 | `request` | Payload の形式検証（INV-001、INV-002、RULE-013） | 明確。通信と外部ライブラリを持たない |
| 認証 | `authn`、`caller`、`claimsset`、`stringclaims` | JWT の受理条件と Caller の確定（RULE-004、RULE-006、INV-005、INV-009） | 明確で、文書の認証と一致する。Caller と Claims Set の作成と利用を lint で限る。領域の中に、標準仕様に沿う検証と GitHub に固有の解釈の区切りはない |
| 認可の判定 | `authz`、`permission`、`allowedcaller`、`protected`、`repositorypolicy` | 認可条件と許可の確定（RULE-010、RULE-011、RULE-015、RULE-016、RULE-017、INV-011、INV-015 から INV-018、INV-020） | 判定は通信を持たない（lint）。`protected` は発行後の照合（INV-012 の一部）も持ち、`authz` は Installation の有効性も持つ |
| 書式の読み取り | `strictyaml` | YAML の受理範囲。権限の上限、Repository ID、Claim の条件の読み取り | YAML のライブラリを使える唯一の package（lint）。ドメインの値の package を参照し、認可の判定の領域と相互に型を使う |
| 発行の遂行 | `tokenissuer`、`github`、`signer`、`revocation` | 署名、Installation の解決、発行、照合、取得、失効（INV-010、INV-012、INV-014、INV-019） | `tokenissuer` は通信を持たない（lint）。照合の規則と、手順の進行と、時間の予算が `tokenissuer` に同居する |
| 進行、応答、監査 | `handler`、`audit`、`errorcode` | 手順の順序、失敗の種別からエラーコードへの対応、応答の形、監査記録 | `audit` の依存を lint で限る。`handler` はほぼすべての package を参照する |
| 固定設定 | `config`、`main` | 環境変数の読み込みと、部品の組み立て | 明確。値の検証は各値の構築関数が持つ |
| 共有する値 | `repository`、`githubid`、`credential`、`nonzero` | 名前と ID の形式と比較（RULE-002、RULE-005）、資格情報を伏せる型、ゼロ値の拒否 | 明確。標準ライブラリだけに依存する |

文書の発行という Bounded Context は、コードでは六つの領域に当たります。
領域の間の境界は、lint の依存の制約で守られていますが、その制約の多くは「通信しない」「資格情報を取り出せない」という性質の制約で、意味の適用範囲を区切るものではありません。
認可の判定と発行の遂行の間に、語の意味が変わる箇所は見つかりませんでした。
両者は同じ語（発行許可、Installation、Permissions、完全名）を同じ意味で使います。

### Subdomain との対応

| Subdomain | 実現する領域 | 対応 |
|---|---|---|
| 委譲の認可 | 認可の判定、書式の読み取り、要求の受理、固定設定。リポジトリポリシーの取得の進行は発行の遂行にある | 一対多 |
| 発行と照合 | 発行の遂行。保護対象との照合は `protected`、Installation の有効性は `authz`、実効権限の比較は `permission` にある | 一対多で、認可の判定の領域と package を共有する |
| 呼び出し元の確定 | 認証のうち、`caller`、`claimsset`、`stringclaims` と、`authn` の Claim と主体の解釈 | `authn` を署名付きトークンの検証と共有する |
| 署名付きトークンの検証 | 認証のうち、`authn` の直列化、JOSE Header、JWK、鍵の取得と、外部のライブラリ（go-oidc、go-jose） | `authn` を呼び出し元の確定と共有する |
| 追跡と診断 | 進行、応答、監査。失敗の種別の決定と拒否の理由の文言は、すべての領域にある | 一対多 |

## Context Map

矢印は、意味と契約を定める側から、それに従う側へ引きます。
実行時の呼び出しの向きではありません。

```mermaid
flowchart LR
  subgraph EXT[アプリケーションの外]
    UI[利用者接点]
    OP[GitHub OIDC Provider]
    GH[GitHub API]
    KMS[AWS KMS]
    TF[Terraform の設定]
  end
  subgraph APP[Lambda のアプリケーション]
    RQ[要求の受理]
    AN[認証]
    AZ[認可の判定]
    YM[書式の読み取り]
    IS[発行の遂行]
    HD[進行、応答、監査]
    CF[固定設定]
  end
  HD -->|Invoke の契約| UI
  OP -->|JWT と鍵の形式| AN
  GH -->|発行応答、権限の名前| IS
  GH -->|権限の名前と水準| AZ
  OP -->|Claim の名前| AZ
  KMS -->|署名の応答| IS
  CF -->|環境変数の名前と書式| TF
  RQ -->|未検証の GATES 用 OIDC JWT| AN
  AN -->|Caller、文字列の Claim の集合| AZ
  AZ -->|発行許可、ポリシー読み取り許可、Installation| IS
  AZ -->|取得の結果の型| IS
  YM <-->|権限の上限、Claim の条件| AZ
  AZ -->|失敗の種別| HD
  AN -->|失敗の種別| HD
  IS -->|失敗の種別、失効の結果| HD
```

| 関係 | 共有する意味と、変換の箇所 | 根拠 |
|---|---|---|
| 利用者接点と進行、応答、監査 | Invoke Payload、成功応答と失敗応答、エラーコード。アプリケーションが契約を定め、利用者接点が従う | `internal/request/validate.go`、`internal/handler/response.go`、`internal/errorcode/errorcode.go` |
| GitHub OIDC Provider と認証 | JWT、JOSE Header、JWK。変換は `authn` の中だけで行い、外へ出すのは Caller と Claims Set である | `internal/authn/verifier.go`、lint の `claimsset-consumers` |
| GitHub OIDC Provider と認可の判定 | Claim の名前と値。変換しない。`repository_id` と `repository` の名前を `allowedcaller` が定数で持つ | `internal/allowedcaller/set.go` の 29 行から 32 行 |
| GitHub API と発行の遂行 | 発行応答、Installation の応答、Contents API の応答、ステータスコード。`github` が、項目ごとに読み取れたかを添えた値と、失敗の種別に変換する | `internal/github/issuance_result.go`、`internal/github/failure.go` |
| GitHub API と認可の判定 | 権限名と水準の語彙。`permission.Permissions` は GitHub の permissions オブジェクトと同じ形で、許可権限の表は GitHub の権限名の列挙である | `internal/permission/permissions.go` の 10 行から 15 行、`internal/permission/allowed_permissions.go` |
| 認証と認可の判定 | Caller と文字列の Claim の集合。認証が定め、認可の判定は Claim の名前から値を引く操作だけを使う | `internal/stringclaims/string_claims.go`、lint の `claimsset-consumers` |
| 認可の判定と発行の遂行 | 発行許可、ポリシー読み取り許可、Installation、取得の結果、許可オーナー。型はどれも認可の判定の側にあり、発行の遂行が従う。`github` が Installation と取得の結果を作り、`authz` の失敗の種別を返す | `internal/github/issue.go` の 27 行、41 行、78 行、`internal/github/installation.go`、`internal/github/repository_policy.go` |
| 発行の遂行から認可の判定への呼び戻し | 許可の確定を、`tokenissuer.Authorization` を通して要求する | `internal/tokenissuer/token_issuer.go` の 37 行から 44 行 |
| 書式の読み取りと認可の判定 | 権限の上限と Claim の条件。`strictyaml` が `permission.Limit` を作って返し、`allowedcaller` が `strictyaml.ClaimConditionPair` と `strictyaml.Node` を使う | `internal/strictyaml/value.go` の 9 行から 13 行、49 行から 88 行、`internal/allowedcaller/set.go` の 40 行 |
| 固定設定と Terraform の設定 | 環境変数の名前、発行上限の文字列の書式、保護対象の一覧の YAML の書式 | `internal/config/config.go` の 28 行から 39 行 |
| すべての領域と進行、応答、監査 | 失敗の種別（sentinel error）、拒否の理由（エラーの文言）、監査記録に書く値の型 | `internal/handler/error_code.go`、`internal/audit/record.go` の 9 行から 15 行 |

コード上の依存に循環はありません。
`authz` は `github`、`tokenissuer`、`signer` を参照せず、認可の判定は発行の遂行に依存しません。
`signer` は、GitHub App JWT の型を使うために `github` を参照します。

## Implementation Mapping

### 規則と不変条件の実装箇所

| 知識 | 実装箇所 |
|---|---|
| INV-001、INV-002、RULE-013 | `internal/request/validate.go`、`internal/permission/permissions.go` の 24 行から 41 行 |
| RULE-010 | `internal/authz/authorize.go` の 22 行から 36 行、`internal/permission/level_inclusion.go` |
| 許可権限 | `internal/permission/allowed_permissions.go` |
| RULE-015 | `internal/protected/authorize.go` の 25 行から 40 行 |
| RULE-016 | `internal/repositorypolicy/authorize.go`、`internal/authz/grant.go` の 43 行から 50 行 |
| RULE-017、許可 Caller の判定結果 | `internal/allowedcaller/authorize.go` |
| 対象の件数の上限 | `internal/authz/authorize.go` の 13 行から 14 行、40 行から 50 行 |
| RULE-011、INV-010 | `internal/authz/installation.go` |
| INV-011、INV-020 | `internal/authz/grant.go`、`internal/authz/policy_read_grant.go` |
| INV-015 | `internal/permission/issuable_permissions.go` |
| INV-016 | `internal/protected/read.go`、`internal/allowedcaller/set.go` の 40 行から 89 行、`internal/strictyaml/value.go` |
| INV-017 | `internal/repositorypolicy/parse.go`、`internal/allowedcaller/set.go`、`internal/strictyaml/value.go` |
| INV-018 | `internal/authz/repository_policy_enforcement.go` |
| INV-012 | `internal/tokenissuer/verify.go` の 22 行から 48 行、98 行から 191 行、`internal/protected/verify.go`、`internal/permission/permissions.go` の 67 行から 82 行 |
| INV-019 | `internal/tokenissuer/verify.go` の 53 行から 77 行 |
| INV-014 | `internal/tokenissuer/token_issuer.go`、`internal/tokenissuer/read_repository_policies.go` の 27 行から 45 行、`internal/tokenissuer/revoke.go`、`internal/handler/handler.go` |
| RULE-002、RULE-005 | `internal/githubid/githubid.go`、`internal/repository/ascii.go`、`internal/repository/full_name.go` |
| RULE-004、RULE-006、INV-009 | `internal/authn/verifier.go`、`internal/authn/caller.go`、`internal/authn/subject.go`、`internal/caller/caller.go` |
| 失敗の種別とエラーコードの対応 | `internal/handler/error_code.go` |
| 監査記録の項目と記録する条件 | `internal/audit/record.go`、`internal/audit/result.go`、`internal/handler/handler.go` の 83 行から 122 行、`internal/handler/issuance_authorization.go` |

### 機械的に取得した情報

package ごとの、テストを除く行数は次のとおりです。
合計は 6,100 行です。

| 領域 | 行数 |
|---|---|
| 認証（`authn`、`caller`、`claimsset`、`stringclaims`） | 1,247 |
| 発行の遂行（`tokenissuer`、`github`、`signer`、`revocation`） | 1,689 |
| 認可の判定（`authz`、`permission`、`allowedcaller`、`protected`、`repositorypolicy`） | 1,307 |
| 書式の読み取り（`strictyaml`） | 426 |
| 進行、応答、監査（`handler`、`audit`、`errorcode`） | 579 |
| 要求の受理、固定設定、共有する値、`main.go` | 852 |

`internal/` と `main.go` に触れたコミットは 67 件で、そのうち 21 件が四つ以上の package を同時に変えています。
package ごとの件数は、`authn` が 37 件、`github` と `authz` が 24 件、`handler` が 18 件です。
同時に変わった割合が高い組は、`authz` と `tokenissuer`、`github` と `tokenissuer`、`handler` と `tokenissuer`（どれも 13 件で、`tokenissuer` の変更 15 件の 87%）、`audit` と `handler`（10 件で、`audit` の変更 11 件の 91%）でした。
コミットの数が少なく、一つのコミットが大きいため、この数は調査の手がかりにとどめます。

### 依存の制約

golangci-lint の depguard と forbidigo が、次の制約を持ちます。

- 通信と外部ライブラリを持たない package の列挙（`authz`、`caller`、`config`、`githubid`、`permission`、`repository`、`request`、`revocation`）と、通信を持たない package（`allowedcaller`、`protected`、`repositorypolicy`、`strictyaml`、`tokenissuer`、`handler`、`audit`）
- 参照してよい package の完全な列挙（`strictyaml`、`allowedcaller`、`protected`、`repositorypolicy`、`claimsset`、`stringclaims`、`credential`、`audit`）
- ライブラリを使える package の限定（YAML は `strictyaml`、AWS SDK は `signer` と `main`、Lambda Runtime は `main`）
- 構築関数と、資格情報の値を取り出すメソッドを呼べる package の限定（`caller.NewCaller`、`claimsset.NewSignatureVerified`、`stringclaims.New`、`github.NewAppJWT`、各資格情報の `Expose`）

列挙のない package（`authz` から参照してよい package など）の依存は、検査されません。
制約が守るのは package の間の参照と呼び出しで、意味の境界そのものではありません。

## Structural Problems

観測した事実と、原因についての分析を分けて書きます。
どれも、採用済みの設計（Lambda Design）と照合しました。
設計が意図した形の実現である場合は、そのことを書きます。

### 発行処理の進行の分割と、認可の呼び戻し

- **観測した事実**：発行処理の手順を、`handler` と `tokenissuer` が分けて進める。認可の確定は、`tokenissuer` が interface を通して `handler` へ呼び戻し、`handler` が `authz` を呼ぶ。呼び戻しを受ける `handler` の型は、確定の前に監査記録へ Installation を詰める（`internal/handler/issuance_authorization.go` の 25 行、33 行、41 行）。リポジトリポリシーの適用による分岐は、`authz.Authorize`（件数の上限）、`authz` の三つの確定の関数（呼ばれた関数と適用の値の照合）、`tokenissuer`（手順の選択）の三つの層にある。許可オーナー、保護対象の一覧、リポジトリポリシーの適用は、`handler` と `tokenissuer` の両方に渡される（`main.go` の 65 行から 66 行）
- **採用済みの設計との関係**：意図された設計の実現である。Lambda Design は、Token Issuer が Caller と発行要求を受け取らないことと、認可の確定を関数として受け取ることを定める
- **関係する知識**：発行処理の Lifecycle、INV-011、INV-014、INV-020。委譲の認可と、発行と照合の両方
- **原因についての分析**：認可と発行が時間の上で交互に現れる（事前認可、Installation の解決、ポリシー読み取り許可、取得、発行許可、発行、照合）。コードは、発行の側が流れを持ち、認可を呼び戻す形でこれを解いている。発行処理の段階を表す値がないため、どの確定をどの順で呼ぶかは、`tokenissuer` の手続きと、`authz` の関数の中の照合で守っている
- **影響**：認可の段階を一つ加える変更は、`authz` の関数、`tokenissuer` の interface と手続き、`handler` の呼び戻しの型の三か所に及ぶ。リポジトリポリシーのための二つの確定（ポリシー読み取り許可と、取得の結果を使う発行許可）は、この三か所のそれぞれにある。呼び方の誤りを防ぐ照合（`internal/authz/grant.go` の 21 行から 23 行、37 行から 39 行、43 行から 45 行、`internal/authz/policy_read_grant.go` の 30 行から 32 行）は、プログラムの誤りを認可拒否として返す（Domain Discovery の食い違い）。監査記録への記録が、認可の確定の呼び出しの副作用になっており、記録される時点は `tokenissuer` が呼ぶ順序で決まる

### 認可の入力をまとめる概念の欠落

- **観測した事実**：`authz.Authorize` は 7 つ、`authz.Grant` は 8 つ、`authz.GrantWithRepositoryPolicies` は 9 つの引数を取る。Caller、文字列の Claim の集合、発行要求の組と、許可オーナー、発行上限、保護対象の一覧、リポジトリポリシーの適用の組が、`authz` の三つの関数と `handler` の三つの呼び出しに、同じ並びで現れる。Caller と文字列の Claim の集合は、同じ JWT から作った別々の値として運ばれ、同じ JWT のものであることは `handler` の一行が保つ（`internal/handler/handler.go` の 117 行）
- **採用済みの設計との関係**：確定のたびにすべての条件を判定し直すことは、意図された設計である（Lambda Design の Processing Flow）。引数の形は設計が定めていない
- **関係する知識**：RULE-010、RULE-015、RULE-016。Domain Strategy の「上限は主体ごとに重なり、どれも狭めるだけである」
- **原因についての分析**：一回の発行処理で変わらない値の組（要求の側と、固定設定の側）に当たる概念がない。上限の重なりも、条件の並びとして書かれており、値としては現れない
- **影響**：認可の入力を一つ加える変更は、この並びのすべてに及ぶ。文字列の Claim の集合は、この並びのすべてに現れる。「どの上限も、ほかの上限が拒否する要求を許可に変えない」という性質は、コードでは、すべての条件が連言であることを読んで確かめるしかない。形式モデルはコードとの一致を対象にしていない（`formal/alloy/README.md` の限界）

### 許可 Caller のモデルと書式の読み取りの結合

- **観測した事実**：許可 Caller の集合を作る方法は、YAML の節を受け取る `allowedcaller.Read` だけである。許可 Caller の不変条件（必須の Claim、Claim の条件の重複）は、YAML の位置の文言とともに、読み取りの中で確かめる（`internal/allowedcaller/set.go` の 40 行から 89 行）。`allowedCaller` は、`strictyaml` の型（`ClaimConditionPair`）をフィールドに持つ。`strictyaml` は `permission`、`githubid`、`repository` を参照し、権限の上限と Repository ID を作って返す。保護対象の一覧も同じ形である（`internal/protected/read.go`）
- **採用済みの設計との関係**：lint の制約が、`strictyaml` からドメインの値の package への参照を明示して許しており、意図された形である
- **関係する知識**：INV-016、INV-017、RULE-017。委譲の認可
- **原因についての分析**：保護対象の一覧とリポジトリポリシーの入力が YAML だけであるため、値の構築と書式の読み取りを一つの操作にしている
- **影響**：書式の都合が規則を変えた実例がある。Claim の条件の値に文字種を求めないという規則に対して、YAML を解析する前の文字列の走査が、`!` を含む値を拒否する（Domain Discovery の食い違い）。中核的な規則（RULE-017）を確かめるテストは、YAML の文書を経て値を作る。書式を変えるか、書式を加える変更は、許可 Caller の不変条件の検査と同じ箇所に及ぶ

### 発行結果の型の位置と、照合の規則の評価

- **観測した事実**：発行結果、実効対象、対象の選び方、資格情報の型は `github` にあり、発行結果は発行応答の JSON からしか作れない。照合の規則（INV-012、INV-019）は `tokenissuer` にあり、`github` の型に依存する。`tokenissuer` のテストは、発行結果を GitHub Client の発行応答から作る（lint の設定の注記）。`signer` は GitHub App JWT の型のために `github` を参照する
- **採用済みの設計との関係**：意図された形である。lint の設定は、GitHub App JWT と発行結果を GitHub Client に置く理由を、循環と AWS SDK の間接的な流入を防ぐためと書く
- **関係する知識**：INV-012、INV-019。発行と照合
- **原因についての分析**：発行結果は、発行応答を項目ごとに独立に読み取った値で、読み取りの規則と一体である。型を読み取りの側に置いている
- **影響**：外部の表現の浸透は限られている。`IssuanceResult` は JSON の形を公開せず、読み取れたかを添えた値だけを返す。一方で、中核的な規則である照合を、GitHub の応答の表現を経ずに評価する手段がない。照合の条件を一つ確かめるテストに、応答の JSON の組み立てが要る

### 認可の判定と発行と照合の知識の混在

- **観測した事実**：`authz` は、認可条件に加えて、Installation の型、Installation の有効性（RULE-011）、Installation 利用不可の失敗の種別を持つ。`github` は、形が想定と異なる応答とその他のステータスを、`authz` の失敗の種別として返す（`internal/github/issue.go` の 78 行）。`protected` は、発行前の認可（RULE-015）と発行後の照合（INV-012 の一部）を持つ。`tokenissuer` は、リポジトリポリシーの取得の進行と時間の予算を持つ
- **採用済みの設計との関係**：`protected` の二つの判定の同居は、対になる知識を一か所に置く意図された形である。発行許可が Installation の有効性を含むことは、Domain Model の INV-011 が定める
- **関係する知識**：RULE-011、RULE-015、INV-011、INV-012。Domain Strategy の二つの Core Domain
- **原因についての分析**：発行許可が、認可の成立と、発行に使う Installation の両方を一つの値で表す。Domain Strategy が分けた二つの Subdomain の知識が、発行許可という一つの概念で結ばれている
- **影響**：Subdomain の区分とコードの領域は対応しない。これだけでは問題ではなく、変更が波及する範囲として現れる。`authz` と `tokenissuer`、`authz` と `github` は、履歴でも同時に変わることが多い。GitHub の応答の分類を変える変更が、認可の package の失敗の種別に触れる

### 失敗の種別の表現の分散

- **観測した事実**：Domain Model の 8 つの失敗の種別に当たる単一の型はない。種別は、`request`、`authn`、`authz`、`signer`、`github`、`tokenissuer` の 12 個の sentinel error で表し、`handler` の対応表がエラーコードに写す。一時的な障害と内部障害は、`authn`、`signer`、`github` がそれぞれ同じ名前の値を持つ。対応表は、どの種別にも当たらない失敗と、複数の種別に当たる失敗を、内部障害に写す（`internal/handler/error_code.go` の 39 行から 50 行）。拒否の理由は、各 package がエラーの文言として組み立て、包みながら上へ返し、`handler` がその文言をそのまま監査記録に書く
- **採用済みの設計との関係**：対応表の形と、複数の種別に当たる失敗の扱いは、Lambda Design の Failure Handling が定める意図された形である
- **関係する知識**：Domain Model の Failure Kinds と Audit Record、FR-OPS-004、QR-004。追跡と診断
- **原因についての分析**：失敗を Go の error の包みで運ぶため、種別と理由がエラーの連なりの中の値と文言になっている
- **影響**：「操作が返す失敗は、ちょうど一つの種別に属する」という規則は、構築の時点ではなく、対応表の実行時の扱いで守られる。拒否の理由に資格情報と Claim の条件の値を含めないという規則は、文言を作るすべての箇所で個別に守る必要がある。この規則をまとめて確かめるテストがあるかは確かめていない

### 認証の中の、出所の異なる知識の同居

- **観測した事実**：`authn` は一つの package に、標準仕様に沿う検証（直列化、JOSE Header、JWK、鍵の取得）、外部のライブラリの振る舞いを補う判定（`internal/authn/verifier.go` の 131 行から 146 行）、GitHub に固有の解釈（主体の形式、ID の整合、ワークフロー起動属性）を持つ。`authn` に触れたコミットは 37 件で、最も多い
- **採用済みの設計との関係**：Domain Model は認証を一つの Bounded Context とする。設計との不適合ではない
- **関係する知識**：RULE-004、RULE-006、GOJ の受理条件。呼び出し元の確定（Supporting Subdomain）と、署名付きトークンの検証（Generic Subdomain）
- **原因についての分析**：どちらも同じ JWT を入力とし、Caller を出力とする一つの操作の中にある
- **影響**：ライブラリの更新や標準仕様の受理条件の変更と、GitHub の Claim の解釈の変更が、同じ package に入る。変更の件数が最も多い領域は、Core Domain ではない。この事実が負担を示すかどうかは、変更の内容を調べておらず、判断していない

## Properties to Preserve

現在の設計が実現している性質のうち、理想像でも保つべきものです。
保つのは性質であり、現在の実現の方式ではありません。

| 性質 | 根拠 | 成立条件 |
|---|---|---|
| 認可の判定と照合の判定は、通信と外部ライブラリを持たない | lint の `no-communication` と、package ごとの依存の列挙 | lint が実行されること |
| 不変条件を、値を作る時点で確かめる。条件を満たさない値は作れない | 非公開のフィールドと構築関数。発行許可は確定の関数だけ、返却可能な発行結果は照合の関数だけが作る（INV-011、INV-012） | 構築関数のほかに値を作る経路を加えないこと |
| 発行許可の確定は、それだけで INV-011 を満たす | 確定の関数が、事前認可の条件を判定し直す（Lambda Design の Processing Flow） | なし |
| Caller と署名検証済みの Claims Set は、検証済みの JWT からだけ作る | forbidigo が構築関数の呼び出しを `authn` に限る（INV-009） | lint が実行されること |
| 認可の判定は、Claim の名前から文字列の値を引く操作だけを使える | `authz` は `stringclaims` だけを受け取り、`claimsset` を import できない（FR-OPS-003） | 同上 |
| 監査記録に書く値と照合に使う値は、署名を検証した同じ Payload から作る | `stringclaims` を作れるのは `claimsset` だけである（Lambda Design の Logical Components） | 同上 |
| 資格情報の値を取り出せる箇所が限られる。伏せた値はどの出力でも同じ表記になる | forbidigo の `Expose` の制約と、`credential` の型（QR-004） | 同上 |
| GitHub App JWT とポリシー読み取りトークンは、発行を進める部品の外に出ない | `tokenissuer` の公開操作の戻り値に現れない（FR-ISSUANCE-005、FR-ISSUANCE-007） | なし |
| 監査記録は、資格情報の型を持つ package を参照できない。出力は一か所である | lint の `audit-no-credentials`、`internal/handler/handler.go` の 64 行から 65 行（QR-004、FR-OPS-003） | lint が実行されること |
| 保護対象の、名前による発行前の判定と、ID による発行後の照合は、一つの型にある | `protected.Repositories` の `Authorize` と `Verify`（RULE-015、INV-012） | なし |
| 許可 Caller の照合の規則は一か所にあり、保護対象の一覧とリポジトリポリシーが共有する | `allowedcaller.Set.Authorize`（RULE-017、FR-AUTHZ-011） | なし |
| 許可権限は設定から広げられない。発行上限の判定と許可権限の判定は、どちらかを誤っても他方が拒否する | 非公開の表と、`authz.Authorize` の二つの条件（RULE-010） | なし |
| 初期化していない値は、拒否に倒れる | リポジトリポリシーの適用、取得の結果、保護対象の一覧のゼロ値の扱いと、`nonzero`（QR-003） | なし |
| 発行結果の項目は独立に読み取り、読み取れたかどうかが、失効を試みられるかを変えない | `github.IssuanceResult`（FR-ISSUANCE-004） | なし |
| 失敗の種別からエラーコードへの対応は一か所にある | `internal/handler/error_code.go`（FR-OPS-004） | なし |
| 外部との契約が変わらない | Invoke Payload と応答、エラーコード、環境変数の名前と書式、YAML の書式とバージョン、監査記録のキー（[Request and Response](../../design/request-response.md)、[YAML Formats](../../design/yaml-formats.md)、[AWS Infrastructure Design](../../design/aws-infrastructure.md)） | なし |
| 規則と、形式モデル、テストの対応をたどれる | `trace:` の注釈と追跡の検査（[Traceability Policy](../../contributing/traceability.md)） | 追跡の検査が実行されること |

成立条件に挙げた lint は、Pull Request では実行されません。
lint が守る性質は、開発者が手元で実行することに依存します。

## Corrections to the Problem Space Analysis

Domain Strategy に対する訂正です。
どちらも、プロジェクトの所有者の判断を得て Domain Strategy に反映しました。

| 対象 | 現在の記述 | 訂正の案 | 根拠 |
|---|---|---|---|
| 委譲の認可の主要な規則 | INV-004（許可オーナー）を挙げていない | INV-004 を加える | 許可オーナーの不変条件は、RULE-010 の条件 1 と 2 の前提である |
| 追跡と診断の範囲 | 失敗の種別の定義を、追跡と診断の主要な規則とする | 失敗の種別の区分と、見せる値の選択を追跡と診断に置き、ある失敗がどの種別に当たるかの判断は、その失敗が起きる Subdomain に置く、と書き分ける | GitHub の応答やステータスをどの種別とするかは、発行と照合の知識として `github` にある |

Domain Discovery の未確認の点のうち、一つを確かめました。

- **明示的なタグの見逃し**：`internal/strictyaml` の読み取りは、節の種類、引用符の有無、値だけを見て、タグを参照しない（`internal/strictyaml/node.go` の 137 行から 144 行）。解析の前の走査が見逃したタグは、どの値の読み取りも変えない。影響は、書式が不正とする文書を、タグを無視して受け付けることにとどまる。コードを読んだ推論であり、実行では確かめていない

## Unconfirmed Matters

- テストと lint を実行しておらず、lint の制約が現在すべて満たされているかは確かめていない
- 拒否の理由の文言に、含めない値が入らないことをまとめて確かめるテストがあるかは確かめていない
- `authn` の変更の件数が多い理由（受理条件の見直しか、ライブラリへの追従か）は調べていない
- `signer`、`github` の Installation の取得、リポジトリポリシーの取得、失効の内部は、package の依存と Domain Discovery の調査の結果だけによる
- 変更の履歴の数は、コミットが少なく大きいため、同時に変わる package の傾向を示すにとどまる
