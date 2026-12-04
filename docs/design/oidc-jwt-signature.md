# OIDC JWT Signature

本ドキュメントは、GATES 用 OIDC JWT の直列化、JOSE Header、署名の検証鍵に GATES が課す受理条件を定めます。
Claims Set の受理条件は [OIDC JWT Claims](oidc-jwt-claims.md) に定めます。
対象のトークン、規則の ID と書き方、外部仕様の条項との関係の読み方、GATES の役割に当たる Actor、GATES 用 OIDC JWT と ID Token の要件との関係は、[OIDC JWT Profile](oidc-jwt-profile.md) に従います。

Discovery / JWKS の取得時刻、キャッシュの存続、再取得の上限、タイムアウト、応答サイズ、失敗時の戻り値は本ドキュメントの受理条件ではなく、OIDC Verifier のコンポーネント設計が扱います。

本ドキュメントの規則が GitHub の発行に依存するのは、JWT と鍵情報の形（`alg`、`kid` の形と一意性、鍵の種類と法の長さ、Discovery と JWKS の置き場所と TLS 1.3 での提供）です。
どの規則がどの発行に依存するかは、各規則の Accepts の行に示します。
多くは Evidence が Published か Observed の条項で、GitHub が保証した形ではありません。
GitHub が形を変えると、規則は変わった JWT か鍵を受理せず、GATES は認証に失敗するか、使用可能な鍵を得られずに終わります。
受理する JWT の範囲は広がらず、影響は可用性にとどまります。
いくつかの規則（GOJ-HEADER-KEY-REFERENCE、GOJ-HEADER-UNKNOWN、GOJ-X5C-KEY）は、受理と拒否の一部を検証ライブラリの解析の挙動で決めます。
ライブラリを更新するときは、その挙動が規則のとおりであることを確かめます。

## Serialization

### GOJ-SERIALIZATION-COMPACT JWS Compact Serialization

JWS Compact Serialization だけを受理し、3部分以外の形、JSON Serialization、Base64url 以外の文字、余分な padding・空白は拒否します。

JWT の生の文字列に CR / LF を含む場合も拒否します。JWS Compact Serialization の符号化された構成要素に改行を含めることはできず、検証ライブラリが読み飛ばす挙動を受理条件の代用にしません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-BASE64URL-FORMAT | なし |
| Satisfies | RFC7515-COMPACT-FORMAT | なし |
| Satisfies | RFC7515-KEY-HEADER-PROTECT | JWS Compact Serialization だけを受理するため、`kid` を含む JOSE Header はすべて JWS Protected Header で、署名が完全性を保護する。信頼の判断に鍵だけを使う場合の例外には頼らない |
| Satisfies | RFC7519-IMPL-ENCRYPTED-OPTIONAL | 暗号化した JWT に対応せず、JWE Compact Serialization を拒否する |
| Satisfies | RFC7519-SERIALIZATION | なし |
| Satisfies | RFC7519-VALIDATE-HEADER-BASE64URL | なし |
| Satisfies | RFC7519-VALIDATE-JWS-OR-JWE | `.` で区切った部分の数で JWS と判別し、5 つの部分の JWE Compact Serialization を拒否する |
| Satisfies | RFC7519-VALIDATE-MESSAGE-BASE64URL | JWS Payload を改行や空白を含まずに Base64url デコードできることを確かめる |
| Satisfies | RFC7519-VALIDATE-PERIOD | なし |
| Narrows | RFC7519-SERIALIZATION | JWE Compact Serialization を拒否する。GATES 用 OIDC JWT は署名した JWT で、GATES は復号の鍵を持たないため |
| Accepts | GH-OIDC-HEADER-OBSERVED | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |

## JOSE Header

### GOJ-HEADER-JSON JOSE Header の JSON

JOSE Header で、エスケープ解除後に同一となる JSON 名の重複や不正な UTF-8 を拒否します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-HEADER-NAME-DUPLICATE | 重複した Header Parameter 名を持つ JWS を拒否する側を選ぶ |
| Satisfies | RFC7515-HEADER-NAME-UNIQUE | なし |
| Satisfies | RFC7515-JSON-STRICT | なし |
| Satisfies | RFC7515-JSON-TRAILING-INVALID | なし |
| Satisfies | RFC7519-VALIDATE-HEADER-JSON | なし |
| Satisfies | RFC8725-UTF8-APPLICATION | なし |
| Satisfies | RFC8725-UTF8-IMPLEMENTATION | なし |
| Accepts | GH-OIDC-HEADER-OBSERVED | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |

### GOJ-HEADER-ALG `alg`

