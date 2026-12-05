# OIDC JWT Profile

本ドキュメントは、GATES 用 OIDC JWT の受理条件を定める [OIDC JWT Claims](oidc-jwt-claims.md) と [OIDC JWT Signature](oidc-jwt-signature.md) に共通する方針を定めます。
対象のトークン、規則の ID と書き方、外部仕様の条項との関係の読み方、GATES が標準仕様に従うと示す範囲、標準仕様の条項で GATES が当たる役割です。
Profile は、GATES が外部仕様をどう使うかを定めた GATES 固有の取り決めを指し、標準化団体が定めるプロファイルではありません。

## GATES OIDC JWT

GATES 用 OIDC JWT は GitHub Actions OIDC Provider が発行し、Lambda の OIDC Verifier が検証する JWT です。
Caller の認証、監査（ワークフロー起動属性と、調査用に残す Claims Set の全体）、許可 Caller の Claim の条件との照合に使い、GATES 固有の Audience を指定して取得します。
同じジョブで取得する AWS 用 OIDC JWT とは Audience が異なる別の JWT です。

OIDC JWT Claims と OIDC JWT Signature の受理条件は、採用する設計契約です。
Go のパッケージ構成、Discovery / JWKS の取得・キャッシュ、エラー応答、信頼境界と残留リスクはそれぞれのコンポーネント設計の責務です。
Caller とその不変条件の概念的な定義は [Domain Model](domain.md) を正本とします。

## Rule ID

各規則には `GOJ-` で始まる ID を付けます。
`GOJ` は GATES 用 OIDC JWT を表します。
一つの ID は一つの判定を表し、関係する外部仕様の条項の組、`formal/` の述語、検査のどれかが異なる判定は、別の ID に分けます。
Claim ごとの規則の ID は、Claim 名を大文字にして `_` を `-` に置き換えたものです（`repository_owner_id` なら `GOJ-REPOSITORY-OWNER-ID`）。
一つの Claim に複数の判定があるときは、Claim 名から作った ID の後に、判定の内容を表す名前を続けます（`sub` の形式の GOJ-SUB-FORMAT と、長さの GOJ-SUB-LENGTH）。
JOSE Header の規則の ID は `GOJ-HEADER-` で始め、Header Parameter ごとの規則では Header Parameter 名を大文字にして続けます（`alg` なら GOJ-HEADER-ALG）。
Claim ごとでない規則の ID は、規則の内容を表す名前です（GOJ-TIME-EXP、GOJ-ID-MATCH など）。
新しい Claim の ID が既存の ID と重なるときは、既存の ID を変えず、Claim 名から作った ID の末尾に `-CLAIM` を付けます。
既存の ID の参照元が、別の規則を指すようにならないためです。

## Rule Layout

各規則は、見出しの後に次の順で書きます。
受理条件を先に読み、根拠は必要なときに表で確かめられるようにするためです。

