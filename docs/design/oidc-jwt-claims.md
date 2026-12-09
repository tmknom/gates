# OIDC JWT Claims

本ドキュメントは、GATES 用 OIDC JWT の Claims Set に GATES が課す受理条件を定めます。
対象のトークン、規則の ID と書き方、外部仕様の条項との関係の読み方、GATES の役割に当たる Actor、GATES 用 OIDC JWT と ID Token の要件との関係は、[OIDC JWT Profile](oidc-jwt-profile.md) に従います。

## Acceptance Categories

### 受理の分類

- **必須**：欠落、`null`、型の不一致、個別条件の不一致を拒否する。必須 Claim が成立しなければ Caller を生成しない。
- **任意・検証**：欠落を許す。存在する場合は定めた型・値・時間条件を満たす必要がある。
- **任意・監査**：欠落や型の不一致を許し、正しい型の値だけをワークフロー起動属性として監査に転送する。ワークフロー起動属性は認可の根拠には使用しない。監査する値は構造化形式でエスケープして記録する。
- **未使用**：Claim 自体の存在・値を、受理と Caller の確定に使わない。

分類は、Claim ごとの受理条件と、Caller とワークフロー起動属性への取り込み方を表します。
どの分類の受理条件を満たさない JWT からも Caller を確定せず、認証失敗とします。
署名検証を通った Claims Set のどの Claim も、分類によらず、許可 Caller の Claim の条件として照合され得ます（[GOJ-CLAIM-CONDITION](#goj-claim-condition-許可-caller-の-claim-の条件との照合)）。

### 未知の Claim と曖昧な Claims Set

未知の Claim は、存在するだけでは拒否しません（[GOJ-DYNAMIC-CLAIM](#goj-dynamic-claim-discovery-に掲載されない動的-claim)）。
Claims Set の JSON の名前重複、不正な UTF-8、既知 Claim の解釈の曖昧さは、未知 Claim と区別して [GOJ-CLAIMS-JSON](#goj-claims-json-claims-set-の-json)、[GOJ-CLAIM-NAME-MATCH](#goj-claim-name-match-claim-名の厳密一致)、[GOJ-CLAIM-NAME-ALIAS](#goj-claim-name-alias-claim-名の別名の拒否) で扱います。

GH-OIDC-DISCOVERY-CLAIMS の `claims_supported` は、サポートする Claim の一覧として読み、すべての JWT に全 Claim が存在する保証とは読みません（GH-OIDC-CLAIM-PRESENCE）。

## Claim Summary

以下の Claim は、GH-OIDC-DISCOVERY-CLAIMS の `claims_supported` に一致します。表は GATES での用途を先に把握するための索引です。正確な受理条件・根拠・例外は各 Claim の規則と、[Time](#time)、[Cross-Claim Invariants](#cross-claim-invariants) に定めます。

| ID | Claim | 受理の分類 | GATES での用途 |
|---|---|---|---|
| GOJ-SUB-FORMAT、GOJ-SUB-LENGTH | `sub` | 必須 | 不変形式を解析し ID Claim と照合 |
| GOJ-AUD | `aud` | 必須 | GATES 用 Audience のみ |
| GOJ-EXP | `exp` | 必須 | 期限切れ拒否、猶予なし |
| GOJ-IAT | `iat` | 必須 | 未来時刻の上限を検証 |
| GOJ-ISS | `iss` | 必須 | 固定 GitHub Issuer と完全一致 |
| GOJ-JTI | `jti` | 未使用 | 再利用検出を行わない |
| GOJ-NBF | `nbf` | 任意・検証 | 存在時は時刻を確認 |
| GOJ-REF | `ref` | 任意・監査 | ワークフロー起動属性 |
| GOJ-SHA | `sha` | 任意・監査 | ワークフロー起動属性 |
| GOJ-REPOSITORY | `repository` | 未使用 | なし |
| GOJ-REPOSITORY-ID | `repository_id` | 必須 | `sub` と照合、Caller 識別・監査 |
| GOJ-REPOSITORY-OWNER | `repository_owner` | 未使用 | なし |
| GOJ-REPOSITORY-OWNER-ID | `repository_owner_id` | 必須 | `sub` と照合、認可 |
| GOJ-ENTERPRISE | `enterprise` | 未使用 | なし |
| GOJ-ENTERPRISE-ID | `enterprise_id` | 未使用 | なし |
| GOJ-RUN-ID | `run_id` | 必須 | 監査識別 |
| GOJ-RUN-NUMBER | `run_number` | 未使用 | なし |
| GOJ-RUN-ATTEMPT | `run_attempt` | 必須 | 監査識別 |
| GOJ-ACTOR | `actor` | 任意・監査 | ワークフロー起動属性 |
| GOJ-ACTOR-ID | `actor_id` | 任意・監査 | ワークフロー起動属性 |
| GOJ-WORKFLOW | `workflow` | 未使用 | なし |
| GOJ-WORKFLOW-REF | `workflow_ref` | 任意・監査 | ワークフロー起動属性 |
| GOJ-WORKFLOW-SHA | `workflow_sha` | 未使用 | なし |
| GOJ-HEAD-REF | `head_ref` | 未使用 | なし |
| GOJ-BASE-REF | `base_ref` | 未使用 | なし |
| GOJ-EVENT-NAME | `event_name` | 任意・監査 | ワークフロー起動属性 |
| GOJ-REF-TYPE | `ref_type` | 未使用 | なし |
| GOJ-REF-PROTECTED | `ref_protected` | 未使用 | なし |
| GOJ-ENVIRONMENT | `environment` | 任意・監査 | ワークフロー起動属性 |
| GOJ-ENVIRONMENT-NODE-ID | `environment_node_id` | 未使用 | なし |
| GOJ-JOB-WORKFLOW-REF | `job_workflow_ref` | 任意・監査 | ワークフロー起動属性 |
| GOJ-JOB-WORKFLOW-SHA | `job_workflow_sha` | 未使用 | なし |
| GOJ-REPOSITORY-VISIBILITY | `repository_visibility` | 未使用 | なし |
| GOJ-RUNNER-ENVIRONMENT | `runner_environment` | 未使用 | なし |
| GOJ-ISSUER-SCOPE | `issuer_scope` | 未使用 | なし |
| GOJ-CHECK-RUN-ID | `check_run_id` | 未使用 | なし |

表の必須・任意・未使用は GATES の設計分類であり、GitHub の発行保証ではありません。
どの Claim も、表の用途とは別に、許可 Caller の Claim の条件として照合され得ます（[GOJ-CLAIM-CONDITION](#goj-claim-condition-許可-caller-の-claim-の条件との照合)）。

この一覧は Discovery の取得時点の掲載名に限ります。Organization / Enterprise の設定に応じて追加される `repo_property_*` や、将来の未知 Claim はこの一覧に含みません。これらの追加 Claim の扱いは [GOJ-DYNAMIC-CLAIM](#goj-dynamic-claim-discovery-に掲載されない動的-claim) に定めます。

## Claims

### GOJ-SUB-FORMAT `sub` の形式

**GATES の受理条件**：

- `sub` は欠落不可の JSON 文字列である。`repo:` で始まり、以後の最初の `/` によってオーナー部とリポジトリ部を分ける。
- リポジトリ部は最初の `:` までとし、`:` がなければ拒否する。オーナー部・リポジトリ部はそれぞれ非空の `NAME@ID` で、`@` は各部にちょうど1個とする。
- 両方の ID は [GOJ-ID-FORMAT](#goj-id-format-id-の表記) の正の整数の文字列表現に合致する。`repository_owner_id`・`repository_id` との一致は [GOJ-ID-MATCH](#goj-id-match-subject-と識別子の一致) で判定する。
- 名前部分は ID に代えて認可の根拠とせず、Claim の名前部分と他の名前の一致を認証条件にしない。名前部分の文字種は確かめない。`:` 以降のコンテキストは解釈しない。

**理由**：`sub` の名前部分だけを信頼すると、名前の再利用で別の主体を許す危険があります。不変 ID と個別 Claim の両方を確認し、主体の取り違えを防ぎます。`sub` はワークフロー実行 ID ではなく、Caller の不変な識別子を得るための根拠です。
名前部分の文字種を確かめないのは、GATES が名前部分をどの値とも照合せず、文字種の外の名前を認証で拒否する理由がないためです。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC8725-SUB-VALIDATE | 固定した Issuer の JWT のうち、不変形式で、2 つの ID が GOJ-ID-MATCH の照合を満たす `sub` を有効な Subject とする |
| Narrows | RFC7519-SUB-FORMAT | 不変形式のほかの `sub` を拒否する。名前の再利用で同じ値を作れる `sub` を、Caller の識別に使わないため。受理する `sub` が URI であること（RFC7519-STRINGORURI-URI）は確かめない |
| Narrows | RFC7519-SUB-OPTIONAL | `sub` がない JWT を拒否する。Caller の不変な識別子を `sub` から得るため |
| Accepts | GH-OIDC-SUB-AT-SEPARATOR | オーナー部とリポジトリ部の `@` をちょうど 1 個とする判定は、名前が `@` を含まないことに依存する。名前が `@` を含めば、その部の `@` が 2 個以上になり、拒否する |
| Accepts | GH-OIDC-SUB-CONTEXT | リポジトリ部より後を解釈しない |
| Accepts | GH-OIDC-SUB-IMMUTABLE-DEFAULT | なし |
| Accepts | GH-OIDC-SUB-IMMUTABLE-FORMAT | なし |
| Accepts | GH-OIDC-SUB-OBSERVED | なし |
| Possibly Rejects | GH-OIDC-CLAIM-PRESENCE | `sub` がない JWT を拒否する。Caller の不変な識別子を得られないため |
| Possibly Rejects | GH-OIDC-SUB-CUSTOM-REPLACE | `repo:` で始まらないカスタマイズ形式を拒否する。カスタマイズ形式に対応しないのは、現在の GATES の対象範囲による |
| Possibly Rejects | GH-OIDC-SUB-CUSTOM-REPO-ONLY | リポジトリ部の後に `:` がない形式を拒否する。`repo` だけを指定するカスタマイズに対応しないのは、現在の GATES の対象範囲による |
| Possibly Rejects | GH-OIDC-SUB-CUSTOM-WITHOUT-REPO | `repo` の部分を含まない形式を拒否する。カスタマイズ形式に対応しないのは、現在の GATES の対象範囲による |
| Possibly Rejects | GH-OIDC-SUB-LEGACY-RETAINED | 旧形式を拒否する。名前の再利用で別のオーナーが同じ値を作れるため（GH-OIDC-SUB-IMMUTABLE-REASON）。許可オーナーのリポジトリには、不変形式の利用を選択させる |
| Possibly Rejects | GH-OIDC-SUB-LENGTH | オーナーの名前が `/` を含む `sub` と、リポジトリの名前が `:` を含む `sub` を拒否する。オーナー部を最初の `/` で、リポジトリ部をその後の最初の `:` で区切り、名前と ID の位置を一つに決めるため。新しく作るリポジトリの名前は、公式資料の名前の規則により `:` を含まない（[GitHub Owner and Repository Constraints](../external/github/account.md) の GH-ACCOUNT-REPOSITORY-NAME-RULES）。オーナーの名前（個人アカウントと Organization）の文字と、既存のリポジトリの例外的な名前は定まっていない（同 GH-ACCOUNT-OWNER-NAME-RULES、GH-ACCOUNT-REPOSITORY-NAME-EXCEPTIONS） |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHN-003` | Functional Requirement |
| `alignment` | `RULE-004` | Domain Rule |

### GOJ-SUB-LENGTH `sub` の文字種と長さ

**GATES の受理条件**：`sub` 全体を ASCII 文字のみに限定し、文字数が255を超えたら拒否します。

**理由**：OpenID Connect Core が ID Token の `sub` に課す上限（OIDCC-SUB-LENGTH）を採ります。GATES 用 OIDC JWT は厳密には ID Token の要件を満たしませんが、当てはめられる ID Token の要件は採るためです（[OIDC JWT Profile](oidc-jwt-profile.md) の ID Token の要件との関係）。この条件は、ID の一致による認可を強めるものではありません。

| Relation | Clause | Note |
|---|---|---|
| Narrows | RFC7519-SUB-FORMAT | ASCII 以外の文字を含む `sub` と、255 文字を超える `sub` を拒否する。OpenID Connect Core が ID Token の `sub` に課す上限（OIDCC-SUB-LENGTH）を採るため |
| Possibly Rejects | GH-OIDC-SUB-LENGTH | ASCII 以外の文字を含む `sub` と、255 文字を超える `sub` を拒否する。長い ref や Environment の名前、ASCII 以外の文字から GitHub がそのような `sub` を発行し得るかは定まっていない。ID Token の要件（OIDCC-SUB-LENGTH）を採ることを優先し、互換性の影響を受け入れる |

### GOJ-AUD `aud`

**GATES の受理条件**：必須。固定設定の GATES 用 Audience と大文字小文字を含め完全一致する文字列1個、またはそれだけを含む要素数1の文字列配列を許容し、要素が複数なら GATES 用 Audience を含んでも拒否します。空文字列、空配列、別の Audience は拒否します。AWS 用 OIDC JWT の `aud=sts.amazonaws.com` とは区別します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-UNICODE-NON-BMP-PRESERVE | 基本多言語面の外の文字を、サロゲートペアのエスケープで書いた `aud` でも保持して比べる |
| Satisfies | RFC7519-AUD-INTENDED | GATES 用 Audience を、GATES を識別する値とする |
| Satisfies | RFC7519-AUD-REJECT | なし |
| Satisfies | RFC7519-STRING-COMPARE | なし |
| Satisfies | RFC7519-STRINGORURI-COMPARE | なし |
| Satisfies | RFC8725-AUD-REQUIRED | なし |
| Satisfies | RFC8725-AUD-VALIDATE | なし |
| Satisfies | RFC8725-KIND-CONFUSION-MITIGATE | 同じ Issuer が発行する AWS 用 OIDC JWT と、Audience で区別する |
| Satisfies | RFC8725-KIND-EXCLUSIVE | GATES 用 Audience は AWS 用 OIDC JWT の Audience `sts.amazonaws.com` と異なる値に限られ（Domain Model の INV-005）、GATES 用 OIDC JWT と AWS 用 OIDC JWT の検証規則は同時には満たされない |
| Narrows | RFC7519-AUD-FORMAT | 空配列と、要素が複数の配列を拒否する。受信者を増やした JWT を資格情報として再利用させないため |
| Narrows | RFC7519-AUD-OPTIONAL | `aud` がない JWT を拒否する。GitHub Actions OIDC Provider は同じ Issuer で AWS 用 OIDC JWT も発行し、RFC8725-AUD-VALIDATE がその場合の拒否を求めるため |
| Accepts | GH-OIDC-AUD-CUSTOM | なし |
| Accepts | GH-OIDC-AUD-CUSTOM-STRING | なし |
| Possibly Rejects | GH-OIDC-CLAIM-PRESENCE | `aud` がない JWT を拒否する。RFC8725-AUD-VALIDATE が求める拒否である |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHN-002` | Functional Requirement |
| `alignment` | `INV-005` | Invariant |

### GOJ-EXP `exp`

**GATES の受理条件**：必須。JSON 数値の整数（小数点・指数表記も拒否）、範囲 `0..253402300799` のみ。時刻の判定は [GOJ-TIME-EXP](#goj-time-exp-有効期限の判定) を正本とします。観測された5分寿命（GH-OIDC-TIME-OBSERVED）を GATES 固有の寿命上限にはしません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-EXP-NUMERICDATE | なし |
| Narrows | RFC7519-EXP-OPTIONAL | `exp` がない JWT を拒否する。有効期限のない JWT を資格情報として受理しないため |
| Narrows | RFC7519-NUMERICDATE-FORMAT | 整数でない値と、範囲 `0..253402300799` の外の値を拒否する。時刻の値を、Claim を読み取る処理によって異なる値に読めないようにするため（FR-AUTHN-004） |
| Accepts | GH-OIDC-CLAIM-TYPE-EXAMPLE | なし |
| Accepts | GH-OIDC-CLAIM-TYPE-OBSERVED | なし |
| Possibly Rejects | GH-OIDC-CLAIM-PRESENCE | `exp` がない JWT を拒否する。有効期限のない JWT を資格情報として受理しないため |
| Possibly Rejects | GH-OIDC-CLAIM-TYPE | JSON の整数でない `exp` を拒否する。時刻の値を、Claim を読み取る処理によって異なる値に読めないようにするため（FR-AUTHN-004） |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHN-004` | Functional Requirement |

### GOJ-IAT `iat`

**GATES の受理条件**：必須。[GOJ-EXP](#goj-exp-exp) と同じ JSON 整数・範囲を要求し、[GOJ-TIME-IAT](#goj-time-iat-発行時刻の判定) の未来時刻の条件を適用します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-IAT-NUMERICDATE | なし |
| Narrows | RFC7519-IAT-OPTIONAL | `iat` がない JWT を拒否する。ID Token の `iat` を必須とする OIDCC-IAT-REQUIRED を採るため |
| Narrows | RFC7519-NUMERICDATE-FORMAT | 整数でない値と、範囲 `0..253402300799` の外の値を拒否する。時刻の値を、Claim を読み取る処理によって異なる値に読めないようにするため（FR-AUTHN-004） |
| Accepts | GH-OIDC-CLAIM-TYPE-EXAMPLE | なし |
| Accepts | GH-OIDC-CLAIM-TYPE-OBSERVED | なし |
| Possibly Rejects | GH-OIDC-CLAIM-PRESENCE | `iat` がない JWT を拒否する。ID Token の `iat` を必須とする OIDCC-IAT-REQUIRED を採るため |
| Possibly Rejects | GH-OIDC-CLAIM-TYPE | JSON の整数でない `iat` を拒否する。時刻の値を、Claim を読み取る処理によって異なる値に読めないようにするため（FR-AUTHN-004） |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHN-004` | Functional Requirement |

### GOJ-ISS `iss`

**GATES の受理条件**：必須。固定文字列との完全一致。Issuer の自由な切替えを許可しません。
JWT の `iss` の値は照合だけに使い、Discovery / JWKS の取得先には使いません。
`iss` に別の Issuer を書いた JWT を、その Issuer が公開する鍵で検証させないためです。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-ISS-FORMAT | なし |
| Satisfies | RFC7519-STRING-COMPARE | なし |
| Satisfies | RFC7519-STRINGORURI-COMPARE | なし |
| Narrows | RFC7519-ISS-OPTIONAL | `iss` がない JWT を拒否する。検証鍵を固定した Issuer の鍵に結び付けるため（RFC8725-ISS-KEY-VALIDATE） |
| Accepts | GH-OIDC-ISS | なし |
| Possibly Rejects | GH-OIDC-CLAIM-PRESENCE | `iss` がない JWT を拒否する。検証鍵を固定した Issuer の鍵に結び付けるため |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `RULE-006` | Domain Rule |

### GOJ-JTI `jti`

**GATES の設計**：未使用。`jti` の存在、値、過去に使用したことの有無を認証・認可に用いません。JWT の有効期間内の再利用の検出は、[Scope §3](../spec/scope.md#3-deferred-capabilities) で現在のスコープに含めていない機能です。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-REGISTERED-CLAIMS | `jti` の値と有無を判定に使わない |

### GOJ-NBF `nbf`

**GATES の受理条件**：任意・検証。欠落を許し、存在時は `exp` / `iat` と同じ JSON 整数・範囲および [GOJ-TIME-NBF](#goj-time-nbf-利用開始時刻の判定) の時刻条件を適用します。型違いを「欠落」として扱いません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-NBF-NUMERICDATE | なし |
| Narrows | RFC7519-NUMERICDATE-FORMAT | 整数でない値と、範囲 `0..253402300799` の外の値を拒否する。時刻の値を、Claim を読み取る処理によって異なる値に読めないようにするため（FR-AUTHN-004） |
| Accepts | GH-OIDC-CLAIM-TYPE-EXAMPLE | なし |
| Accepts | GH-OIDC-CLAIM-TYPE-OBSERVED | なし |
| Possibly Rejects | GH-OIDC-CLAIM-TYPE | JSON の整数でない `nbf` を拒否する。時刻の値を、Claim を読み取る処理によって異なる値に読めないようにするため（FR-AUTHN-004） |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHN-004` | Functional Requirement |

### GOJ-REF `ref`

**GATES の設計**：任意・監査。存在し、JSON 文字列であればそのままワークフロー起動属性に保持します。欠落や文字列でない値は「記録なし」にし、認証を拒否しません。GATES は ref 名をブランチポリシーやワークフローの信頼性の根拠として解釈しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-REF | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |

### GOJ-SHA `sha`

**GATES の設計**：任意・監査。JSON 文字列ならワークフロー起動属性として記録し、欠落・型違いは拒否しません。40文字の16進数字であることを必須にせず、`workflow_sha` と同じであることも要求しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-MEANING | 意味が定まっていなくても、値を記録するだけで判定に使わない |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |

### GOJ-REPOSITORY `repository`

**GATES の設計**：未使用。`repository_id` の代用として Caller を確定しません。名前変更・移管・再利用があり得る名前だけに基づく認可をしないためです。存在・値を検証する独立した要件は設けず、`sub` のリポジトリ部との一致も確かめません。許可 Caller の Claim の条件は必ず `repository` を含み、この Claim の値と照合します（[GOJ-CLAIM-CONDITION](#goj-claim-condition-許可-caller-の-claim-の条件との照合)）。条件は必ず `repository_id` も含むため、この Claim だけで要求が許可 Caller に当たることはありません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIMS-TOKEN-TABLE | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHZ-009` | Functional Requirement |

### GOJ-REPOSITORY-ID `repository_id`

**GATES の受理条件**：必須。[GOJ-ID-FORMAT](#goj-id-format-id-の表記) の形式を満たす正の整数の **JSON 文字列**。`sub` 内の Repository ID と一致すること。Caller の識別と監査に用います（[Requirements](../spec/requirements.md) の FR-AUTHN-001）。許可 Caller の Claim の条件は必ず `repository_id` を含み、この Claim の値と照合します（[GOJ-CLAIM-CONDITION](#goj-claim-condition-許可-caller-の-claim-の条件との照合)）。`sub` との一致を確かめているため、照合で一致する値は Caller の Repository ID と同じです。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-REPOSITORY-ID | なし |
| Possibly Rejects | GH-OIDC-CLAIM-PRESENCE | `repository_id` がない JWT を拒否する。`sub` の Repository ID と照合して Caller を確定するため |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHZ-009` | Functional Requirement |
| `alignment` | `RULE-004` | Domain Rule |
| `alignment` | `INV-009` | Invariant |

### GOJ-REPOSITORY-OWNER `repository_owner`

**GATES の設計**：未使用。認証・認可で使用する Owner ID を名前で代用しません。オーナーの名前変更で失敗する箇所（要求対象の完全名のオーナー部分と許可オーナー名の照合、オーナー名を含む IAM の `sub` 条件）は、それぞれ別の設計の責務で、その設計でもこの Claim は使いません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIMS-TOKEN-TABLE | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHZ-001` | Functional Requirement |
| `alignment` | `RULE-001` | Domain Rule |

### GOJ-REPOSITORY-OWNER-ID `repository_owner_id`

**GATES の受理条件**：必須。[GOJ-ID-FORMAT](#goj-id-format-id-の表記) の正の整数を示す JSON 文字列。`sub` 内の Owner ID と一致すること。Caller の Owner ID として認証し、固定した許可オーナーの Owner ID との照合に使用します（認可の条件は [Requirements](../spec/requirements.md) の FR-AUTHZ-001）。User 所有で取得できない場合は自動的に名前へフォールバックせず拒否します。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-REPOSITORY-OWNER-ID | なし |
| Accepts | GH-OIDC-REPOSITORY-OWNER-ID-OBSERVED | なし |
| Possibly Rejects | GH-OIDC-CLAIM-PRESENCE | `repository_owner_id` がない JWT を拒否する。Owner ID を名前で代用しないため |
| Possibly Rejects | GH-OIDC-REPOSITORY-OWNER-ID-USER | User が所有するリポジトリで `repository_owner_id` がない JWT を拒否する。Owner ID を名前で代用すると、名前の再利用で別の主体を許すため |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHZ-001` | Functional Requirement |
| `alignment` | `RULE-004` | Domain Rule |
| `alignment` | `INV-009` | Invariant |

### GOJ-ENTERPRISE `enterprise`

**GATES の設計**：未使用。存在・値を検証せず、将来利用するときに仕様を確認します。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-MEANING | 意味が定まっていなくても、判定に使わない |

### GOJ-ENTERPRISE-ID `enterprise_id`

**GATES の設計**：未使用。Claim 名が `_id` で終わるというだけで整数文字列と決めつけたり、許可オーナーの Owner ID に代用したりしません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-MEANING | 意味が定まっていなくても、判定に使わない |

### GOJ-RUN-ID `run_id`

**GATES の受理条件**：必須。[GOJ-ID-FORMAT](#goj-id-format-id-の表記) の正の整数文字列。監査上のワークフロー実行 ID に用い、ワークフロー実行 ID としては認可に使用しません。`run_attempt` と組にして再実行の試行を区別します。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-RUN-ID | なし |
| Accepts | GH-OIDC-RUN-ID-RERUN | 再実行で値が変わっても変わらなくても、形式の判定は変わらない |
| Possibly Rejects | GH-OIDC-CLAIM-PRESENCE | `run_id` がない JWT を拒否する。監査記録からワークフロー実行を特定できるようにするため |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |
| `alignment` | `INV-009` | Invariant |

### GOJ-RUN-NUMBER `run_number`

**GATES の設計**：未使用。欠落・値を検証しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIMS-TOKEN-TABLE | なし |

### GOJ-RUN-ATTEMPT `run_attempt`

**GATES の受理条件**：必須。[GOJ-ID-FORMAT](#goj-id-format-id-の表記) の正の整数文字列。`run_id` とともに監査に保持し、試行番号としては認可に使いません。`"0"` の拒否は、GitHub の保証や認可上の必要条件ではなく、GATES が対応する試行番号の形式を限定する判断です。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-RUN-ATTEMPT | 1 以上の値に限る。初回を `"0"` とする読み方の発行は、GH-OIDC-RUN-ATTEMPT-VALUE の Possibly Rejects の行に当たる |
| Accepts | GH-OIDC-RUN-ATTEMPT-OBSERVED | なし |
| Possibly Rejects | GH-OIDC-CLAIM-PRESENCE | `run_attempt` がない JWT を拒否する。監査記録から再実行の試行を区別できるようにするため |
| Possibly Rejects | GH-OIDC-RUN-ATTEMPT-VALUE | `"0"` の `run_attempt` を拒否する。初回を `"0"` とする発行があれば正当な JWT を拒否するが、GATES が対応する試行番号の形式を正の整数に限ることを優先する |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |
| `alignment` | `RULE-002` | Domain Rule |
| `alignment` | `INV-009` | Invariant |

### GOJ-ACTOR `actor`

**GATES の設計**：任意・監査。JSON 文字列をワークフロー起動属性として保持します。欠落・型違いは拒否しません。Caller の所有者やリポジトリの所有者を `actor` の名前で代用しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-ACTOR | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |

### GOJ-ACTOR-ID `actor_id`

**GATES の設計**：任意・監査。JSON 文字列ならそのまま記録します。[GOJ-ID-FORMAT](#goj-id-format-id-の表記) の適用対象と異なり正の整数への変換を必須にせず、欠落・型違いを拒否しません。ワークフロー起動属性としての値は認可に使いません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-ACTOR | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |

### GOJ-WORKFLOW `workflow`

**GATES の設計**：未使用。GATES の規則としては、名前で発行を制限しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIMS-TOKEN-TABLE | なし |

### GOJ-WORKFLOW-REF `workflow_ref`

**GATES の設計**：任意・監査。JSON 文字列を保存します。欠落・型違いは拒否せず、GATES の規則としては特定のワークフローファイルを要求しません。`job_workflow_ref` と同一とは仮定しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-WORKFLOW-REF | なし |
| Accepts | GH-OIDC-WORKFLOW-REF-OBSERVED | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |

### GOJ-WORKFLOW-SHA `workflow_sha`

**GATES の設計**：未使用。`sha`、`job_workflow_sha` との一致は検証しません。コミットの信頼性の根拠として解釈しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-WORKFLOW-REF | なし |

### GOJ-HEAD-REF `head_ref`

**GATES の設計**：未使用。空文字列を欠落と同じとみなす独自の必須条件は設けず、GATES の規則としては値で発行可否を制限しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-PRESENCE-OBSERVED | 空文字列でも拒否しない |
| Accepts | GH-OIDC-CLAIMS-TOKEN-TABLE | なし |

### GOJ-BASE-REF `base_ref`

**GATES の設計**：未使用。`head_ref` と同様に、値の有無で認証を変えず、GATES の規則としては値で発行可否を制限しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-PRESENCE-OBSERVED | 空文字列でも拒否しない |
| Accepts | GH-OIDC-CLAIMS-TOKEN-TABLE | なし |

### GOJ-EVENT-NAME `event_name`

**GATES の設計**：任意・監査。JSON 文字列を保持し、`pull_request_target` 等を後から調査できるようにします。GATES の規則としては、イベント種別で拒否しません。イベント名を見ただけでジョブ内のコードが信頼できるとは解釈しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-EVENT-NAME | なし |
| Accepts | GH-OIDC-EVENT-NAME-DEPENDABOT | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |

### GOJ-REF-TYPE `ref_type`

**GATES の設計**：未使用。`ref` との値の整合性を確認せず、認証にも使用しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIMS-TOKEN-TABLE | なし |

### GOJ-REF-PROTECTED `ref_protected`

**GATES の設計**：未使用。Claim 名から保護ブランチ判定の正確な意味を推定しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-MEANING | 意味が定まっていなくても、判定に使わない |
| Accepts | GH-OIDC-CLAIM-TYPE-OBSERVED | 真偽値でなく文字列の `"false"` でも拒否しない |

### GOJ-ENVIRONMENT `environment`

**GATES の設計**：任意・監査。存在し、JSON 文字列なら記録します。`environment` Claim のないジョブを拒否せず、Environment の名前から承認や保護規則の適用結果を推定しません。`sub` の `environment:` コンテキストを認可するためには用いません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-PRESENCE-OBSERVED | Environment を使わないジョブの JWT に `environment` がなくても拒否しない |
| Accepts | GH-OIDC-ENVIRONMENT | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |

### GOJ-ENVIRONMENT-NODE-ID `environment_node_id`

**GATES の設計**：未使用。GATES の規則としては Environment を確かめず、欠落を拒否しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-MEANING | 意味が定まっていなくても、判定に使わない |
| Accepts | GH-OIDC-CLAIM-PRESENCE-OBSERVED | なくても拒否しない |

### GOJ-JOB-WORKFLOW-REF `job_workflow_ref`

**GATES の設計**：任意・監査。JSON 文字列なら保持し、欠落・型違いは拒否しません。再利用ワークフローを使うジョブと使わないジョブでの存在条件を、観測（GH-OIDC-WORKFLOW-REF-OBSERVED）から保証された仕様へ格上げしません。`workflow_ref` との一致も要求しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-WORKFLOW-REF | なし |
| Accepts | GH-OIDC-WORKFLOW-REF-OBSERVED | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |

### GOJ-JOB-WORKFLOW-SHA `job_workflow_sha`

**GATES の設計**：未使用。必須にもせず `sha` と照合しません。GATES の規則としては、ワークフローの出自を確かめません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-WORKFLOW-REF | なし |
| Accepts | GH-OIDC-WORKFLOW-REF-OBSERVED | なし |

### GOJ-REPOSITORY-VISIBILITY `repository_visibility`

**GATES の設計**：未使用。private のみ許可する等の制約を導入せず、Claim の値や欠落を検証条件にしません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIMS-TOKEN-TABLE | なし |

### GOJ-RUNNER-ENVIRONMENT `runner_environment`

**GATES の設計**：未使用。GATES の規則としては、GitHub-hosted かどうかでトークン発行を制限しません。ランナーが信頼できることの証明としては扱いません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIMS-TOKEN-TABLE | なし |

### GOJ-ISSUER-SCOPE `issuer_scope`

**GATES の設計**：未使用。存在・値を検証しません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-MEANING | 意味が定まっていなくても、判定に使わない |

### GOJ-CHECK-RUN-ID `check_run_id`

**GATES の設計**：未使用。`run_id` や `run_attempt` の代用にせず、Caller とワークフロー起動属性へ取り込みません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIMS-TOKEN-TABLE | なし |

## Time

`now` を検証時の現在時刻（Unix 秒の整数）、`L=300` 秒とします。[GOJ-EXP](#goj-exp-exp)、[GOJ-IAT](#goj-iat-iat)、[GOJ-NBF](#goj-nbf-nbf) の値を、同一の `now` で判定します。
3つとも存在する場合でも、観測された `nbf=iat-300` や `exp=iat+300` の固定関係（GH-OIDC-TIME-OBSERVED）を要求しません。`exp > iat` のような追加の相互順序条件も、現行 GATES の受理規則としては設けません。これらを追加する場合は、外部仕様の要求か GATES の新しい制約かを明確にしたうえで別途判断します。

### GOJ-TIME-EXP 有効期限の判定

`now < exp` を満たさない JWT を拒否します。等号は拒否し、猶予を設けません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-EXP-REJECT | なし |
| Narrows | RFC7519-EXP-LEEWAY | `exp` の判定に猶予を設けず、`exp` の時刻以後の JWT を拒否する。有効期限を過ぎた JWT を資格情報として受理しないため |
| Accepts | GH-OIDC-REGISTERED-CLAIMS | `exp` を JWT の有効期限として判定する |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHN-002` | Functional Requirement |

### GOJ-TIME-IAT 発行時刻の判定

`iat <= now + L` を満たさない JWT を拒否します。
`L` は、GitHub と Lambda の時計の差を吸収するために GATES が決めた値です。
過去の側は限りません。JWT を使える期間は [GOJ-TIME-EXP](#goj-time-exp-有効期限の判定) の有効期限で判定するためです。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-REGISTERED-CLAIMS | `iat` を JWT の発行時刻として判定する。GitHub と Lambda の時計の差が `L` 以内なら受理する |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |

### GOJ-TIME-NBF 利用開始時刻の判定

`nbf` が存在するとき、`nbf <= now + L` を満たさない JWT を拒否します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-NBF-LEEWAY | 猶予を 300 秒とする。GOJ-TIME-IAT と同じく、GitHub と Lambda の時計の差を吸収するため |
| Satisfies | RFC7519-NBF-REJECT | RFC7519-NBF-LEEWAY の猶予を含めて判定する |
| Accepts | GH-OIDC-REGISTERED-CLAIMS | `nbf` を、JWT をその時刻より前に使えないことを表す時刻として判定する |
| Accepts | GH-OIDC-TIME-EXAMPLE | `nbf` が `iat` より前なので、GOJ-TIME-IAT を満たす時刻には `nbf` の判定も満たす |
| Accepts | GH-OIDC-TIME-OBSERVED | `nbf` が `iat` より前なので、GOJ-TIME-IAT を満たす時刻には `nbf` の判定も満たす |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |

## Cross-Claim Invariants

次の条件が同時に成立したときに限り、[Domain Model](domain.md) の INV-009 が定める Caller を生成できます。各 Claim の値を独立に受理しただけでは Caller を確定しません。

### GOJ-ID-FORMAT ID の表記

`repository_owner_id`、`repository_id`、`run_id`、`run_attempt` と `sub` の Owner ID・Repository ID はすべて、次の条件を満たす必要があります。

- JSON の **文字列** である。JSON 数値、`null`、boolean は拒否する。
- ASCII 数字 `[0-9]` だけで構成し、先頭に `0` を持たず、`"0"` を拒否する。`+` / `-`、空白、小数点、指数表記、非 ASCII 数字は拒否する。
- 64 bit 符号付き整数の正の範囲 `1..9223372036854775807` に収まる。

この表記は GitHub が保証した型・範囲ではなく、公式の JWT 例と観測に基づいて GATES が固定した形式です。形式の変更は明示的な設計変更として扱います。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-TYPE-EXAMPLE | `repository_id`、`repository_owner_id`、`run_attempt` の数字だけの文字列を受理する。例の `run_id` は置き換えの値で、形式を示さない |
| Accepts | GH-OIDC-CLAIM-TYPE-OBSERVED | `run_id` を数字だけの文字列に限る根拠は、この Observed の条項だけである |
| Possibly Rejects | GH-OIDC-CLAIM-ID-FORMAT | 数字以外の文字を含む ID、先頭に `0` を持つ ID、64 bit 符号付き整数の正の範囲を超える ID を拒否する。ID を正の 64 bit 符号付き整数の 10 進表記に限って、同じ ID を一つの文字列だけで表し、Claim を読み取る処理によって異なる値に読めないようにするため |
| Possibly Rejects | GH-OIDC-CLAIM-TYPE | JSON の文字列でない ID の Claim を拒否する。GitHub が型を変えたときに、暗黙に受理を広げないため |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-004` | Functional Requirement |
| `alignment` | `RULE-002` | Domain Rule |
| `alignment` | `INV-009` | Invariant |

### GOJ-ID-MATCH Subject と識別子の一致

`sub` の構文・値の形式は [GOJ-SUB-FORMAT](#goj-sub-format-sub-の形式)、共通の ID 表記は [GOJ-ID-FORMAT](#goj-id-format-id-の表記) を正本とします。Caller を確定するには、さらに次の **Claim 間の一致** を要求します。

| 条件 | 不一致時の扱い |
|---|---|
| `sub` の Owner ID = `repository_owner_id` | 拒否（認証失敗） |
| `sub` の Repository ID = `repository_id` | 拒否（認証失敗） |

Caller の確定後、固定した許可オーナーの Owner ID との一致は認可で確認します。

この一致により、Caller の Owner ID と Repository ID は、常に `repository_owner_id` と `repository_id` の値と同じになります。
そのため、`sub` の解析が依存する名前の規則（名前が `@` を含まないことなど）が崩れても、名前の文字によって別の主体の ID を Caller とすることはなく、正当な JWT を拒否するだけです。
Caller の同定は、これら 2 つの Claim がオーナーとリポジトリの ID を示すこと（GH-OIDC-REPOSITORY-OWNER-ID、GH-OIDC-REPOSITORY-ID）に依存します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-STRING-COMPARE | なし |
| Accepts | GH-OIDC-SUB-IMMUTABLE-FORMAT | `sub` の Owner ID と Repository ID は、`repository_owner_id`（GH-OIDC-REPOSITORY-OWNER-ID）と `repository_id`（GH-OIDC-REPOSITORY-ID）と同じオーナーとリポジトリの ID である |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `RULE-004` | Domain Rule |
| `alignment` | `INV-009` | Invariant |

### GOJ-CLAIMS-JSON Claims Set の JSON

Claims Set は UTF-8 の JSON オブジェクトとし、不正な UTF-8 と、エスケープ解除後に同一となる Claim 名の重複を拒否します。未使用 Claim の重複も拒否します。`iss` と `\u0069ss` の同時存在は名前の重複として拒否します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-JSON-STRICT | なし |
| Satisfies | RFC7515-JSON-TRAILING-INVALID | なし |
| Satisfies | RFC7519-CLAIM-NAME-DUPLICATE | 重複した Claim 名を持つ JWT を拒否する側を選ぶ |
| Satisfies | RFC7519-CLAIM-NAME-UNIQUE | なし |
| Satisfies | RFC7519-VALIDATE-CLAIMS-JSON | なし |
| Satisfies | RFC8725-UTF8-APPLICATION | なし |
| Satisfies | RFC8725-UTF8-IMPLEMENTATION | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-004` | Functional Requirement |

### GOJ-CLAIM-NAME-MATCH Claim 名の厳密一致

- Claim 名はエスケープ解除後の **厳密一致** で識別する。識別では、大文字小文字の同一視、Unicode 正規化、Unicode の Case Folding は行わない。`iss`、`ISS`、`iſſ` はそれぞれ別の名前として扱う。
- 検証ライブラリと Claim を読み取る処理で、同じ署名済み Claims Set の **同名・同値** を使用する。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | OIDCC-STRING-CODE-POINT | なし |
| Satisfies | OIDCC-STRING-NO-NORMALIZATION | なし |
| Satisfies | OIDCC-STRING-UNESCAPE | なし |
| Satisfies | RFC7519-STRING-COMPARE | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-004` | Functional Requirement |

### GOJ-CLAIM-NAME-ALIAS Claim 名の別名の拒否

- `iss`、`aud`、`exp`、`iat`、`nbf` の **別名** の Claim があれば、正しい `iss` などが同時にあっても拒否する。JSON デコーダーが別名を同じ Claim として読む危険を防ぐための、[Requirements](../spec/requirements.md) の FR-AUTHN-004 に従う GATES の追加制約である。
- 別名は、5 つの名前のどれかと Unicode の単純な Case Folding（[CaseFolding.txt](https://www.unicode.org/Public/UCD/latest/ucd/CaseFolding.txt) の状態 C と S）で同じ文字列に畳み込まれ、その名前自体とは異なる名前とする。5 つの名前の文字では、各 ASCII 英字の大文字と小文字、および `s`、`S`、`ſ`（U+017F）がそれぞれ同じ文字に畳み込まれる。別名は `iss` の 17 個（`ISS`、`iſſ`、`iſs` など）と、ほかの 4 つの名前の各 7 個（`AUD`、`eXp` など）の計 45 個である。
- 完全な Case Folding（状態 F）とトルコ語用の対応（状態 T）は使わない。そのため、`iß` と `İss` は別名ではなく、未知の Claim として扱う。`ıss` も、`ı`（U+0131）がどの Case Folding でも `i` に畳み込まれないため、未知の Claim として扱う。範囲を単純な Case Folding に揃えるのは、検証ライブラリの JSON デコーダーが Claim 名を同一視する範囲がこれと一致し、`iß` のような名前は `iss` として読まれないためである。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-CLAIM-UNKNOWN-IGNORE | 5 つの名前の別名の Claim は、FR-AUTHN-004 が拒否を求める Claim で、条項の Condition（アプリケーションが特定の処理を要求していない）に当たらない。JSON デコーダーが別名を同じ Claim として読む危険を防ぐため、JWT ごと拒否する |
| Accepts | GH-OIDC-DISCOVERY-CLAIMS | `claims_supported` の 36 個の名前は、どれも 5 つの名前の別名ではない |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-004` | Functional Requirement |

### GOJ-TRIGGER-ATTRIBUTES ワークフロー起動属性への転送

任意・監査用 Claim は JSON 文字列として読み取れた場合だけワークフロー起動属性に転送します。型違い・欠落は拒否せず、構造化ログではエスケープします。未知 Claim をワークフロー起動属性に取り込みません。

| Relation | Clause | Note |
|---|---|---|
| Accepts | GH-OIDC-CLAIM-PRESENCE | 任意・監査の Claim がなくても拒否しない |
| Accepts | GH-OIDC-CLAIM-TYPE | 任意・監査の Claim が JSON の文字列でなくても拒否しない |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |

### GOJ-VERIFIED-CLAIMS-SET 署名検証済みの Claims Set の記録

署名検証を通った Claims Set は、Claim の分類によらずすべての Claim を、ワークフロー起動属性とは別に調査用として監査記録へ残します（[Requirements](../spec/requirements.md) の FR-OPS-003）。残した Claim は、認証とワークフロー起動属性には使いません。認可に使うのは、[GOJ-CLAIM-CONDITION](#goj-claim-condition-許可-caller-の-claim-の条件との照合) の照合だけです。各 Claim の分類はこの記録によって変わりません。

| Relation | Clause | Note |
|---|---|---|
| None | なし | Claims Set を記録するだけで、受理と拒否を決めない |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-OPS-003` | Functional Requirement |

### GOJ-CLAIM-CONDITION 許可 Caller の Claim の条件との照合

署名検証を通った Claims Set のどの Claim も、Claim の分類によらず、保護対象の一覧とリポジトリポリシーの許可 Caller の Claim の条件として照合され得ます（[Requirements](../spec/requirements.md) の FR-AUTHZ-009、FR-AUTHZ-011、[Domain Model](domain.md) の RULE-017）。
照合は次の規則で行います。

- Claim は、エスケープ解除後の名前の厳密一致で引く（[GOJ-CLAIM-NAME-MATCH](#goj-claim-name-match-claim-名の厳密一致) と同じ）
- 値は、JSON のエスケープを解いた後の文字列と、条件の値の文字列を、コードポイント列の完全一致で比べる。パターン、前方一致、大文字小文字の同一視、Unicode 正規化を行わない
- Claims Set にない Claim と、値が JSON の文字列でない Claim（数値、真偽値、配列、オブジェクト、`null`）は、どの条件の値とも一致しない
- 照合に使う Claim の値に、文字種、形式、ほかの Claim との一致の検査を加えない。Claims Set 全体の検証（署名、JSON、UTF-8、Claim 名の重複と別名）は、照合の前に済んでいる

照合は受理の条件ではなく、Claim ごとの受理の分類と受理条件を変えません。
値を検証しないのは、条件が必ず `repository_id` と `repository` を含み、すべての組と一致するときだけ満たされるため、どの Claim を条件に加えても許す範囲が狭まるだけで、書き誤った条件も形のおかしい Claim も、一致しないだけで拒否の側に倒れるためです。
文字列でない値を一致させないのは、数値や配列と条件の文字列の比べ方を決めないためです。

| Relation | Clause | Note |
|---|---|---|
| None | なし | JWT の受理と拒否を決めない。受理した JWT の Claims Set を、認可で許可 Caller の条件と照合するだけである |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHZ-009` | Functional Requirement |
| `alignment` | `FR-AUTHZ-011` | Functional Requirement |
| `alignment` | `RULE-017` | Domain Rule |

### GOJ-DYNAMIC-CLAIM Discovery に掲載されない動的 Claim

**GATES の設計**：`repo_property_*` は現在すべて未使用です。存在・欠落・値・型を認証とワークフロー起動属性の根拠とせず、存在するだけで JWT を拒否しません。署名検証を通った Claims Set の一部として、調査用に監査記録へ残します（[GOJ-VERIFIED-CLAIMS-SET](#goj-verified-claims-set-署名検証済みの-claims-set-の記録)）。例えば `repo_property_business_unit` や `repo_property_pci_compliant` を追加しても、必須 Claim の検証結果は変えません。将来 GitHub が追加する未知 Claim も同様です。ただし Claims Set 全体の JSON の妥当性、名前の重複、署名検証は引き続き必要です。
`repo_property_*` も、ほかの Claim と同じく許可 Caller の Claim の条件に書けます（[GOJ-CLAIM-CONDITION](#goj-claim-condition-許可-caller-の-claim-の条件との照合)）。条件は必須の `repository_id` と `repository` に重ねるだけで、許す範囲を狭めるだけのため、属性の意味・信頼性・変更権限を GATES は評価せず、受理条件も変えません。複数選択の属性のように値が文字列でない Claim は、どの条件の値とも一致しません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-CLAIM-UNKNOWN-IGNORE | `repo_property_*` と、将来 GitHub が加える未知の Claim を無視する |
| Accepts | GH-OIDC-REPO-PROPERTY-PRESENCE | なし |
| Accepts | GH-OIDC-REPO-PROPERTY-VALUE | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHZ-009` | Functional Requirement |
| `alignment` | `FR-OPS-003` | Functional Requirement |

## Standard Clauses Not Applied

GATES の役割に当たる強い規範と推奨の規範の条項のうち、Claims Set を扱い、GATES に適用しない条項です。
直列化、JOSE Header、Discovery、JWK を扱う条項は [OIDC JWT Signature](oidc-jwt-signature.md) に挙げます。

| Clause | Reason |
|---|---|
| OIDCC-ACR-LEVEL-0 | ID Token の `acr` に限る。GATES 用 OIDC JWT は ID Token の要件を満たさず、GATES は `acr` を判定に使わない |
| OIDCC-CLAIM-UNKNOWN-IGNORE | ID Token に限る（[OIDC JWT Profile](oidc-jwt-profile.md) の ID Token の要件との関係）。GATES は未知の Claim を GOJ-DYNAMIC-CLAIM で無視する |
| OIDCC-CODE-ACR | Authorization Code Flow の Token Response に含まれる ID Token で、`acr` を求めた場合に限る。GATES は認証要求を送らない |
| OIDCC-CODE-AUD-CLIENT | Authorization Code Flow の Token Response に含まれる ID Token に限る。GATES は `client_id` を持たない |
| OIDCC-CODE-AUD-UNTRUSTED | Authorization Code Flow の Token Response に含まれる ID Token に限る。GATES は GOJ-AUD で要素が複数の `aud` を拒否する |
| OIDCC-CODE-AUTH-TIME | Authorization Code Flow の Token Response に含まれる ID Token で、`auth_time` を求めた場合に限る。GATES は認証要求を送らない |
| OIDCC-CODE-AZP-EXTENSION | Authorization Code Flow の Token Response に含まれる ID Token で、`azp` を含める拡張を使う場合に限る。GATES はその拡張を使わない |
| OIDCC-CODE-EXP | Authorization Code Flow の Token Response に含まれる ID Token に限る。GATES は GOJ-TIME-EXP で `exp` を判定する |
| OIDCC-CODE-ISS-MATCH | Authorization Code Flow の Token Response に含まれる ID Token に限る。GATES は GOJ-ISS で `iss` を固定の Issuer と照合する |
| OIDCC-CODE-NONCE | 認証要求で `nonce` を送った場合に限る。GATES は認証要求を送らない |
| OIDCC-CODE-NONCE-REPLAY | 認証要求で `nonce` を送った場合に限る。GATES は認証要求を送らない |
| OIDCC-CODE-VALIDATE | Authorization Code Flow の Token Response に含まれる ID Token に限る |
| OIDCC-EXP-REJECT | ID Token に限る。GATES は GOJ-TIME-EXP で RFC7519-EXP-REJECT を満たす |
| OIDCC-HYBRID-AUTHORIZATION-ENDPOINT | Hybrid Flow の ID Token に限る |
| OIDCC-HYBRID-TOKEN-ENDPOINT | Hybrid Flow の ID Token に限る |
| OIDCC-IMPLICIT-NONCE | Implicit Flow の ID Token に限る。`nonce` の照合は認証要求を前提とする |
| OIDCC-IMPLICIT-NONCE-REPLAY | Implicit Flow の ID Token に限る。`nonce` の照合は認証要求を前提とする |
| OIDCC-IMPLICIT-VALIDATE | Implicit Flow の ID Token に限る |
| OIDCC-NONCE-VERIFY | ID Token に限る。`nonce` の照合は認証要求を前提とし、GATES は認証要求を送らない |
| OIDCC-SPACE-DELIMITER | GATES は空白区切りの文字列（`scope` など）を扱わない |
| RFC7519-JTI-ISSUERS-UNIQUE | 複数の Issuer を使うアプリケーションに限る。GATES の Issuer は一つに固定する（GOJ-ISS） |

## Verification Cases

| 対象 | 受理例・拒否例の焦点 | 期待結果 |
|---|---|---|
| `sub` | 不変形式、旧形式、`@` の過不足、`:` 欠落、カスタマイズ形式 | 構文と ID 一致を満たす場合だけ受理 |
| `sub` の長さ・文字種 | ASCII 255文字、256文字、非 ASCII、長い ref / Environment | ASCII 255文字以内のみ受理 |
| `iss` | 固定 Issuer、末尾に `/` を付けた値、大文字小文字だけ異なる値、パスを付けた別の Issuer、配列、JSON 数値、欠落 | 固定 Issuer と完全一致する文字列だけ受理 |
| `aud` | GATES 用1件、文字列1件と配列1件、配列に空要素や別 Audience を含む場合、AWS 用 Audience | GATES 用の1要素だけを受理 |
| NumericDate | 数値整数、数字文字列、小数、指数、範囲外、`exp=now`、`exp=now+1` | 整数・範囲・各時刻条件を満たすものだけ受理 |
| 不変 ID | `"1"`、`"0"`、`"01"`、JSON 数値、符号、64 bit 範囲外、`sub` との不一致 | 正の整数文字列および一致だけ受理 |
| `run_attempt` | `"1"`、`"0"`、欠落 | `"0"` と欠落は拒否 |
| 任意・監査 | `environment` 欠落、監査 Claim の型違い、制御文字入りの文字列 | 認証は継続し、ログでは安全に記録 |
| Claim 名の比較 | `iss`、`ISS`、`iſſ`、`iſS` のような混在、`iß`、`İss`、`ıss`、`\u0069ss`、同時存在 | 厳密一致。GOJ-CLAIM-NAME-ALIAS の 45 個の別名は拒否し、`iß`、`İss`、`ıss` は別名として扱わない。エスケープ解除後の重複は拒否 |
| 動的 Claim | `repo_property_*` の文字列・複数選択・真偽値文字列、未知 Claim | 追加 Claim があっても、必須 Claim が成立すれば認証を妨げない |
| Claim の条件との照合 | 条件と同じ値、大文字小文字だけ異なる値、欠落した Claim、数値・配列・真偽値の Claim、エスケープした文字を含む値、未知 Claim と `repo_property_*` | エスケープ解除後の文字列が完全に一致する組だけが条件を満たし、受理と拒否は変わらない |
| Claims Set の記録 | 署名検証の前の拒否、署名検証の後の Claim の拒否、認証の成功、制御文字入りの値、未知 Claim | 署名検証を通った場合だけ、未知 Claim を含むすべての Claim を残し、制御文字はエスケープする |
| JSON の曖昧さ | 重複 Claim 名、Unicode エスケープによる重複、不正 UTF-8 | 署名が正しくても拒否 |

## References

- [OIDC JWT Profile](oidc-jwt-profile.md) — 対象のトークン、規則の書き方、関係の読み方、GATES の役割
- [Requirements](../spec/requirements.md) — `alignment` の `FR-` の要求
- [Domain Model](domain.md) — `alignment` の `RULE-` と `INV-`
- [RFC 7515 JSON Web Signature](../external/standards/rfc7515.md) — `RFC7515-` の条項
- [RFC 7519 JSON Web Token](../external/standards/rfc7519.md) — `RFC7519-` の条項
- [RFC 8725 JWT Best Current Practices](../external/standards/rfc8725.md) — `RFC8725-` の条項
- [OpenID Connect Core 1.0](../external/standards/oidc-core.md) — `OIDCC-` の条項
- [GitHub Actions OIDC Constraints](../external/github/oidc.md) — `GH-OIDC-` の条項
- [GitHub OIDC Discovery](../research/github/oidc-discovery.md) — `claims_supported`
- [GitHub OIDC JWT](../research/github/oidc-jwt.md) — 6件の JWT 観測
- [GitHub OIDC Custom Audience](../research/github/custom-audience.md) — Audience を指定した JWT の観測と、GitHub が発行を拒否した Audience
- [RFC 7519 — JSON Web Token](https://www.rfc-editor.org/rfc/rfc7519.html)
- [Unicode Character Database — CaseFolding.txt](https://www.unicode.org/Public/UCD/latest/ucd/CaseFolding.txt)（Claim 名の別名の範囲）
- [GitHub — OpenID Connect reference](https://docs.github.com/en/actions/reference/security/oidc)