必須。`RS256` のみ。`none`、`PS256` 等は拒否します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-ALG-APPLICATION-ACCEPTABLE | なし |
| Satisfies | RFC7515-ALG-REQUIRED | なし |
| Satisfies | RFC7515-ALG-UNDERSTAND | なし |
| Satisfies | RFC7515-STRING-COMPARE | なし |
| Satisfies | RFC7518-NONE-ACCEPT-DEFAULT | なし |
| Satisfies | RFC7518-NONE-GLOBAL | なし |
| Satisfies | RFC7519-ALG-ACCEPTABLE | なし |
| Satisfies | RFC8725-ALG-AGILITY | GOJ-HEADER-ALG、GOJ-JWK-ALG、GOJ-SIGNATURE は同じ一つのアルゴリズムを受理し、3 つの同時の改訂でそのアルゴリズムを入れ替える |
| Satisfies | RFC8725-ALG-CURRENT | なし |
| Satisfies | RFC8725-ALG-NONE-CONSUME | なし |
| Satisfies | RFC8725-ALG-SET-RESTRICT | なし |
| Satisfies | RFC8725-ALG-SET-SPECIFY | GATES は、受理するアルゴリズムを `RS256` だけとしてライブラリに指定する |
| Narrows | RFC7515-ALG-FORMAT | `RS256` のほかの値を拒否する。GitHub が公開する署名のアルゴリズムが `RS256` だけで、ほかのアルゴリズムを受理すると、アルゴリズムの取り違えを使った攻撃の余地が残るため（FR-AUTHN-005） |
| Accepts | GH-OIDC-DISCOVERY-ALG | なし |
| Accepts | GH-OIDC-HEADER-EXAMPLE | なし |
| Accepts | GH-OIDC-HEADER-OBSERVED | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHN-005` | Functional Requirement |
| `alignment` | `RULE-006` | Domain Rule |

### GOJ-HEADER-KID `kid`

必須。空でない JSON 文字列とし、JWKS 内の使用可能な鍵を選択するために利用します（[GOJ-JWKS-KID](#goj-jwks-kid-kid-による鍵の選択)）。値は大文字小文字を区別します。`kid` は外部 URL やファイルパスとして解釈せず、固定した Issuer の JWKS 内で鍵を引くためだけに使います。`kid` を特定の UUID / 16進数字形式に限定しません（GH-OIDC-JWKS-KID-FORMAT）。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-KID-FORMAT | なし |
| Narrows | RFC7515-KID-FORMAT | 空文字列の `kid` を拒否する。空の値では JWKS の鍵を選べないため |
| Narrows | RFC7515-KID-OPTIONAL | `kid` がない JWT を拒否する。GitHub の JWKS は複数の鍵を持ち、鍵を総当たりで試さずに一つを選ぶため |
| Accepts | GH-OIDC-HEADER-DOCUMENTED | 公式資料は `kid` の値と型を書かないため、空でない文字列であることは GH-OIDC-HEADER-KID-JWKS と GH-OIDC-JWKS-KID-FORMAT に依存する |
| Accepts | GH-OIDC-HEADER-EXAMPLE | なし |
| Accepts | GH-OIDC-HEADER-KID-JWKS | Header の `kid` は JWKS の鍵の `kid` に一致する |
| Accepts | GH-OIDC-HEADER-OBSERVED | なし |
| Accepts | GH-OIDC-JWKS-KID-FORMAT | JWKS の鍵の `kid` は、どれも空でない文字列である |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `RULE-006` | Domain Rule |

### GOJ-HEADER-TYP `typ`

存在を必須にしません。値を受理の判定と署名鍵の取得先に使いません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-HEADER-DEFINED-UNKNOWN-IGNORE | `typ` の値を使わない |
| Accepts | GH-OIDC-HEADER-DOCUMENTED | なし |
| Accepts | GH-OIDC-HEADER-EXAMPLE | なし |
| Accepts | GH-OIDC-HEADER-OBSERVED | なし |

### GOJ-HEADER-CTY `cty`

`cty` が存在する JWT は、値を問わず拒否します。`cty` を一律に拒否するのは、Nested JWT に対応しない（RFC7519-IMPL-NESTED-OPTIONAL）GATES の JWS プロファイルの追加制約です。GATES は `cty` の意味を理解したうえで拒否するため、理解しない Header Parameter の無視（RFC7515-HEADER-DEFINED-UNKNOWN-IGNORE）の対象ではありません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-IMPL-NESTED-OPTIONAL | Nested JWT に対応せず、`cty` を持つ JWT を値を問わず拒否する |
| Satisfies | RFC7519-VALIDATE-NESTED | `cty` を持つ JWT を拒否するため、Nested JWT を受理しない |
| Narrows | RFC7515-CTY-OPTIONAL | `cty` を持つ JWT を、値を問わず拒否する。GATES は Nested JWT に対応せず、Claims Set のほかの内容を受理しないため |
| Accepts | GH-OIDC-HEADER-OBSERVED | なし |
| Possibly Rejects | GH-OIDC-HEADER-PARAMETERS | `cty` を持つ JWT を拒否する。GitHub が `cty` を加えても、GATES が対応しない Nested JWT を受理しないことを優先する |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-005` | Functional Requirement |

### GOJ-HEADER-CRIT `crit`

存在すれば拒否します。`crit` が空・不正であっても受理しません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-CRIT-UNDERSTAND | なし |
| Satisfies | RFC7515-CRIT-UNSUPPORTED-INVALID | なし |
| Narrows | RFC7515-CRIT-OPTIONAL | `crit` を持つ JWT を、値を問わず拒否する。GATES は拡張を実装せず、未対応の拡張が意味する処理を無視しないため（FR-AUTHN-005） |
| Accepts | GH-OIDC-HEADER-OBSERVED | なし |
| Possibly Rejects | GH-OIDC-HEADER-PARAMETERS | `crit` を持つ JWT を拒否する。GitHub が拡張を使っても、GATES が実装しない拡張の処理を無視しないことを優先する |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-005` | Functional Requirement |

### GOJ-HEADER-B64 `b64`

`true` / `false` とも受理しません。`b64` は RFC 7797 が定める Header Parameter で、GATES は意味を理解したうえで拒否するため、理解しない Header Parameter の無視（RFC7515-HEADER-EXTENSION-UNKNOWN-IGNORE）の対象ではありません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7797-JWT-B64-FALSE | なし |
| Narrows | RFC7797-B64-OPTIONAL | `true` の `b64` も拒否する。GATES が扱う JWT は Payload を Base64url で符号化した形に限り、`b64` の扱いをライブラリに任せないため（FR-AUTHN-005） |
| Accepts | GH-OIDC-HEADER-OBSERVED | なし |
| Possibly Rejects | GH-OIDC-HEADER-PARAMETERS | `b64` を持つ JWT を拒否する。`true` の `b64` は省いた場合と同じ意味だが、受理する Header の形を限ることを優先する |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-005` | Functional Requirement |

### GOJ-HEADER-KEY-REFERENCE 鍵を参照・運ぶ Header Parameter

`jku`、`jwk`、`x5u`、`x5c`、`x5t`、`x5t#S256` を、鍵の取得先・検証鍵選択の根拠にしません。存在だけを拒否理由にしませんが、`jwk` は JWK として、`x5c` は X.509 証明書の配列として読めなければ拒否します。