1. GATES の受理条件と、その理由の本文
2. 外部仕様の条項との関係の表（[Relations to External Clauses](#relations-to-external-clauses)）
3. 上位の仕様との関係の表

上位の仕様との関係の表は、列を Relationship、Target、Target Type とし、規則の前提として実際に働く要求（`FR-`、`QR-`）と、ドメインの規則と不変条件（`RULE-`、`INV-`）を `alignment` の行に挙げます。
要求やドメインの規則が変わったときに、見直す規則を ID から探せるようにするためです。
同じ主題を扱うだけの要求は挙げず、前提となる要求も規則もない規則（判定に使わない Claim の多くなど）には、この表を置きません。

各規則は、JWT を受理するための条件の一つです。
規則の本文の「受理する」「許容する」は、その規則では拒否しないことを表します。
JWT を受理するのは、すべての規則を満たしたときに限ります。
規則を判定できないとき（検証鍵を取得できない、値を読めないなど）は、その規則を満たさないものとして扱い、JWT を受理しません。
「拒否する条件に当たらなければ受理する」と読むと、判定できない JWT を受理することになるためです。
判定できないことを拒否と区別して応答するか（内部障害とするなど）は、エラー応答を扱うコンポーネント設計の責務です。

OIDC JWT Claims と OIDC JWT Signature の末尾の Verification Cases は、規則ごとの受理例と拒否例（記録の規則では、記録する例と記録しない例）の索引で、テストの一覧ではありません。
期待結果は、行の対象の規則による判定で、ほかの規則は満たすものとします。
期待結果は規則の本文から導き、モデルやテストの判定から写しません。写すと、規則の読み違いを正解として固定するためです。

## Relations to External Clauses

### 関係の表

外部仕様の条項との関係の表は、1 行に一つの関係の種類（Relation）と一つの条項（Clause）を置き、補足を Note に書きます。
Relation の値は次の 5 つです。
Satisfies と Narrows は標準仕様の条項に、Accepts と Possibly Rejects は GitHub の条項に使います。

- **Satisfies**：規則に従って受理と拒否を決めれば、標準仕様の条項に従ったことになる。Actor が Recipient のように受信の側の条項なら、規則が受理する JWT は条項の下で受理してよい JWT に限られ、Actor が Issuer のように発行の側の条項や、Level が Definition の条項なら、規則が受理する JWT は条項を満たす。Level が MAY の条項が許す選択を規則が使うとき（`nbf` の判定の猶予を設けるなど）も、選択が条項の許す範囲にあることを表して Satisfies に挙げる。選択を使わないときは Narrows に挙げる
- **Narrows**：標準仕様の条項が許す入力の一部を、規則が拒否する。Level が MAY や OPTIONAL の条項が許す選択（Claim を省くことなど）や、Level が Definition の条項が表す値の形の一部を拒否する場合も含む。互換性に影響するため、狭める理由を Note に書く。理由には、防ぐ危険、従う要求、採る ID Token の要件（[ID Token の要件との関係](#id-token-の要件との関係)）のように、狭めて得るものを書き、受理する範囲を示すことや、別の規則の判定に使うことだけを理由にしない。Narrows は条項に従うことを表さないため、強い規範と推奨の規範（[GATES の役割に当たる Actor](#gates-の役割に当たる-actor)）の条項を狭める規則は、Satisfies の行にも挙げる
- **Accepts**：GitHub の条項が表す発行を、規則が受理する。その規則だけの受理を表し、ほかの規則を含めて JWT を受理することや、GitHub が今後も同じ発行をすることや、受理した JWT の Claim が GATES の想定する意味を持つこと（[GitHub の振る舞いへの依存](#github-の振る舞いへの依存)）は表さない。Evidence が Published と Observed の条項だけを根拠にした Accepts の行は、取得・観測した時点と条件での受理で、GitHub が保証した受理ではない
- **Possibly Rejects**：GitHub の条項（多くは Evidence が Unconfirmed の条項）が許す発行の一部を、規則が拒否する。Evidence が Unconfirmed の条項では、GitHub がその発行を実際に行うかは確定していないため、拒否は起こり得るものにとどまる。GATES が受け入れた既知の非互換を表し、拒否し得る発行と、それを受け入れた理由を Note に書く
- **None**：関係する条項がない

一つの規則だけでは標準仕様の条項に従ったことにならず、複数の規則を合わせて初めて従うときは、そのうちの一つの規則の Satisfies の行に挙げ、Note に合わせて満たす規則の ID を書きます。
規則のほかに、ドメインの不変条件のような前提が要るときも、その前提を Note に書きます。
前提にできるのは、ほかの規則やドメインの不変条件が別に保証する事柄に限ります。
条項に従うことそのものを前提に置くと、Satisfies が確かめるまでもなく成り立つためです。
この行の Satisfies は、Note に挙げた規則と前提を合わせた受理と拒否が条項に従うことを表します。
合わせて満たす規則のそれぞれに Satisfies の行を置かないのは、各規則が単独で条項に従うと読まれるためです。

条項の内容は、標準仕様は `docs/external/standards/` の文書、GitHub の仕様と観測は [GitHub Actions OIDC Constraints](../external/github/oidc.md) を正本とし、規則の本文には繰り返しません。
規則の本文には、GATES の判断とその理由を書きます。
公式資料から確定できない GitHub の振る舞いは GitHub Actions OIDC Constraints の Evidence が Unconfirmed の条項に、GATES がそれによって拒否し得る発行は各規則の Possibly Rejects の行に書きます。

### GitHub の振る舞いへの依存

規則が GitHub の振る舞いに依存する仕方は二つあり、関係の表が表すのは一つ目だけです。

- **受理の依存**：GitHub が条項と異なる発行をすると、規則が正当な JWT を拒否する。影響は可用性にとどまる。Accepts と Possibly Rejects の行が表す
- **意味の依存**：GitHub が条項と異なる発行をすると、規則が受理した JWT の Claim が、GATES の想定と異なる主体や値を示す（`repository_owner_id` がリポジトリのオーナーの ID を示さないなど）。影響は、別の主体を Caller とする誤った受理に及ぶ

規則が GitHub の条項に意味の依存をするときは、規則の本文に、依存する条項の ID と、条項が成り立たないときに規則の判定がどうなるかを書きます。
Accepts の行は GitHub の発行を規則が受理することだけを表し、受理した JWT の Claim が想定する意味を持つことは表さないためです。
依存する条項の Evidence が Documented でなければ、GitHub が保証していない振る舞いへの依存です。
条項が成り立たないときに誤った受理ではなく拒否になる判定を選べるときは、その判定を選び、本文にそのことを書きます（名前の規則が崩れても、ID の一致を求めることで正当な JWT を拒否するだけになる、など）。
依存によって残るリスクの評価は、信頼境界と残留リスクを扱うコンポーネント設計の責務です。

### 標準仕様に従う範囲

GATES が標準仕様に従うと示す範囲は、標準仕様の文書が条項に抽出した規定のうち、関係の表の Satisfies の行に挙げた条項です。
抽出していない規定への適合は示しません。
Satisfies は規則と条項の関係であり、コードが規則のとおりに動くことは表しません。それはテストで別に確かめます。

GATES の役割に当たる強い規範と推奨の規範の条項は、すべて Satisfies の行か、OIDC JWT Claims と OIDC JWT Signature の表（適用しない条項と、従わない条項）に挙げます（[GATES の役割に当たる Actor](#gates-の役割に当たる-actor)）。
追加で受理対象を狭くする場合は、Narrows の行で狭める条項と理由を、Possibly Rejects の行で互換性への影響を示します。
Narrows で狭められるのは、条項が許す入力に限ります。
条項が受理か無視を求める入力（理解しない Claim や Header Parameter を含む JWT など）を拒否することは、条項に従わないことで、Narrows では表せません。
そのため、無関係な新規 Claim や Header Parameter の追加だけを拒否の理由にしません。

## Roles in Standard Clauses

### GATES の役割に当たる Actor

標準仕様の条項の Actor のうち、GATES が当たるものは次のとおりです。

- **Recipient**：JWT を受け取って処理する主体。GATES は GATES 用 OIDC JWT の Recipient である
- **Relying Party**：OpenID Provider の設定と鍵を使って検証する主体。GATES は GitHub Actions OIDC Provider の Discovery と JWKS を使う主体として当たる。GATES 用 OIDC JWT は ID Token の要件を満たさないため、ID Token を受け取る主体としては当たらない（[ID Token の要件との関係](#id-token-の要件との関係)）
- **Application**：JWT を使うアプリケーション。GATES の Lambda が当たる
- **Implementation**：JWS、JWT、JWK、JWK Set を処理する実装。GATES のコードと、GATES が使うライブラリを合わせたものが当たる
- **Implementer**：標準仕様が許す選択（時刻の判定の猶予など）を決める実装者。GATES の設計が当たる
- **Library**：JWT の暗号操作を行うライブラリ。GATES が使うライブラリが当たる。ライブラリが備えない検証は、ライブラリを使う GATES のコードが補う（RFC8725-CRYPTO-VALIDATE の本文）
- **Consumer**：JWK を使う主体。GATES は GitHub Actions OIDC Provider の JWKS の JWK を署名の検証に使う主体として当たる
- **JSON Parser**、**JWS Parser**、**JWT Parser**、**JWK Parser**、**JWK Set Parser**：JOSE Header、Claims Set、JWK、JWK Set を読み取る処理。GATES のコードと、GATES が使うライブラリが当たる

Issuer、Producer、OpenID Provider、Signer は、GATES 用 OIDC JWT と鍵情報を作る GitHub が当たる Actor で、GATES の役割ではありません。
これらの Actor の条項も、GATES が受理する JWT がその条項を満たすことを規則が保証する場合は、Satisfies の行に挙げます（`exp` を NumericDate に限る RFC7519-EXP-NUMERICDATE など）。
この Satisfies は、受理する JWT が条項を満たすことを表し、GATES が Issuer の義務を果たすことや、条項が Recipient に拒否を求めることは表しません。

Actor がこの一覧にある条項のうち、Level が MUST、MUST NOT、REQUIRED、SHALL、SHALL NOT の条項を **強い規範**、SHOULD、SHOULD NOT、RECOMMENDED、NOT RECOMMENDED の条項を **推奨の規範** と呼びます。
強い規範の条項は、いずれかの規則の Satisfies の行に挙げるか、条項が扱う対象に応じて OIDC JWT Claims か OIDC JWT Signature の Standard Clauses Not Applied の表に、適用しない理由とともに挙げます。
推奨の規範の条項も同じく扱い、GATES に適用されるが従わないときは、Standard Clauses Not Followed の表に、従わない理由とともに挙げます。
推奨の規範には理由があれば従わなくてよいため、従わないという判断を、適用しないことと区別して記録します。
MAY と OPTIONAL の条項は、GATES が自由に選べる選択を表すため、関係を書くことを妨げませんが、網羅を求めません。

### ID Token の要件との関係

GitHub の公式資料は、GATES 用 OIDC JWT のような JWT を「OIDC token」と呼んでいます（GH-OIDC-ISS の Quote など）。
GitHub の Discovery は `response_types_supported` に `id_token` を、`id_token_signing_alg_values_supported` に `RS256` を挙げており（GH-OIDC-DISCOVERY-MEMBERS）、GitHub が ID Token を念頭に置いてこの JWT を設計したようにも見えます。
ただし、参照した公式資料は、この JWT が ID Token であるとは書いていません。

OpenID Connect Core の ID Token は、Client が送った認証要求に応えて、OpenID Provider が End-User の認証の結果を Client に伝えるトークンです（[OIDC Core §1.3](https://openid.net/specs/openid-connect-core-1_0.html#Overview)、[§2](https://openid.net/specs/openid-connect-core-1_0.html#IDToken)）。
GATES 用 OIDC JWT は、厳密にはこの要件を満たしません。
GitHub Actions のジョブが実行環境から要求して受け取る JWT で（[GitHub Actions Integration Constraints](../external/github/actions.md) の GH-ACTIONS-OIDC-REQUEST-VARIABLES）、GATES は認証要求を送らず、GitHub に登録した Client でもありません。
Audience も `client_id` ではなく、ジョブが指定する値です（GH-OIDC-AUD-CUSTOM）。
GitHub の Discovery は、認証要求を受ける `authorization_endpoint` と `token_endpoint` を持ちません（GH-OIDC-DISCOVERY-MEMBERS）。

満たせないのは、認証要求と `client_id` を前提とする要件です。
それ以外の ID Token の要件は、GATES 用 OIDC JWT に当てはめられる限り、GATES の規則として採ります（`iat` の存在、`sub` の長さの上限など）。
OpenID Connect の設計判断に従うことで、GATES が独自に決める事柄を減らすためです。
Condition が ID Token や認証のフローに限る OpenID Connect の条項は、Condition が成り立たないため、Standard Clauses Not Applied の表に挙げます。
Condition が ID Token に限る条項の内容を GATES が採るとき（`sub` の長さの上限）は、その条項を Satisfies に挙げず、RFC 7519 の条項を狭める Narrows の行の Note に書きます。
Condition を持たない OpenID Connect の条項（文字列の比較など）は、ほかの標準仕様の条項と同じく関係の表に挙げます。

## References

- [OIDC JWT Claims](oidc-jwt-claims.md) — Claims Set の受理条件
- [OIDC JWT Signature](oidc-jwt-signature.md) — 直列化、JOSE Header、Discovery、JWK の受理条件
- [Domain Model](domain.md) — Caller とその不変条件
- [GitHub Actions OIDC Constraints](../external/github/oidc.md) — `GH-OIDC-` の条項
- [GitHub Actions Integration Constraints](../external/github/actions.md) — OIDC JWT の要求
- [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