GATES が使う検証ライブラリは `jwk` と `x5c` の値を読むため、GATES の実装はこの 2 つを理解する Header Parameter として扱います。読めない値の拒否は、理解した Header Parameter の値による判定で、理解しない Header Parameter の無視（RFC7515-HEADER-DEFINED-UNKNOWN-IGNORE）の対象ではありません。`jku`、`x5u`、`x5t`、`x5t#S256` は理解しない Header Parameter として、値を問わず無視します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-HEADER-DEFINED-UNKNOWN-IGNORE | `jku`、`x5u`、`x5t`、`x5t#S256` は、値を問わず受理の判定を変えない。`jwk` と `x5c` は理解したうえで、値を鍵の取得と選択に使わない |
| Satisfies | RFC8725-JKU-X5U-SSRF | `jku` と `x5u` の URL から取得しない |
| Accepts | GH-OIDC-HEADER-EXAMPLE | なし |
| Accepts | GH-OIDC-HEADER-OBSERVED | なし |
| Possibly Rejects | GH-OIDC-HEADER-PARAMETERS | JWK として読めない `jwk` と、X.509 証明書の配列として読めない `x5c` を持つ JWT を拒否する。検証ライブラリが値を解析するためで、読める値なら存在だけでは拒否しない |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `RULE-006` | Domain Rule |

### GOJ-HEADER-UNKNOWN RFC 7515 が定めない Header Parameter

RFC 7515 が定めない Header Parameter のうち、GATES の実装が理解しないものは、値を問わず無視します。未知であることだけでは拒否しません。

`nonce` は JSON の文字列でなければ拒否します。GATES が使う検証ライブラリが `nonce` を文字列として読むため、GATES の実装は `nonce` を理解する Header Parameter として扱います。この拒否は理解した Header Parameter の値による判定で、理解しない Header Parameter の無視（RFC7515-HEADER-EXTENSION-UNKNOWN-IGNORE）の対象ではありません。`b64` と `crit` は、GOJ-HEADER-B64 と GOJ-HEADER-CRIT が扱います。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-HEADER-EXTENSION-UNKNOWN-IGNORE | `nonce`、`b64`、`crit` のほかの、RFC 7515 が定めない Header Parameter は、値を問わず受理の判定を変えない |
| Satisfies | RFC7519-VALIDATE-HEADER-PARAMETERS | 受理する JOSE Header は、理解して扱う Header Parameter と、RFC 7515 が理解しないときに無視するとした Header Parameter だけを含む。`crit` に挙げた拡張は GOJ-HEADER-CRIT が拒否する |
| Possibly Rejects | GH-OIDC-HEADER-PARAMETERS | JSON の文字列でない `nonce` を持つ JWT を拒否する。検証ライブラリが `nonce` を文字列として解析するためで、ほかの未知の Header Parameter は拒否しない |

## Discovery

GitHub の Discovery の Metadata は、`authorization_endpoint` と `token_endpoint` を持ちません（GH-OIDC-DISCOVERY-MEMBERS）。
OpenID Provider には OIDCD-AUTHORIZATION-ENDPOINT-REQUIRED が課され、Implicit Flow だけを使う場合を除いて OIDCD-TOKEN-ENDPOINT-REQUIRED も課されるため、GitHub の Metadata は OpenID Provider Metadata の要求を満たしません。
ただし、Metadata の不足だけで個々の JWT の署名・Claim が不正だと断定することはできません。
GATES は、認証 Endpoint、`client_id`、`nonce` を前提にした OpenID Connect の認証フローを実行せず、Metadata のうち `issuer` と `jwks_uri` だけを使います。
完全な Discovery クライアントとして標準準拠しているとは主張しません。

### GOJ-DISCOVERY-ISSUER Discovery の取得と `issuer`

署名検証鍵は、[OIDC JWT Claims](oidc-jwt-claims.md) の GOJ-ISS の固定 Issuer の検証済み Discovery / JWKS だけから得ます。
Issuer は GOJ-ISS が固定するため、Issuer の発見は行いません。
固定 Issuer の Discovery を、サーバー証明書を検証する TLS 1.3 の HTTPS で、リダイレクトに従わずに取得し、`issuer` が固定 Issuer と **一致することを確認した Metadata** だけを使用します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | OIDCD-CONFIG-GET | なし |
| Satisfies | OIDCD-CONFIG-ISSUER-MATCH | なし |
| Satisfies | OIDCD-CONFIG-TLS-CHECK | なし |
| Satisfies | OIDCD-CONFIG-VALIDATION-ABORT | なし |
| Satisfies | OIDCD-CONFIG-VALIDATION-UNUSED | なし |
| Satisfies | OIDCD-ISSUER-DISCOVERY-OPTIONAL | Issuer の発見を省き、固定 Issuer の設定を取得する |
| Satisfies | OIDCD-STRING-CODE-POINT | なし |
| Satisfies | OIDCD-STRING-NO-NORMALIZATION | なし |
| Satisfies | OIDCD-STRING-UNESCAPE | なし |
| Satisfies | OIDCD-TLS-CERTIFICATE | なし |
| Satisfies | OIDCD-TLS-CONFIDENTIALITY | なし |
| Satisfies | OIDCD-TLS-SUPPORT | なし |
| Satisfies | RFC7515-TLS-CONFIDENTIALITY | なし |
| Satisfies | RFC7515-TLS-SERVER-IDENTITY | なし |
| Accepts | GH-OIDC-DISCOVERY-ISSUER | なし |
| Accepts | GH-OIDC-DISCOVERY-LOCATION | なし |
| Accepts | GH-OIDC-DISCOVERY-TLS | なし |
| Accepts | GH-OIDC-ISS | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `RULE-006` | Domain Rule |

### GOJ-DISCOVERY-JWKS-URI 鍵の取得先

一致を確認した Metadata の `jwks_uri` だけを JWKS の取得先として使用します。
JWKS の URL は Issuer と同じ HTTPS のホスト・ポートに制限し、Discovery と同じく TLS 1.3 で、リダイレクトに従わずに取得します。
JWT の Header やリクエストが任意の鍵取得 URL を指定することも許しません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | OIDCD-JWKS-URI-HTTPS | なし |
| Satisfies | OIDCD-TLS-CERTIFICATE | なし |
| Satisfies | OIDCD-TLS-CONFIDENTIALITY | なし |
| Satisfies | OIDCD-TLS-SUPPORT | なし |
| Satisfies | RFC7515-TLS-CONFIDENTIALITY | なし |
| Satisfies | RFC7515-TLS-SERVER-IDENTITY | なし |
| Satisfies | RFC8725-ISS-KEY-VALIDATE | GOJ-ISS とともに満たす。`iss` を固定の Issuer に限り、鍵をその Issuer の `jwks_uri` だけから得る |
| Accepts | GH-OIDC-DISCOVERY-JWKS-URI | なし |
| Accepts | GH-OIDC-DISCOVERY-TLS | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `RULE-006` | Domain Rule |

## JWK

JWK ごとの受理条件です。満たさない JWK の扱いは [GOJ-JWKS-USABLE](#goj-jwks-usable-使用可能な鍵) に定めます。

### GOJ-JWK-JSON JWK の JSON

JWK は、名前の重複のない JSON オブジェクトとします。未知の公開情報メンバーは、存在するだけでは拒否しません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7517-MEMBER-NAME-DUPLICATE | 重複したメンバー名を持つ JWK を受理しない側を選ぶ |
| Satisfies | RFC7517-MEMBER-NAME-UNIQUE | なし |
| Satisfies | RFC7517-MEMBER-UNKNOWN-IGNORE | なし |
| Accepts | GH-OIDC-JWKS-RSA-MEMBERS | なし |

### GOJ-JWK-RSA RSA 公開鍵

- `kty=RSA`。`n` と `e` は正しい Base64urlUInt として復号できる。
- RSA の法 `n` は2048 bit 以上の正の奇数、公開指数 `e` は3以上の奇数。`e` は `2^31 − 1` 以下とする。

法の素因数分解など、公開鍵だけでは確認できない性質まで保証するものではありません。公開鍵の構築に失敗する場合は署名不一致と読み替えず、受理条件を満たさない JWK として扱います。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7518-BASE64URLUINT-FORMAT | なし |
| Satisfies | RFC7518-BASE64URLUINT-MINIMAL | なし |
| Satisfies | RFC7518-RS-KEY-SIZE | なし |
| Satisfies | RFC7518-RSA-E-FORMAT | なし |
| Satisfies | RFC7518-RSA-KTY | なし |
| Satisfies | RFC7518-RSA-N-FORMAT | なし |
| Satisfies | RFC7518-RSA-PUBLIC-MEMBERS | なし |
| Narrows | RFC7517-KTY-FORMAT | `RSA` のほかの `kty` の JWK を受理しない。`RS256` の検証に使える鍵は RSA 公開鍵だけのため |
| Narrows | RFC7518-RSA-E-FORMAT | 偶数か 3 未満か `2^31 − 1` を超える `e` の JWK を受理しない。RSA 公開鍵として妥当でない値と、署名の検証で拒否される値を、署名の不一致に見せないため |
| Narrows | RFC7518-RSA-N-FORMAT | 偶数の `n` の JWK を受理しない。RSA 公開鍵として妥当でない値を、署名の不一致に見せないため |
| Accepts | GH-OIDC-JWKS-MODULUS | なし |
| Accepts | GH-OIDC-JWKS-RSA-MEMBERS | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-005` | Functional Requirement |

### GOJ-JWK-KID JWK の `kid`

`kid` は空でない JSON 文字列とします。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7517-KID-FORMAT | なし |
| Narrows | RFC7517-KID-FORMAT | 空文字列の `kid` の JWK を受理しない。JWT の `kid` で選べないため |
| Narrows | RFC7517-KID-OPTIONAL | `kid` がない JWK を受理しない。JWT の `kid` で選べないため |
| Accepts | GH-OIDC-JWKS-KID-FORMAT | `kid` の形式を限らない |
| Accepts | GH-OIDC-JWKS-RSA-MEMBERS | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `RULE-006` | Domain Rule |

### GOJ-JWK-USAGE `use` と `key_ops`

`use` が存在すれば `sig`、`key_ops` が存在すれば文字列の配列で `verify` を含み、重複がない。`use` と `key_ops` が両方存在する場合は、`use=sig` と整合させるため、`key_ops` の値を `sign` と `verify` に限る（`["verify"]` と `["sign", "verify"]` を受理する）。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7517-KEY-OPS-DUPLICATE | なし |
| Satisfies | RFC7517-USE-KEY-OPS-CONSISTENT | なし |
| Narrows | RFC7517-KEY-OPS-FORMAT | `verify` を含まない `key_ops` の JWK と、`use` もある場合に `sign` と `verify` のほかの値を含む `key_ops` の JWK を受理しない。署名の検証に使えると表した鍵だけを使うため |
| Narrows | RFC7517-USE-FORMAT | `sig` のほかの `use` の JWK を受理しない。署名の検証に使えると表した鍵だけを使うため |
| Accepts | GH-OIDC-JWKS-RSA-MEMBERS | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-005` | Functional Requirement |

### GOJ-JWK-ALG JWK の `alg`

`alg` が存在すれば `RS256` とします。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC8725-KEY-ALG-SINGLE | なし |
| Narrows | RFC7517-ALG-FORMAT | `RS256` のほかの `alg` の JWK を受理しない。一つの鍵を一つのアルゴリズムだけで使うこと（RFC8725-KEY-ALG-SINGLE）に従うため |
| Accepts | GH-OIDC-JWKS-RSA-MEMBERS | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-005` | Functional Requirement |

### GOJ-X5C-KEY 鍵の証明書のメンバー

`x5c` があれば、1件以上の文字列を含む配列として読み、各要素が Base64 DER の X.509 証明書として解析できることを要求します。先頭証明書には RSA 公開鍵を要求し、その `n` / `e` を JWK と一致させます。証明書に Key Usage がある場合は、JWK の `use` と `key_ops` の有無によらず、`digitalSignature` を要求します。`alg=RS256` は証明書の公開鍵アルゴリズムと整合させ、**証明書自身の発行者による署名アルゴリズムが `RS256` と同じであることは要求しません**。RFC7517-X5C-MEMBERS-CONSISTENT は `alg` に対応する証明書のフィールドを定めていないため、GATES はこれを公開鍵のアルゴリズムと解釈します。発行者の署名アルゴリズムは発行者が証明書に署名した方式であり、この鍵で JWT を検証する方式ではないためです。これらに不一致があれば、その JWK は受理条件を満たしません。`x5c` 自体は必須ではありません。

`x5t` と `x5t#S256` があれば、Base64url で正しく符号化された SHA-1 と SHA-256 の指紋の長さであることを要求し、`x5c` もあれば先頭証明書の指紋と一致させます。`x5c` がなければ、指紋の証明書の鍵が JWK の鍵と一致すること（RFC7517-X5T-KEY-MATCH、RFC7517-X5T-S256-KEY-MATCH）は確かめません。指紋だけでは証明書を得られないためです。`x5u` があれば、検証ライブラリが URL として解析できることを要求します。`x5u` の URL から証明書を取得しません。ライブラリの解析が受理する範囲は RFC 3986 の URI と一致せず、URI でも拒否する値（IPvFuture のホスト、ホスト名の中のパーセントエンコードなど）と、URI でなくても受理する値（スキームのない相対参照など）があります。GATES は `x5u` の値を使わないため、URI でない値を受理しても署名の検証は変わりません。これらに不一致があれば、その JWK は受理条件を満たしません。

`x5c` の証明書を新たな信頼アンカーにはせず、PKIX の認証パス全体の信頼性やルート証明書の信頼性を判定する方式も採りません。署名検証鍵は引き続き固定 Issuer の JWKS によって信頼します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | OIDCD-JWKS-X5C-BARE-KEY-MATCH | なし |
| Satisfies | OIDCD-JWKS-X5C-BARE-KEY-PRESENT | `n` と `e` は GOJ-JWK-RSA が求める |
| Satisfies | RFC7517-X5C-FORMAT | なし |
| Satisfies | RFC7517-X5C-KEY-MATCH | なし |
| Satisfies | RFC7517-X5C-MEMBERS-CONSISTENT | `use`、`key_ops`、`alg` を先頭の証明書の Key Usage と公開鍵のアルゴリズムに、`x5t` と `x5t#S256` を先頭の証明書の指紋に整合させる |
| Satisfies | RFC7517-X5T-FORMAT | なし |
| Satisfies | RFC7517-X5T-S256-FORMAT | なし |
| Narrows | RFC7517-X5C-MEMBERS-CONSISTENT | `use` も `key_ops` もない JWK でも、Key Usage を持つ先頭の証明書に `digitalSignature` を求める。GATES は鍵を署名の検証だけに使うため |
| Narrows | RFC7517-X5U-FORMAT | 検証ライブラリが URL として解析できない URI の `x5u` を持つ JWK を受理しない。JWK の解析を検証ライブラリだけに任せ、`x5u` を取り除くような入力の書き換えで、解析の扱いを二通りにしないため。記録した GitHub の JWKS は `x5u` を持たない（GH-OIDC-JWKS-RSA-MEMBERS） |
| Accepts | GH-OIDC-JWKS-X5C | なし |
| Accepts | GH-OIDC-JWKS-X5C-KEY | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-005` | Functional Requirement |

### GOJ-X5C-CHAIN `x5c` の証明書の関係

`x5c` に2件目以降の証明書がある場合は、後続の証明書が直前の証明書の発行者であることを署名関係で確認します。不一致があれば、その JWK は受理条件を満たしません。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7517-X5C-CHAIN | なし |
| Accepts | GH-OIDC-JWKS-X5C | 証明書が 1 個の `x5c` には、確かめる関係がない |
| Possibly Rejects | GH-OIDC-JWKS-X5C-CHAIN | 2 個目以降の証明書が直前の証明書に署名していない `x5c` を持つ JWK を受理しない。RFC7517-X5C-CHAIN が後続の証明書に求める関係であり、その鍵で署名した JWT は、ほかに一致する鍵がなければ認証失敗になる |

## JWK Set

取得・キャッシュ・再取得の手順はコンポーネント設計が担当します。Discovery / JWKS の通信失敗・HTTP エラー・読み取り失敗は、JWT 自体の不正とは区別し、コンポーネント設計の外部障害分類に従います。

### GOJ-JWKS-FORMAT JWK Set の構造

JWKS の JSON 不正、`keys` が配列でない、集合ルートに名前の重複がある場合は、集合全体を拒否し、内部障害とします。`keys` のほかのメンバーは無視します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7517-JWKS-KEYS-REQUIRED | `keys` が配列であることを求め、配列の要素のうち JWK として読めないものは除外する（GOJ-JWKS-USABLE）。使う鍵は、配列の中の JWK に限られる |
| Satisfies | RFC7517-JWKS-MEMBER-NAME-DUPLICATE | 重複したメンバー名を持つ JWK Set を受理しない側を選ぶ |
| Satisfies | RFC7517-JWKS-MEMBER-NAME-UNIQUE | なし |
| Satisfies | RFC7517-JWKS-MEMBER-UNKNOWN-IGNORE | なし |
| Accepts | GH-OIDC-JWKS-RSA-MEMBERS | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-OPS-004` | Functional Requirement |
| `alignment` | `QR-003` | Quality Requirement |

### GOJ-JWKS-SECRET 秘密情報を含む JWK Set

JWKS 内のいずれかの JWK が `kty=oct`、または `kty` を問わず秘密鍵・対称鍵の値のメンバー（対称鍵の `k`、秘密鍵の `d`、`p`、`q`、`dp`、`dq`、`qi`、`oth`、AKP 鍵の秘密鍵の `priv`）を含む場合は、名前の重複などでその JWK を JWK として読めなくても、またほかに使用可能な鍵があっても、JWKS 全体を拒否し、内部障害とします。該当する値はログ・エラー応答に出しません。
どのメンバーが秘密の情報かは、RFC7518-EC-PRIVATE-D、RFC7518-RSA-PRIVATE-MEMBERS、RFC7518-OCT-KEY-VALUE、RFC9964-AKP-PRIV-PUBLIC-KEY に従います。

秘密鍵・対称鍵の値を含む JWKS は OpenID Provider が作ってはならないもので（OIDCD-JWKS-NO-PRIVATE）、その JWK だけを除外せず集合全体を拒否するのは GATES の追加制約です。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | OIDCD-JWKS-NO-PRIVATE | なし |
| Satisfies | RFC7518-OTH-UNSUPPORTED-NOT-USE | GATES は秘密鍵に対応しない。`oth` を含む JWK があれば JWK Set 全体を拒否し、その鍵を含むどの鍵も使わない |
| Satisfies | RFC9964-AKP-PRIV-PUBLIC-KEY | なし |
| Accepts | GH-OIDC-JWKS-RSA-MEMBERS | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-OPS-004` | Functional Requirement |
| `alignment` | `QR-004` | Quality Requirement |

### GOJ-JWKS-USABLE 使用可能な鍵

JWK の受理条件（GOJ-JWK-JSON、GOJ-JWK-RSA、GOJ-JWK-KID、GOJ-JWK-USAGE、GOJ-JWK-ALG、GOJ-X5C-KEY、GOJ-X5C-CHAIN）をすべて満たし、RSA 公開鍵として検証処理に渡せる JWK を **使用可能な鍵** とします。これは署名の一致を意味しません。受理条件を満たさない JWK は **除外した JWK** とし、保持しません。

JWKS の扱いは、除外した後の使用可能な鍵の数で決まります。

| 除外した後の使用可能な鍵の数 | GATES の扱い・最終エラー |
|---|---|
| 0 件 | 検証基盤の異常。内部障害 |
| 1 件以上 | 使用可能な鍵だけで鍵の選択に進む（GOJ-JWKS-KID） |

除外した JWK は、JWT の判定とは別に、運用者が Issuer の鍵情報の不整合に気付けるよう記録します。記録の方法はコンポーネント設計で定めます。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7517-JWKS-KEY-IGNORE | なし |
| Accepts | GH-OIDC-JWKS-KID-FORMAT | なし |
| Accepts | GH-OIDC-JWKS-MODULUS | なし |
| Accepts | GH-OIDC-JWKS-RSA-MEMBERS | なし |
| Accepts | GH-OIDC-JWKS-X5C | なし |
| Accepts | GH-OIDC-JWKS-X5C-KEY | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-005` | Functional Requirement |
| `alignment` | `FR-OPS-004` | Functional Requirement |

### GOJ-JWKS-KID `kid` による鍵の選択

使用可能な鍵が 1 件以上ある JWKS で、JWT の `kid` に一致する使用可能な鍵の数によって扱いを決めます。
使用可能な鍵が 0 件の JWKS は、GOJ-JWKS-USABLE が内部障害とするため、この規則の対象ではありません。
除外した JWK は保持しないため、元の JWKS にない `kid` と、除外した JWK にだけ一致する `kid` は、どちらも一致する使用可能な鍵が 0 件の場合に当たります。

| JWT の `kid` に一致する使用可能な鍵の数 | GATES の扱い・最終エラー |
|---|---|
| 0 件 | 再取得規則を経て認証失敗 |
| 1 件 | その鍵を選び、署名を検証する（GOJ-SIGNATURE）。同じ `kid` の除外した JWK があっても同じ |
| 2 件以上 | 一意に選べないため、再取得規則を経て認証失敗。総当たりで検証しない |

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7515-KID-JWK-MATCH | なし |
| Satisfies | RFC7515-STRING-COMPARE | なし |
| Satisfies | RFC7517-KID-HEADER-MATCH | なし |
| Satisfies | RFC7517-STRING-COMPARE | なし |
| Narrows | RFC7517-KID-DISTINCT | JWT の `kid` が使用可能な鍵の複数に一致すれば拒否する。鍵を総当たりで試さないため |
| Accepts | GH-OIDC-HEADER-KID-JWKS | なし |
| Accepts | GH-OIDC-HEADER-OBSERVED | 鍵の選択に進む JWT は GOJ-HEADER-ALG、GOJ-HEADER-KID、GOJ-HEADER-CTY を満たす。記録した Header の `alg` は `RS256` で、`cty` を持たない |
| Accepts | GH-OIDC-JWKS-KID-DISTINCT | JWT の `kid` に一致する使用可能な鍵が 1 個に限られることは、この条項に依存する |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `RULE-006` | Domain Rule |

### GOJ-SIGNATURE 署名の検証

選んだ使用可能な鍵を、最後に `RS256` の実際の署名検証に使用します。JWT の `kid` が使用可能な鍵に1件一致したが署名が不一致の場合は、再取得規則を経て認証失敗とします。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | OIDCC-TOKEN-SIGNATURE-VALIDATE | GOJ-DISCOVERY-JWKS-URI とともに満たす。鍵を固定 Issuer の `jwks_uri` だけから得て署名を検証し、その Issuer が発行したことを確かめる |
| Satisfies | RFC7515-SIGNATURE-VALID-REQUIRED | なし |
| Satisfies | RFC7515-SIGNATURE-VALIDATE-ALG | なし |
| Satisfies | RFC7518-RS256-VALIDATE | なし |
| Satisfies | RFC7519-VALIDATE-JWS | なし |
| Satisfies | RFC8725-ALG-HEADER-MATCH | なし |
| Satisfies | RFC8725-CRYPTO-VALIDATE | なし |
| Satisfies | RFC8725-KEY-ALG-CHECK | なし |

| Relationship | Target | Target Type |
|---|---|---|
| `alignment` | `FR-AUTHN-001` | Functional Requirement |
| `alignment` | `FR-AUTHN-002` | Functional Requirement |
| `alignment` | `FR-AUTHN-005` | Functional Requirement |

## Standard Clauses Not Applied

GATES の役割に当たる強い規範と推奨の規範の条項のうち、直列化、JOSE Header、Discovery、JWK を扱い、GATES に適用しない条項です。
GATES の役割に当たる Actor は [OIDC JWT Profile](oidc-jwt-profile.md) に、Claims Set を扱う条項は [OIDC JWT Claims](oidc-jwt-claims.md) に挙げます。

| Clause | Reason |
|---|---|
| OIDCC-CODE-ALG-DEFAULT | Authorization Code Flow の Token Response に含まれる ID Token に限る。GATES は `RS256` だけを受理する（GOJ-HEADER-ALG） |
| OIDCC-CODE-ISSUER-KEYS | Authorization Code Flow の Token Response に含まれる ID Token に限る。GATES は Issuer の鍵だけを使う（GOJ-DISCOVERY-JWKS-URI） |
| OIDCC-CODE-SIGNATURE-VALIDATE | Client と Token Endpoint の直接の通信以外で受け取る ID Token に限る。GATES は GOJ-SIGNATURE で署名を検証する |
| OIDCC-IMPLICIT-SIGNATURE | Implicit Flow の ID Token に限る |
| OIDCC-SIGNING-MAC-PUBLIC-CLIENT | 公開 Client の Relying Party に限る。GATES は OpenID Provider に登録した Client ではなく、MAC による署名を受理しない（GOJ-HEADER-ALG） |
| OIDCD-CONFIG-ISSUER-ID-TOKEN | ID Token に限る。GATES は `iss`（GOJ-ISS）と Discovery の `issuer`（GOJ-DISCOVERY-ISSUER）を、同じ固定の Issuer と照合する |
| OIDCD-CONFIG-PATH-SLASH | パスを持つ Issuer に限る。固定の Issuer（GH-OIDC-ISS）はパスを持たない |
| RFC7515-ALG-SIGNATURE-MATCH | 署名の値に含まれるアルゴリズムの情報を使って検証するライブラリに限る。GATES の署名の検証が使う Go の `crypto/rsa` は、`alg` から決めたハッシュ関数で期待する値を組み立てて比べ、署名の値の中のハッシュ関数の情報を使わない |
| RFC7515-CTY-PREFIX-RESTORE | `cty` の値を使う Recipient に限る。GATES は `cty` の値を使わずに拒否する（GOJ-HEADER-CTY） |
| RFC7515-JKU-INTEGRITY | `jku` が参照する資源を取得する場合に限る。GATES は `jku` の URL から取得しない（GOJ-HEADER-KEY-REFERENCE） |
| RFC7515-JKU-SERVER-IDENTITY | `jku` が参照する資源を取得する場合に限る。GATES は `jku` の URL から取得しない（GOJ-HEADER-KEY-REFERENCE） |
| RFC7515-JKU-TLS | `jku` が参照する資源を取得する場合に限る。GATES は `jku` の URL から取得しない（GOJ-HEADER-KEY-REFERENCE） |
| RFC7515-TLS-SUPPORT | `jku` か `x5u` に対応する実装に限る。GATES は対応しない（GOJ-HEADER-KEY-REFERENCE） |
| RFC7515-TYP-PREFIX-RESTORE | `typ` の値を使う Recipient に限る。GATES は `typ` の値を使わない（GOJ-HEADER-TYP） |
| RFC7515-UNICODE-NON-BMP-REJECT | JSON の実装が基本多言語面の外の文字を保持して比較できない場合に限る。GATES が JOSE Header と Claims Set（RFC7519-CLAIMS-JWS-CONSIDERATIONS）の読み取りに使う Go の JSON の実装は、これらの文字を UTF-8 で保持して比較する |
| RFC7515-X5C-CHAIN-VALIDATE | Header の `x5c` が運ぶ証明書の鍵で JWS を検証する場合に限る（条項の本文の解釈。文言どおりには `x5c` を含むすべての JWS に及ぶ）。GATES は Header の `x5c` を鍵の特定にも信頼の判断にも使わず、鍵は固定 Issuer の JWKS だけから得る（GOJ-HEADER-KEY-REFERENCE、GOJ-DISCOVERY-JWKS-URI）。原文が検証の失敗で無効とするのは証明書と証明書の連鎖で、GATES はその証明書を使わないため、検証しても受理の判定は変わらない |
| RFC7515-X5U-INTEGRITY | `x5u` が参照する資源を取得する場合に限る。GATES は `x5u` の URL から取得しない（GOJ-HEADER-KEY-REFERENCE） |
| RFC7515-X5U-SERVER-IDENTITY | `x5u` が参照する資源を取得する場合に限る。GATES は `x5u` の URL から取得しない（GOJ-HEADER-KEY-REFERENCE） |
| RFC7515-X5U-TLS | `x5u` が参照する資源を取得する場合に限る。GATES は `x5u` の URL から取得しない（GOJ-HEADER-KEY-REFERENCE） |
| RFC7518-NONE-ACCEPT-SPECIFIED | Unsecured JWS に対応する実装に限る。GATES は対応しない（GOJ-HEADER-ALG） |
| RFC7518-NONE-PER-OBJECT | Unsecured JWS を受け入れるアプリケーションに限る。GATES は受け入れない（GOJ-HEADER-ALG） |
| RFC7518-NONE-RECIPIENT-VERIFY | `alg` が `none` の JWS に限る。GATES は `none` を拒否する（GOJ-HEADER-ALG） |
| RFC7518-PS-KEY-SIZE | RSASSA-PSS のアルゴリズムに限る。GATES は `RS256` だけを受理する（GOJ-HEADER-ALG） |
| RFC7519-IMPL-ALG-RECOMMENDED | RFC 7519 に適合する JWT の実装に限る。GATES は汎用の JWT の実装として適合を主張せず、受理するアルゴリズムを `RS256` だけに限る（GOJ-HEADER-ALG） |
| RFC7519-IMPL-ALG-REQUIRED | RFC 7519 に適合する JWT の実装に限る。GATES は汎用の JWT の実装として適合を主張せず、受理するアルゴリズムを `RS256` だけに限るアプリケーションで、`HS256` と `none` を受理しない（GOJ-HEADER-ALG の RFC7519-ALG-ACCEPTABLE） |
| RFC7797-B64-CONSISTENT | `b64` を使うアプリケーションの文脈に限る。GATES は `b64` を持つ JWT を受理しない（GOJ-HEADER-B64） |
| RFC8725-ALG-NONE-GENERATE | JWT を生成するライブラリに限る。GATES 用 OIDC JWT の検証では JWT を生成しない |
| RFC8725-CRYPTO-NESTED-VALIDATE | Nested JWT に限る。GATES は Nested JWT を受理しない（GOJ-HEADER-CTY） |

## Standard Clauses Not Followed

GATES の役割に当たる推奨の規範の条項のうち、GATES に適用されるが、GATES が従わない条項です。

| Clause | Reason |
|---|---|
| OIDCC-VALIDATION-NO-EARLY-TERMINATION | GATES の署名の検証は `RS256` の公開鍵による検証だけで（GOJ-SIGNATURE）、復号と MAC の検証を行わない。検証に使う公開鍵、署名、JWT は攻撃者も知り得る値で、誤りを見つけた時点で検証を終えても、処理時間の差から実効的な鍵長を縮める情報は得られない。標準ライブラリの検証は誤りを見つけた時点で終わるため、従うには検証を自前で実装し直すことになり、誤りを持ち込む余地のほうが大きい |
| OIDCD-TLS-BCP195 | GATES は Discovery と JWKS を TLS 1.3 だけで取得する（GOJ-DISCOVERY-ISSUER、GOJ-DISCOVERY-JWKS-URI）。BCP 195 の RFC 9325 §3.1.1 は、実装に TLS 1.2 への対応を MUST とする。BCP 195 に含まれる RFC 9852 §5 は TLS 1.2 への対応を MAY に緩めるが、対象は TLS を使う新しいプロトコルで、GATES はこの緩和に頼らない。取得先は TLS 1.3 で応答する固定 Issuer だけで（GH-OIDC-DISCOVERY-TLS）、TLS 1.2 に対応しても接続できる相手は増えないため、TLS 1.2 を省き、BCP 195 のすべてに従うとは主張しない |
| RFC8725-TYP-NEW-USE | GATES 用 OIDC JWT の型付けは発行する GitHub が決め、GATES は型付けを求められない。GATES は、同じ Issuer が発行するほかの種類の JWT と Audience で区別する（GOJ-AUD の RFC8725-KIND-EXCLUSIVE） |

## Verification Cases

| 対象 | 受理例・拒否例の焦点 | 期待結果 |
|---|---|---|
| 直列化 | 3 部分の JWS Compact Serialization、5 部分の JWE Compact Serialization、JSON Serialization、padding・空白を含む Base64url、CR / LF を含む JWT | 3 部分で、padding・空白・改行のない Base64url の JWT だけを受理 |
| JSON の曖昧さ | Header の重複名、Unicode エスケープによる重複、不正 UTF-8、UTF-16 と UTF-32 で符号化した JSON | 署名が正しくても拒否 |
| `alg` | `RS256`、`rs256`、`none`、`PS256`、`HS256`、欠落 | `RS256` だけを受理 |
| `kid` | JWKS にある `kid`、空文字列、JSON 数値、欠落 | 空でない文字列だけを受理 |
| `cty`・`crit`・`b64` | `cty=JWT` / `cty=jwt` / その他の `cty`、空の `crit`、不正な `crit`、`b64=true`、`b64=false` | 値を問わず拒否 |
| 鍵を参照・運ぶ Header | 攻撃者の URL を指す `jku`・`x5u`、`x5t`、JWK として読める `jwk` と読めない `jwk`、証明書の配列として読める `x5c` と読めない `x5c` | URL から取得せず、値を鍵の選択に使わない。読めない `jwk` と `x5c` だけを拒否 |
| `typ` と未知の Header | `typ` の欠落・`JWT`・その他の値、未知の Header Parameter、文字列の `nonce` と文字列でない `nonce` | 文字列でない `nonce` だけを拒否 |
| Discovery | 固定 Issuer と一致する `issuer` と一致しない `issuer`、リダイレクト、TLS 1.2 だけに対応する応答元、Issuer と異なるホストかポートの `jwks_uri` | 一致を確かめた Metadata の、Issuer と同じホスト・ポートの `jwks_uri` から、TLS 1.3 でリダイレクトに従わずに取得した場合だけ鍵を得る |
| JWK | 2048 bit 未満の法、偶数の `n`、`e` の 1・2・3・65537・`2^31 − 1`・`2^31`、`kid` の欠落と空文字列、`use`・`key_ops`・`alg` の不整合、メンバー名の重複 | 受理条件を満たさない JWK だけを除外し、残りの使用可能な鍵で判定を続ける。`e` は 3、65537、`2^31 − 1` だけを受理 |
| 証明書のメンバー | `x5c` の先頭の証明書と `n`・`e` の不一致、`digitalSignature` のない Key Usage、2 個以上の証明書を含む `x5c` の署名の関係、`x5t`・`x5t#S256` の長さの誤りと指紋の不一致、URL として読めない `x5u`（IPvFuture のホストを持つ URI など） | 不整合のある JWK を除外する |
| JWK Set | JSON の不正、配列でない `keys`、集合ルートの名前の重複、秘密情報を含む JWK（JWK として読めない JWK を含む）、使用可能な鍵が 0 件 | JWKS 全体を拒否し、内部障害とする。秘密情報を含む JWK は、ほかに使用可能な鍵があっても同じ |
| 鍵の選択と署名 | 使用可能な鍵 1 件に一致する `kid`、JWKS にない `kid`、除外した JWK にだけ一致する `kid`、使用可能な鍵の複数に一致する `kid`、同じ `kid` の除外した JWK と使用可能な鍵 1 件、署名の不一致 | 使用可能な鍵 1 件に一致する場合だけ、その鍵で署名を検証する。一致しない、複数に一致する、署名が一致しない場合は、再取得規則を経て認証失敗 |

## References

- [OIDC JWT Profile](oidc-jwt-profile.md) — 対象のトークン、規則の書き方、関係の読み方、GATES の役割
- [Requirements](../spec/requirements.md) — `alignment` の `FR-` と `QR-` の要求
- [Domain Model](domain.md) — `alignment` の `RULE-`
- [RFC 7515 JSON Web Signature](../external/standards/rfc7515.md) — `RFC7515-` の条項
- [RFC 7517 JSON Web Key](../external/standards/rfc7517.md) — `RFC7517-` の条項
- [RFC 7518 JSON Web Algorithms](../external/standards/rfc7518.md) — `RFC7518-` の条項
- [RFC 7519 JSON Web Token](../external/standards/rfc7519.md) — `RFC7519-` の条項
- [RFC 7797 JWS Unencoded Payload Option](../external/standards/rfc7797.md) — `RFC7797-` の条項
- [RFC 8725 JWT Best Current Practices](../external/standards/rfc8725.md) — `RFC8725-` の条項
- [RFC 9964 ML-DSA for JOSE and COSE](../external/standards/rfc9964.md) — `RFC9964-` の条項
- [OpenID Connect Core 1.0](../external/standards/oidc-core.md) — `OIDCC-` の条項
- [OpenID Connect Discovery 1.0](../external/standards/oidc-discovery.md) — `OIDCD-` の条項
- [GitHub Actions OIDC Constraints](../external/github/oidc.md) — `GH-OIDC-` の条項
- [GitHub OIDC Discovery](../research/github/oidc-discovery.md) — Discovery の公開値
- [GitHub OIDC JWKS](../research/github/oidc-jwks.md) — 鍵情報
