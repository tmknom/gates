# Traceability Policy

要求や受理条件のように、ほかのドキュメント、コード、`formal/` から個別に参照される種類の定義には ID を付けます。
参照元は ID で定義を指すため、ID と意味の対応が崩れると、参照元の記述は変わらないまま、別の意味を指すようになります。
本ドキュメントは、ID を付ける定義の種類、ID の振り方と変え方、定義と参照の書き方、外部仕様の条項の書式とレビュー、GOJ と条項の関係の書き方、テストと `formal/` から定義を参照する注釈、それらを確かめる追跡の検査と sdlc の検査を定めます。

## 1. ID Kinds

ID を付ける種類は次のとおりです。

| 接頭辞 | 対象 | 定めるドキュメント | ID の形 |
|---|---|---|---|
| `FR-` | 機能要求 | `requirements.md` | カテゴリのスラッグと、カテゴリごとの 3 桁の連番（`FR-AUTHN-001`）。スラッグは `AUTHN`（Authentication）、`AUTHZ`（Authorization）、`ISSUANCE`（Token Issuance）、`OPS`（Usability and Operations） |
| `QR-` | 品質とセキュリティの要求 | `requirements.md` | 3 桁の連番（`QR-003`） |
| `AC-` | 受け入れ条件 | `acceptance-criteria.md` | カテゴリのスラッグと、カテゴリごとの 3 桁の連番（`AC-AUTHZ-001`）。スラッグは `FR-` の 4 つに `QUALITY`（Quality and Security）を加えた 5 つ。`FR-` を判定する AC は、期待する結果が判定する `FR-` のカテゴリに置き、`QR-` だけを判定する AC は `QUALITY` に置く |
| `GOJ-` | GATES 用 OIDC JWT の受理条件 | `oidc-jwt-claims.md`、`oidc-jwt-signature.md` | Claim 名か、規則の内容を表す名前。作り方は `oidc-jwt-profile.md` に定める |
| `RULE-` | ドメインの規則 | `domain.md` | 3 桁の連番（`RULE-001`） |
| `INV-` | ドメインの不変条件 | `domain.md` | 3 桁の連番（`INV-001`） |
| `RFC7159-` | JSON の条項 | `docs/external/standards/rfc7159.md` | 条項の内容を表す名前 |
| `RFC7515-` | JWS の条項 | `docs/external/standards/rfc7515.md` | 条項の内容を表す名前 |
| `RFC7517-` | JWK の条項 | `docs/external/standards/rfc7517.md` | 条項の内容を表す名前 |
| `RFC7518-` | JWA の条項 | `docs/external/standards/rfc7518.md` | 条項の内容を表す名前 |
| `RFC7519-` | JWT の条項 | `docs/external/standards/rfc7519.md` | 条項の内容を表す名前（`RFC7519-AUD-REJECT`） |
| `RFC7797-` | JWS Unencoded Payload Option の条項 | `docs/external/standards/rfc7797.md` | 条項の内容を表す名前 |
| `RFC8725-` | JWT Best Current Practices の条項 | `docs/external/standards/rfc8725.md` | 条項の内容を表す名前 |
| `RFC9964-` | ML-DSA for JOSE and COSE の条項 | `docs/external/standards/rfc9964.md` | 条項の内容を表す名前 |
| `OIDCC-` | OpenID Connect Core の条項 | `docs/external/standards/oidc-core.md` | 条項の内容を表す名前 |
| `OIDCD-` | OpenID Connect Discovery の条項 | `docs/external/standards/oidc-discovery.md` | 条項の内容を表す名前 |
| `GH-OIDC-` | GitHub Actions OIDC の条項 | `docs/external/github/oidc.md` | 条項の内容を表す名前（`GH-OIDC-AUD-DEFAULT`） |
| `GH-ACCOUNT-` | GitHub のオーナーとリポジトリの条項 | `docs/external/github/account.md` | 条項の内容を表す名前 |
| `GH-APP-` | GitHub App の条項 | `docs/external/github/app.md` | 条項の内容を表す名前 |
| `GH-ACTIONS-` | GitHub Actions の連携の条項 | `docs/external/github/actions.md` | 条項の内容を表す名前 |

定めるドキュメントをファイル名だけで書いたものは、`docs/spec/` か `docs/design/` の直下にある、その名前のファイルを指します。
それ以外の場所のドキュメントは、リポジトリのルートからのパスで書きます。
追跡の検査は、ID の定義がこの表の定めるドキュメントにあることを確かめるためです。

これらの種類の定義には、重要度にかかわらず、すべて ID を付けます。
一部の定義だけに ID がないと、その定義を参照元から指せず、付与漏れも機械的に確かめられないためです。

外部仕様の条項の ID は、出典の資料を表す接頭辞と、条項の内容を表す名前でできています。

- 接頭辞は出典の資料を表す。ID を見ただけで、条項を確かめるときに開く資料が決まるようにするためである
- 名前は英大文字、数字、`-` で書き、規範が扱う要素（Claim 名、Header Parameter 名など）を先に、規範の内容を後に置く（`RFC7519-AUD-REJECT`）。同じ要素の条項が ID の順に並び、grep で集められるようにするためである
- 名前に節番号を使わない。一つの節が複数の規範を定めることがあり（RFC 7519 §4.1.3 は `aud` の形式と拒否を定める）、GitHub の資料には節番号がないためである
- GitHub の条項の ID に Evidence を含めない。Unconfirmed だった事柄が公式資料で確かめられて Documented になっても、条項が指す事柄は変わらないためである

## 2. Assigning and Changing IDs

ID は定義の意味を指し、定義の書き方や置き場所を指しません。

- 見出しのタイトルの変更、ファイルの移動、ファイルの中での並び替えでは ID を変えない
- `FR-` と `AC-` の ID はカテゴリを含むため、定義を別のカテゴリへ移すときは ID を変える。この変更は、後に定める振り直しの規則に従って行う
- 連番の ID では、新しい定義に、種類ごと（`FR-` と `AC-` はカテゴリごと）にこれまでに振った最大の番号の次を振る。削除した定義の番号を新しい定義に振らない。古い意味のまま残った参照が、知らないうちに新しい意味を指すためである
- 定義を分割または統合したときは、できた定義のすべてに新しい ID を振り、旧 ID は使わない。旧 ID の参照元は一括で置換せず、参照元ごとに、どの定義が旧 ID の意味を引き継ぐかを判断して付け替える
- ID を変えずに意味を変えたときは、その ID を参照する設計、`formal/`、コード、テストが新しい意味に合うかを確かめる
- 一つの ID は一つの判定を表す。受理条件（`GOJ-`）の定義に、関係する外部仕様の条項の組、`formal/` の述語、検査のいずれかが異なる複数の判定を含めない（`sub` の形式の判定と、`sub` の長さの上限の判定は別の ID にする）。一つの判定が複数の条項に関係することはあってよい。一つの ID に複数の判定を含めると、関係や注釈が ID 全体を指すことになり、どの判定を確かめたのかが ID から決まらないためである

これらの規則では、新しい定義の番号はファイルの中の位置にかかわらず末尾に続き、削除した番号は欠けたまま残るため、運用を続けると、番号の欠けや、番号の順とファイルの中の並び順が一致しない定義が増えます。
コードのリファクタリングと同じく、これらは番号を振り直して時々整理します。
振り直しは、リポジトリ内の参照の一貫性を保てる場合に限り、次の規則で行います。

- 振り直しは、定義の意味を変える変更と分けた単独の変更にする。意味の変更が番号の置き換えの差分に紛れると、レビューで見落とすためである
- 旧 ID から新 ID への対応表を作り、ドキュメント、`formal/`、コード、テストの参照を、同じ変更で対応表から一度にすべて付け替える。一件ずつ順に置換すると、付け替えた ID がさらに別の ID に置き換わることがあるためである
- 差分が対応表どおりの ID の置き換えだけであることを確かめる
- 振り直しでは、削除した番号を詰めてよい。振り直した後の新しい定義には、振り直した後の最大の番号の次を振る
- 対応表をコミットメッセージに残す。過去のコミット、Issue、Pull Request の記述は旧 ID のまま残るためである

## 3. Writing Definitions

- 定義ごとに見出しを置き、見出しは ID、半角スペース、タイトルの順に書く（例：`#### FR-AUTHZ-001 許可オーナーの Owner ID による認可`）
- 定義を並べる節の直下の見出しは、定義の見出しだけにする。文書の題名の直下に定義を並べず、定義だけを並べる節を設ける（例：`oidc-jwt-claims.md` の `## Claims` の直下に `### GOJ-ISS …`）
- 定義を並べる節は、リポジトリのルートの `sdlc.yaml` の `definitions` に、見出しのテキストで登録する。節を加える、見出しを変えるときは、`sdlc.yaml` を同じ変更で直す。直さないと、`sdlc validate` が定義を見つけられず違反を報告し、`sdlc trace` が止まるためである
- 定義を分類するときは、分類ごとに節を設け、その節の直下に定義の見出しを並べる（例：`requirements.md` の `### Authorization` の直下に `#### FR-AUTHZ-001 …`）
- 定義を並べる節を持つファイルでは、見出しに節番号を付けない。節番号を付けると、節を加えるか並べ替えるだけで、番号の変わった見出しを `sdlc.yaml` で直すことになるためである
- 定義を並べる節の説明は、最初の定義の見出しより前に書く。最後の定義の後に書くと、その定義の本文として読まれるためである
- 定義を一覧する表を索引として置いてもよい。その場合も、定義の見出しとその下の本文を正とする

## 4. Referring to Definitions

- ほかのファイルの定義を参照するときは、本文に ID を書き、リンクはファイル単位にする（例：`[Requirements](../spec/requirements.md) の FR-AUTHZ-001`）。見出しのアンカーは見出しの文字列から作られ、タイトルを変えると切れるためである
- 同じファイルの中では、見出しのアンカーでリンクしてよい。タイトルを変えた差分の中で、切れたリンクを確かめられるためである
- 地の文、表、インラインコードに書く ID は、定義された ID に限る。まだ定義されていない ID を書式の例に使うときは、フェンスで囲んだコードブロックの中に書く。追跡の検査は、コードブロックの外に現れる ID がすべて定義されていることを確かめ、コードブロックの中は例として扱うためである
- コード、テスト、`formal/` からは、文書名を添えず ID だけで定義を参照する。ID の接頭辞から定めるドキュメントが決まり、grep で定義を探せるためである
- 定義の一部を、番号付きの条件（「ある GOJ の条件 6」）のように定義の中の位置で参照しない。条件を足したり並べ替えたりすると、同じ番号が別の条件を指すようになるためである。一部だけを参照する必要があるなら、その部分を別の ID の定義に分ける（[§2](#2-assigning-and-changing-ids)）

## 5. External Specification Clauses

`docs/external/` は、外部仕様の規定を、ID を付けた **条項** に分けて書きます。
GOJ と `formal/` のモデルが、外部仕様の規定を一つずつ ID で指せるようにするためです。
一つの条項は、一つの規範だけを持ち、標準仕様の条項では一つの Level と一つの Actor、GitHub の条項では一つの Evidence だけを持ちます。

- 「A は MUST、B は SHOULD」という一文は、2 つの条項に分ける
- 複数の主体を並べて義務を課す文（RFC 8725 §3.7 の「Implementations and applications MUST」）は、主体ごとの条項に分ける。一つの主体を複数の呼び方で示す文（RFC 8725 §3.9 の「the relying party or application」）は分けず、一つの呼び方を Actor に書き、根拠を本文に書く
- 一つの文の中でも、主体の異なる義務（RFC 8725 §3.1 の、鍵を一つのアルゴリズムだけで使う義務と、それを暗号操作の時点で確かめる義務）は、条項を分ける
- 同じ規範を言い換えた複数の文（RFC 7519 §4.1.4 の、`exp` の時刻以後の受理を MUST NOT とする文と、現在時刻が `exp` より前であることを MUST とする文）は、一つの条項にまとめる。言い換えた文の RFC 2119 の語が異なるときは、最初の文の語を Level に書く。言い換えた文が離れていて（間に別の規範の文がある、別の節にあるなど）一続きに引用できないときは、最初の文を Quote に書き、後の文を言い換えとして本文に引用する
- 同じ主体に、値の検証と、検証に失敗したときの拒否を求める文（RFC 8725 §3.8 の、鍵が Issuer に属することを検証する MUST と、属さなければ拒否する MUST）は、一つの受理の判定を表すため、一つの条項にまとめる。検証の義務は、拒否と切り離して確かめられる効果を持たないためである
- 列挙した手順や項目に、列挙の外の文が規範をかける（RFC 7519 §7.2 の、どれかの手順に失敗した JWT の拒否を MUST とする冒頭の文）ときは、項目ごとに条項に分ける。Quote には項目の文を引用し、Level には規範をかける文の語を書き、規範をかける文を本文に引用する。項目ごとに確かめる事柄が異なり、一つの条項にまとめると、項目の一部だけに従う規則がその条項を Satisfies に挙げることになるためである
- RFC 2119 の語を含まず、Definition（後述）にも当たらない説明の文は、条項にしない。関係する条項の本文か、ファイルの冒頭の対象の説明に書く

条項の項目名、Level と Evidence の値、関係の表の列名と Relation の値は英語で書きます。
これらの語は、本ドキュメントが定める意味だけを持ちます。
英語で書くのは、日本語の文書の中で、同じ意味の普通の語（「定義」「推論」「満たす」など）と見分けられるようにするためです。
地の文でこれらの意味を指すときも、訳さず、バッククォートで囲まずに英語のまま書きます。

条項の見出しは [§3](#3-writing-definitions) のとおり ID とタイトルで書き、見出しの直下に、次に定める項目の箇条書きを置きます。
箇条書きの後の本文には、原文で読み取りにくい点の説明だけを書きます。
条項の本文の文は、その内容がどこから来たかによって、次のように書き分けます。
条項を出典と照合するレビューで、原文と照らす文と、根拠を確かめる文を見分けられるようにするためです。

- **原文が書くこと**：Quote の外の原文を言い換えた文には「（原文）」を添えるか、「§7.3 は〜としています」のように出典の節を主語にする。RFC 2119 の語に見える小文字の語を含む原文は、その語を「（原文は小文字の「should」）」のように添える
- **ほかの条項から導くこと**：適用範囲や関係をほかの条項から導いた文には、導いた条項の ID を書く（`exp` の使用は OPTIONAL なので、`exp` を含まない JWT には適用されない、など）
- **抽出した人が判断したこと**：原文が書かない主体や、言い回しの読み方を決めた文には、そう決めた根拠を書く
- **原文が定めていないこと**：原文が規定しない事柄は「原文は定めていません」と書く（Issuer に値の形式を求める条項で、形式に反する値を受け取った Recipient の扱い、など）。抽出の対象外にした規定と区別するためで、対象外にした規定は文書の冒頭の対象外に挙げる

ほかの条項を緩めたり限定したりする条項（`exp` の判定に猶予を認める MAY など）と、緩められたり限定されたりする条項は、互いの ID を本文に書きます。
条項は一つずつ独立に読まれるためです。緩められる側に書かないと、その条項だけを読んだ読者やモデルが、標準仕様より厳しい規範として扱います。限定される側に書かないと、標準仕様より緩い規範として扱います。
Condition で適用範囲を分けた条項（ID Token に限って `iss` を必須とする OpenID Connect Core の条項と、`iss` の使用を OPTIONAL とする RFC 7519 の条項など）は、互いの適用範囲を変えないため、この規則の対象ではありません。
実装が備える能力を求める条項（RFC7519-IMPL-ALG-REQUIRED など）は、その能力を使う義務や、その能力で扱える入力を受理する義務を表しません。能力を使うことや、入力を受理することを定める条項があれば、その ID を本文に書きます。
GATES がその規定をどう扱うかは、条項には書かず、GOJ の側に書きます。

標準仕様の文書の冒頭には、条項の前に次の事柄を書きます。
条項を読む前提と、抽出した範囲を、条項ごとに繰り返さずに示すためです。

- **対象と対象外**：条項にした節と、条項にしなかった節を、節番号を添えて挙げる。対象外の節の中でも条項にした規範（RFC 8725 §2 の脅威の説明の中の §2.8 の MUST など）は、そのことを添える。対象外にする節は、対象の機能を扱う入力（対象外の機能を使った入力など）に適用される規範を含まないかを確かめてから挙げる
- **RFC 2119 の語の読み方**：RFC 2119 の語を大文字に限って使うと出典が書いているか（RFC 8174 の規約）と、条項にしなかった小文字の語の扱い
- **Actor の呼び方**：出典が主体を呼び分けるときに Actor に統一した名前と、その根拠
- **出典の版**：RFC の更新・廃止の関係と、HTML 版だけの資料が取り込んだ訂正の版（OpenID Connect の「incorporating errata set 2」など）。同じ URL の内容が訂正で変わる資料では、Quote を写した版を References に書く

GOJ や `docs/design/` の判断の根拠が、条項にしていない標準仕様の規定に及ぶとき（条項の本文が参照する別の RFC の規範を、関係の表の Note で使うなど）は、その規定を条項に加えるか、文書の冒頭の対象を見直します。
条項にしていない規定は、出典との照合のレビューも、網羅の検査も受けないためです。
従わない標準の条項の表の理由で、条項にしていない規定を、従わない事情として挙げるだけのときは、この限りではありません。GATES が従うと示す範囲を広げないためです。

出典の RFC を更新・廃止する RFC と、RFC の訂正（errata）は、条項の読み方に関わるものを、文書の冒頭か関係する条項の本文に書きます。
Verified の訂正は、Quote を出版された原文のまま残し、本文に Errata ID と訂正後の読み方を書きます。Quote を原文と照合できるようにするためです。
Reported の訂正は確定していないため、GOJ の判断の理由に関わるときだけ、確定していないことを添えて本文に書きます。
条項を加えるか、抽出の対象外の宣言を変えるときは、その RFC の更新と訂正も確かめます。

### Standard Clauses

標準仕様の条項は、次の形で書きます。

```markdown
#### RFC7519-AUD-REJECT 受信者を含まない aud の拒否

- **Source**：[RFC 7519 §4.1.3](https://www.rfc-editor.org/rfc/rfc7519.html#section-4.1.3)
- **Quote**：`If the principal processing the claim does not identify itself with a value in the "aud" claim when this claim is present, then the JWT MUST be rejected.`
- **Level**：MUST
- **Actor**：Recipient
- **Condition**：`aud` が存在する
```

- **Source**：資料、節、節へのリンク
- **Quote**：条項の根拠となる一文から数文の逐語の引用。文の単位で、一続きの範囲を引用し、途中を省略しない。一つの文が複数の条項に分かれるときは、それぞれの条項に同じ文を引用する。RFC のテキスト版の改行、ページの区切り、行頭の字下げは除いて一行につなぎ、それ以外の文字は変えない。HTML 版だけの資料（OpenID Connect の仕様など）では、タグと、参考文献と節へのリンクに付くポップアップの注記を除き、改行と字下げを半角スペース一つにつなぎ、改行しない空白（`&nbsp;`）を半角スペースにする。要約や訳を原文の代わりにしない。条項を出典と照合するレビューで、写した Level、Actor、Condition を原文と突き合わせられるようにするためである
- **Level**：[RFC 2119](https://www.rfc-editor.org/rfc/rfc2119.html) の語（MUST、MUST NOT、REQUIRED、SHALL、SHALL NOT、SHOULD、SHOULD NOT、RECOMMENDED、NOT RECOMMENDED、MAY、OPTIONAL）のうち原文が使う語か、Definition。Definition は、NumericDate の形式や `aud` の値の形のように、RFC 2119 の語を使わず義務も課さないが、`formal/` のモデルが前提とする規定に使う
- **Actor**：規範に従う主体。出典の資料が主体に使う英語の名前を、訳さずに、単数形で先頭を大文字にして書く（Issuer、Recipient、Implementer、Library、Application、OpenID Provider、Relying Party など）。OP や RP のような略語は使わず、資料が定める正式な名前で書く。訳語や略語は、読み手によって指す主体の解釈が揺れるためである。原文が主体を書かない規範（受動態の文など）では、その規範に従って処理する主体を、同じ資料が使う名前で書き、主体を決めた根拠を本文に書く。Level が Definition の条項では省く
- **Condition**：原文が書く、規範が適用される条件（ID Token に限る、Authorization Code Flow に限る、`aud` が存在する場合に限る、など）。原文に条件がなければ省く。原文が書かず、ほかの条項から導かれる適用範囲（Claim の使用が OPTIONAL なので、Claim がない JWT には適用されない、など）は、Condition に書かず本文に書く。Condition を原文と突き合わせられるようにするためである

### GitHub Clauses

GitHub の仕様の条項は、次の形で書きます。

```markdown
#### GH-OIDC-AUD-DEFAULT Audience の既定値

- **Evidence**：Documented
- **Source**：[OIDC reference](https://docs.github.com/en/actions/reference/security/oidc)
- **Quote**：`By default, this is the URL of the repository owner, such as the organization that owns the repository.`
- **Statement**：`aud` はリポジトリのオーナーの URL である
- **Condition**：Audience を指定しない
```

- **Evidence**：次の表のいずれか
- **Source**：GitHub の公式資料へのリンク、または `docs/research/github/` の調査記録へのリンク。複数の資料を挙げるときは、Quote を写した資料を最初に挙げる
- **Quote**：Documented の条項だけに書く。Statement の根拠となる公式資料の文の逐語の引用。書き方は後に定める
- **Statement**：GitHub の振る舞いか、GitHub が API や GitHub Actions の利用者に求めること。利用者に求めることは、原文の強さ（`must`、`should`、`recommend` など）と条件を落とさず、「必要がある」「推奨する」のように書き分ける。強さや条件を落とすと、GATES の設計が従うべき求めを、条項だけを読んで見落とすためである。Inferred の条項では、根拠にした条項の ID を含める
- **Condition**：Statement が成り立つ条件。Documented の条項では資料が書く条件（Dependabot の更新ジョブ、リポジトリの作成時期など）、Observed の条項では記録した条件（リポジトリのオーナーの種別と可視性、Audience の指定の有無、記録した件数など）を書く。条件がなければ省く
- **Confirmation**：Unconfirmed の条項だけに書く。何を確かめれば確定するか（公式資料の記述、実測する条件など）

Condition を Statement と分けるのは、Observed の条項が、記録した条件の外でも成り立つ GitHub の保証として読まれないようにし、GOJ が依存する条件を条項どうしで比べられるようにするためです。

Quote を書くのは、GitHub の公式資料にはバージョンがなく、同じ URL の内容が予告なく変わるためです。
Statement は訳と要約のため、資料が変わったかを Statement から確かめることはできません。
Quote が資料に残っているかを確かめれば、条項の根拠が変わっていないかを確かめられ、出典との照合のレビューでも Statement と Condition を原文と突き合わせられます。
Quote は次のように書きます。

- 文の単位で、一続きの範囲を引用し、途中を省略しない。一つの文が複数の条項の根拠になるときは、それぞれの条項に同じ文を引用する
- 資料が表示する文字を写す。インラインコードはバッククォートで囲んだまま残し、リンクと強調の記号は除いて表示されるテキストを残し、改行は半角スペース一つにつなぐ。インラインコードを含む Quote は、全体を二つのバッククォート（` `` `）で囲む
- 根拠の文が離れているとき（表の複数の行、複数の節など）は、Quote の値を空にし、その下に一続きの範囲ごとの入れ子の箇条書きで写す。表のセルは、行の見出しのセル（Claim 名、パラメーター名など）を「`aud`：」のように前に置いて、説明のセルの文を写す
- 資料が挙げる名前や値の列挙だけを根拠にする条項（表が説明する Claim 名の一覧、OpenAPI 定義のスキーマのフィールド、応答コードの一覧など）と、公式資料の例の値を根拠にする条項には、Quote を書かない。Statement に、どの表か例を読んだかを書く。例を根拠にする条項の Statement は、「公式の JWT の例では」のように例であることから書き始める。例の値は書き方を示すもので、GitHub が発行する値を定めたものではないためである

Statement は原文の訳と要約ですが、要約で原文が述べる範囲を変えません。
範囲を変えると、条項だけを読んだ読者やモデルが、GitHub が定めていない振る舞いを保証として扱うか、GitHub が許す振る舞いを見落とすためです。

- 原文が挙げた場合を、それだけに限る列挙として書かない（「個人アカウントか Organization にインストールする必要がある」を「インストール先は個人アカウントか Organization である」としない）
- 原文が場合ごとに書いた規定を、「どれでもなければ」の形で最後の場合にまとめない。原文が挙げない場合は、Statement に含めず、本文に「原文は定めていません」と書く
- 原文の境界（「after」と「before」の間の日、範囲の端の値）を、原文が決めていない側に寄せない。重なりや隙間の扱いを読み方で決めたときは、本文にその根拠を書く
- 原文の一般的な語（「a pull request event」）を、似た名前の特定の値（`pull_request` のイベント）に置き換えない

条項を `formal/` で形式化するときも、原文が定めていない場合を、ほかの場合の否定（「after でない」を「before」とする、など）で表しません。
そう表すと、GOJ との関係の検査が、原文にない読み方の上で成り立つためです。

資料が日付を示して予告した変更（ヘッダーの廃止、API のバージョンのサポートの終了など）は、Statement に「資料が示す日に廃止すると告知している」のように予告として書きます。
条項は資料が変わったときにしか見直さないため、確定した事実として書くと、日付が過ぎた後に、変更が実際に起きたかを確かめないまま読まれるためです。

GitHub の文書の冒頭には、条項の前に次の事柄を書きます。

- **対象と対象外**：条項にした GitHub の機能と、条項にしなかった機能（GitHub Enterprise Server など）。ほかの GitHub の文書が扱う機能は、その文書を挙げる
- **取得した値の調査記録**：Published と Observed の条項が根拠にする `docs/research/github/` の調査記録
- **REST API のバージョン**：REST API の資料か OpenAPI 定義を Source に挙げるときに、参照したバージョン。資料の記述がバージョンによって変わるためである
- **Evidence と各項目の読み方**：Evidence の値の意味と、Quote、Condition、Confirmation を書く条項。条項は一つずつ読まれ、`docs/external/` は本ドキュメントに依存しないためである

Evidence の値は、Statement がどのように知られたかを表すため、すべて過去分詞にそろえます。

| Evidence | 意味 |
|---|---|
| Documented | リンクした GitHub の公式資料に記述された内容。資料の条件・適用範囲を含めて読む |
| Published | GitHub が公開するエンドポイントから取得し、調査記録に残した値。取得時点の値であり、将来も同じ値であることの保証ではない |
| Observed | GitHub Actions の実環境で発行された JWT、GitHub API の実際の応答、GitHub Actions の実行ログから取得し、調査記録に残した値。記録した条件での観測であり、ほかの条件や将来も同じ値であることの保証ではない |
| Inferred | Documented、Published、Observed の条項から導いた解釈。GitHub が明示的に保証した事実とは区別する |
| Unconfirmed | 公式資料で確定できない動作。Published や Observed の値があっても、それだけでは保証とみなさない |

Unconfirmed の条項は、「参照した公式資料は X を定めていない」「X は参照した資料から確定できない」の形で、確定していない事柄を書きます。
確定していない振る舞いを断定の形で書くと、GOJ や `formal/` のモデルが、それを GitHub の保証として扱うおそれがあるためです。
「GitHub は X を定めていない」とも書きません。
参照した資料に記述がないことは、GitHub が X を定めていないことを示さないためです（ほかのページや、公開されていない仕様が定めていることがあります）。

同じ理由で、資料に記述がないことを根拠にした解釈（資料が制限の対象に挙げていないので、制限されないと読む、など）は、Inferred にせず Unconfirmed にします。
Inferred は、根拠の条項が書くことから導いた解釈に限ります。

Unconfirmed の条項と、同じ事柄の値を示す Published か Observed の条項、公式資料の例を根拠にする Documented の条項は、互いの ID を本文に書きます。
条項は一つずつ独立に読まれるためです。
値を示す側に書かないと、その条項だけを読んだ読者やモデルが、記録した値や例の値を GitHub の保証として扱います。
Unconfirmed の側に書かないと、確かめた範囲の値を見落とします。

### Reviewing Clauses

標準仕様の条項を加えるか変えたときは、正確性と十分性を別々にレビューします。
レビューで見つける誤りの種類が異なるためです。

- **正確性**：条項ごとに出典を開き、Quote が原文と一致すること、Level、Actor、Condition が Quote と本文の根拠から導けること、本文の書き分けが原文と合うことを確かめる。条項を誤って写したことを見つけられる
- **十分性**：既存の条項を見せずに、出典と、GATES の役割（[OIDC JWT Profile](../design/oidc-jwt-profile.md) の GATES の役割に当たる Actor）と GATES が扱う JWT と鍵の形を渡した別のコンテキストのモデルか人に、対象外の節を含めて条項を抽出させ、既存の条項と文書の冒頭の対象外と比べる。既存の条項を見たレビューは、その分け方を前提に読むため、条項にしなかった規定を見落としやすい。あわせて、アルゴリズムの取り違えや別の用途の JWT の流用のような攻撃の場面から、それを防ぐ規範が条項にあるかを探す。機能の名前から探すと、攻撃を防ぐ横断的な規範を見落としやすいためである

どちらのレビューも、漏れや誤りがないことを示すものではありません。
同じ出典を読む別のモデルのレビューは、抽出の誤りを見つける助けにはなりますが、出典の誤りを見つける根拠にはなりません。出典の誤りは、出典の訂正（errata）で確かめます。
十分性のレビューで見つけた規定は、条項に加えるか、文書の冒頭の対象外に挙げます。
GATES が標準仕様に従うと示す範囲は条項にした規定に限られ（[OIDC JWT Profile](../design/oidc-jwt-profile.md) の標準仕様に従う範囲）、漏れた規定は網羅の検査（[§8](#8-trace-check)）の対象にもならないためです。

GitHub の条項を加えるか変えたときも、正確性と十分性を別々にレビューします。

- **正確性**：Documented の条項は、Source を開き、Quote が資料にあることと、Statement と Condition が Quote から導けることを確かめる。Published と Observed の条項は、調査記録を開き、Statement と Condition が記録と合うことを確かめる。Inferred の条項は、Statement が根拠の条項から導けることを、Unconfirmed の条項は、Source の資料が Statement の事柄を本当に定めていないことを確かめる
- **十分性**：既存の条項を見せずに、Source に挙げた公式資料と調査記録と、GATES が GitHub から受け取るものと呼び出すもの（OIDC JWT、REST API など）を渡した別のコンテキストのモデルか人に条項を抽出させ、既存の条項と比べる。資料の表の一つのセルや一つの段落に、条項にした文と条項にしなかった文が並ぶことがあり、既存の条項を見たレビューは条項にしなかった文を見落としやすいためである。あわせて、GATES が呼ぶ API の応答を受け取れない、同じ要求を送り直す、名前や ID が別のリポジトリに再び使われる、のような失敗と悪用の場面から、その場面での GitHub の振る舞いが条項にあるか、Unconfirmed の条項として挙げてあるかを探す。資料が説明する機能から探すと、資料が説明しない振る舞いに GATES が依存していることを見落としやすいためである

GitHub の公式資料が変わったかを確かめるときは、Documented の条項の Quote が Source の資料に残っているかを確かめます。
残っていない条項は、資料の新しい記述に照らして Statement と Condition を直すか、根拠がなくなったなら Evidence を見直します。

形式化した条項の Quote、Level、Condition、本文の書き分けを変えたときは、その条項を `trace:examples` に挙げた検査の例と期待する判定を、変えた後の条項から導き直します（[§7](#7-trace-annotations)）。

## 6. Relations between GOJ and Clauses

GOJ の定義には、外部仕様の条項との **関係** を表で書きます。
GOJ の定義の中での表の位置と、上位の仕様との関係の表は、[OIDC JWT Profile](../design/oidc-jwt-profile.md) の Rule Layout に従います。
関係は GOJ の側にだけ書き、条項の側にはどの GOJ と関係するかを書きません。
`docs/external/` は `docs/design/` に依存しないためです。

```markdown
### GOJ-AUD `aud`

必須。GATES 用 Audience の文字列 1 個か、それだけを含む要素数 1 の配列を受理します。

| Relation | Clause | Note |
|---|---|---|
| Satisfies | RFC7519-AUD-REJECT | なし |
| Narrows | RFC7519-AUD-FORMAT | 要素が複数の配列を拒否する。受信者を増やした JWT を資格情報として再利用させないため |
| Accepts | GH-OIDC-AUD-CUSTOM | なし |
```

- **Relation**：関係の種類。後に挙げる 5 つのいずれか
- **Clause**：条項の ID。1 行に一つだけ書く
- **Note**：関係の補足。補足がなければ「なし」と書く。空欄にしないのは、書き忘れと、補足がないことを区別するためである

1 行には、一つの関係の種類と一つの条項の組だけを書きます。
一つの条項を複数の種類に挙げるときも、行を分けます（`exp` を JSON の整数に限る GOJ は、NumericDate の形式の条項を、受理した値が満たす点で Satisfies の行に、整数でない値を拒否する点で Narrows の行に挙げる）。
行は、Relation を Satisfies、Narrows、Accepts、Possibly Rejects の順に並べ、同じ Relation の中では Clause の ID の順に並べます。
関係する条項がない GOJ には、Relation が None、Clause が「なし」の 1 行だけを書きます。
表を省かないのは、関係を書き忘れた GOJ を機械的に見つけられるようにするためです。

Relation の値は Satisfies、Narrows、Accepts、Possibly Rejects、None の 5 つに限り、それぞれの意味は OIDC JWT Profile の Relations to External Clauses に定めます。
Satisfies と Narrows は標準仕様の条項に、Accepts と Possibly Rejects は GitHub の条項に使います。
`formal/` では、Satisfies の行は安全性の検査の、Accepts の行は互換性の検査の対象になり、Possibly Rejects の行は互換性の検査の反例に対応します（[§7](#7-trace-annotations)）。

GATES の役割に当たる強い規範と推奨の規範の条項は、いずれかの GOJ の Satisfies の行で参照するか、「適用しない標準の条項」の表に挙げます。
推奨の規範の条項は、GATES に適用されるが従わないときは、「従わない標準の条項」の表に挙げてもよいものとします。
強い規範と推奨の規範の範囲は、OIDC JWT Profile の「GATES の役割に当たる Actor」に定めます。
強い規範と推奨の規範を Narrows の行だけで参照しても、網羅したことにはなりません。条項に従うことを検査で確かめるのは Satisfies の行だけで、Narrows の行だけでは、確かめないまま網羅したことになるためです。条項の許す範囲を狭める GOJ は、Satisfies と Narrows の両方の行に挙げます。
MAY と OPTIONAL の条項と、Level が Definition の条項は、GATES の自由な選択を許すか、義務を課さないため、網羅を求めません（関係を書くことは妨げません）。

- **GATES の役割に当たる Actor の一覧**：Recipient、Relying Party のように、GATES が当たる条項の Actor を、「**Actor**：説明」の箇条書きで挙げる。`oidc-jwt-profile.md` に置き、`oidc-jwt-claims.md` と `oidc-jwt-signature.md` の両方がこの一覧に従う
- **適用しない標準の条項**：GATES の役割に当たる強い規範と推奨の規範のうち、GATES に適用しない条項の ID と、適用しない理由（`nonce` の照合は認証要求を前提とする、など）を並べた表。列は Clause と Reason の 2 つで、1 行に一つの条項を、Clause の ID の順に書く。`oidc-jwt-claims.md` と `oidc-jwt-signature.md` のそれぞれの `## Standard Clauses Not Applied` の節に置き、条項が扱う対象が Claims Set か、直列化、JOSE Header、Discovery、JWK かによって、[Documentation Policy](docs-policy.md) の §2.3 に定める責務に合う側に挙げる
- **従わない標準の条項**：GATES の役割に当たる推奨の規範のうち、GATES に適用されるが GATES が従わない条項の ID と、従わない理由を並べた表。書式と置き場所は適用しない標準の条項と同じで、節の見出しは `## Standard Clauses Not Followed` とする。従わない条項がない文書には置かない。強い規範は、適用されれば従うため、この表に挙げない

一つの条項を、関係の表の Satisfies か Narrows の行、適用しない標準の条項の表、従わない標準の条項の表のうち、二つ以上には挙げません。

## 7. Trace Annotations

テストと `formal/` は、検査や形式化の対象とする定義を、行コメントの **注釈** で ID によって宣言します。
対応を注釈の側だけに書くのは、`docs/` のドキュメントにテストの名前、`formal/` の述語の名前、検査のファイル名を書くと、名前を変えたり分けたりしたときにドキュメントが古くなるためです。
注釈はテスト、定義、検査と同じファイルの決まった位置に置くため、名前を変えたり分けたりしても、注釈は対象とともに移ります。
定義の側から対応を探すときは、注釈を grep します。

- 注釈は、`trace:checks`、`trace:formalizes`、`trace:examples` のいずれかの後に、ID を半角スペース区切りで書く（`trace:unformalized` は後述の形で書く）
- 注釈は対応だけを表す。検査の合格や、定義の条件を網羅したことは表さない
- `docs/` のドキュメントには、テストの名前、`formal/` の述語の名前、検査のファイル名を書かない

### Tests

AC の判定の証拠にするテストには、そのテストが検査対象とする AC を `trace:checks` で宣言します。
AC の意味を変えたときに確かめ直すテストを、宣言の grep で探せるためです。

- 宣言は、テストの直前の行コメントに書く。Go のテスト関数では `//trace:checks AC-AUTHN-002 AC-AUTHZ-001`、Terraform の試験の `run` ブロックでは `# trace:checks AC-OPS-005` とする
- Go では `//` の直後に空白を置かない。Go はこの形の行をディレクティブとして扱い、doc comment の本文に含めないためである。doc comment を持つテスト関数では、本文の後に空行の `//` を挟んで最後の行に置く。gofmt が整える形である
- 宣言は、AC の判定か、後に定める関係の証拠にするテストだけに付ける。すべてのテストに付けることは求めない
- AC の判定の記録には、証拠にしたテストの名前を転記しない。テストは `grep -rnE 'trace:checks.* AC-AUTHN-002( |$)'` で探す

### Formal Models

`formal/` のモデルは、外部仕様の条項と GOJ を、`trace:formalizes`、`trace:checks`、`trace:examples`、`trace:unformalized` で参照します。
コメントの記号は、SMT-LIB では `;`、Alloy では `//` とします。

```smt2
; trace:formalizes RFC7519-AUD-REJECT
(define-fun std-aud-reject ...)
```

```smt2
; expect: unsat
; trace:checks GOJ-AUD RFC7519-AUD-REJECT
```

```smt2
; expect: sat unsat
; trace:examples RFC7519-AUD-REJECT
```

- **`trace:formalizes`**：直後の定義（SMT-LIB の `define-fun`、Alloy の `pred`、`fact`、`fun`）が、挙げた条項または GOJ の形式化であることを表す。定義の直前の行に置く
- **`trace:checks`**：その検査が、挙げた ID の定義、または ID どうしの関係を確かめることを表す。Z3 の検査は一つのファイルが一つの検査なので、1 行目の `; expect:` の次の行に置く。Alloy の検査は、`check` か `run` のコマンドの直前の行に置く。GOJ と条項の ID を挙げた検査は、挙げた GOJ と、挙げた各条項との関係を確かめるものとして読む
- **`trace:examples`**：その検査が、挙げた標準の条項の形式化（`trace:formalizes` を置いた定義）を具体的な例に当てはめ、条項から導いた判定と比べることを表す。挙げるのは標準の条項の ID だけである。位置は `trace:checks` と同じで、一つの検査には `trace:checks` と `trace:examples` のどちらか一方だけを置く。Alloy のコマンドには `expect` を書く。`expect` のないコマンドは、判定にかかわらず成功するためである
- **`trace:unformalized`**：挙げた条項または GOJ を形式化しないことと、その理由を表す。1 行に一つの ID を書き、ID の後に理由を書く（`; trace:unformalized RFC8725-UTF8-APPLICATION モデルはデコード後の値を扱い、UTF-8 のバイト列を扱わない`）。その条項や GOJ を形式化するとしたら置く層のモデルのファイルに置く

条項と GOJ は、`trace:formalizes` で形式化するか、`trace:unformalized` で形式化しない理由を書きます。
どちらもない定義を、形式化を忘れたものとして機械的に見つけられるようにするためです。
形式化しない理由を条項や GOJ の定義に書かないのは、`docs/external/` と `docs/design/` が `formal/` に依存しないようにするためです。
Evidence が Unconfirmed の条項は、モデルが制約しないことで表すため、どちらも書きません。

形式化した標準の条項は、例でも確かめます。
`trace:formalizes` を持つ標準の条項は、いずれかの `trace:examples` に挙げ、`trace:examples` には `trace:formalizes` を持つ条項だけを挙げます。
標準の条項の述語を原文と違う読み方で書くと、Satisfies の行の検査は、反例のないまま誤った読み方に対して成り立ちます。
GATES の層の変異の検査も、標準の層が正しいことを前提にしているため、この誤りを見つけません。
述語と原文の食い違いを示せるのは、原文から期待する判定を導いた例だけです。

- 期待する判定は、条項の Quote と本文から導き、モデルの判定から写さない。写した判定は、述語の誤りを正解として固定するためである。本文が「原文は定めていません」とする事柄は、判定を導けないため例にしない
- 挙げた条項ごとに、述語が成り立つ例と成り立たない例を少なくとも一つずつ置く。条項に境界の値（時刻の等号、長さの上限など）や禁じる値があれば、それも例に含める。どの値でも成り立つ述語（どの値も許す MAY の条項の述語など）には、成り立たない例を置かない
- 成り立つ例と成り立たない例がそろっていることは、追跡の検査では確かめず、レビューで確かめる

受理と拒否を決める GOJ の形式化も、OIDC JWT Claims と OIDC JWT Signature の Verification Cases の例に当てはめ、`trace:checks` に GOJ の ID を挙げた検査で確かめます。
GOJ の述語を本文と違う読み方で書いても、読み違えた述語が条項を満たせば、Satisfies と Accepts の行の検査は成り立つためです。
期待する判定は OIDC JWT Profile の Rule Layout のとおり GOJ の本文から導き、受理する例と拒否する例、境界の値を含めます。
例があることは追跡の検査では確かめず、レビューで確かめます。

関係は、次の検査で確かめます。

- Relation が Satisfies の行ごとに、GOJ と条項の両方の ID を挙げた `trace:checks` を持ち、反例のないことを期待する検査（`; expect:` がすべて `unsat` の Z3 の検査か、`expect 0` の Alloy の `check`）を置く。GOJ が受理するすべての JWT が条項に従うことは、反例のないことでしか示せないためである。Note に合わせて満たす GOJ や前提を挙げた行では、それらを含めた受理について確かめる
- Relation が Accepts の行ごとに、GOJ と条項の両方の ID を挙げた `trace:checks` を持つ `formal/` の検査を置く
- Satisfies と Accepts の行の GOJ か条項が `trace:unformalized` のときは、`formal/` の検査の代わりに、GOJ と条項の両方の ID を `trace:checks` で宣言した Go のテストを置いてもよい。JSON のバイト列や直列化のように、デコード後の値を扱うモデルが表せない規範は、Go のテストだけが確かめられるためである
- Relation が Possibly Rejects の行ごとに、互換性の反例を期待し（`; expect:` がすべて `sat` の Z3 の検査か、`expect 1` の Alloy の `run` か `check`）、GOJ と条項の両方の ID を挙げた `trace:checks` を持つ検査を置く。Alloy は `expect` のないコマンドでは反例があっても成功するため、`expect` のないコマンドはどちらの検査にも数えない
- GOJ と条項の ID を挙げた `trace:checks` では、挙げた GOJ と条項のどの組も、その GOJ の関係の行（条項の ID を Note に書いた行を含む）に当たるようにする。互換性の反例を期待する検査が挙げる GitHub の条項は、Possibly Rejects の行に当たるようにする。関係の行を削除したときに、その関係を確かめたと読める検査が残らないようにするためである
- 互換性の検査の期待する判定を変えるのは、Possibly Rejects の行を加えるか除く変更と同じ変更に限る。判定だけを変えると、反例として現れる非互換と、GOJ に記録した既知の非互換が食い違うためである

## 8. Trace Check

**追跡の検査** は、本ドキュメントの規則のうち機械的に確かめられるものを確かめます。
リポジトリのルートで `make trace` を実行すると、規則を満たさない箇所をファイルと行とともに出力し、一つでもあれば失敗します。
確かめる規則は、§1 の表の接頭辞と追跡の検査が読む接頭辞の一致、ID の定義が接頭辞の定めるドキュメントに一つだけあること、§4 の参照、§6 の関係の表の書式と強い規範と推奨の規範の網羅、§7 の注釈の書式と位置、形式化の有無、形式化した標準の条項の例の検査、関係ごとの検査です。

追跡の検査とあわせて、リポジトリのルートで `sdlc validate` も実行します。
sdlc は、`sdlc.yaml` に登録した節の定義、`trace:checks` の注釈、Relationship テーブル（`alignment`・`grounding`）を読みます。
定義が登録した節の直下にあること、ID の定義が一つだけあること、`trace:checks` と Relationship テーブルの ID が定義に解決すること、Relationship テーブルの依存が `sdlc.yaml` の `allowed_dependencies` に沿うことを確かめ、一つでも満たさなければ失敗します。
§4 の地の文や表の ID、関係の表、`trace:formalizes` と `trace:unformalized` は sdlc が読まないため、追跡の検査だけが確かめます。
定義を変えたときに見直すドキュメントと確かめ直すテストは、`sdlc trace --id <ID>` で探します。

報告ごとの直し方は次のとおりです。
報告が規則の誤りを示していると考えたときは、規則を変える変更と、検査を変える変更を同じ変更で行います。

| 報告 | 直し方 |
|---|---|
| `undefined ID` | ID の誤記を直すか、定義を加える。書式の例に使う ID はフェンスの中に移す |
| `is also defined at`、`is defined outside the documents for` | 定義を一つにまとめ、§1 の表が定めるドキュメントに置く |
| `the table of ID kinds`、`in the table of ID kinds` | 接頭辞を加えるか除くときは、§1 の表と、追跡の検査（`formal/trace/`）の接頭辞の一覧と、`sdlc.yaml` の `definitions` を同じ変更で直す。`sdlc.yaml` には、定義を並べる節があるときに登録する |
| `no table of ID kinds` | §1 の表の見出しの列（接頭辞、定めるドキュメント）を戻す |
| `has no relation table`、`relation row has`、`None row`、`want a standard clause`、`want a GitHub clause`、`Clause "…" is not an ID`、`both Accepts and Possibly Rejects`、`table header`、`unknown Relation`、`relation table is not under a definition heading` | §6 の書式に合わせて関係の表を直す |
| `is a strong norm of a GATES role`、`is a recommended norm of a GATES role`、`in the table of standard clauses not applied`、`in the table of standard clauses not followed`、`is in both the table` | 条項を GOJ の Satisfies の行に挙げるか、「適用しない標準の条項」の表に理由とともに挙げる。推奨の規範で、適用されるが従わないときは「従わない標準の条項」の表に挙げる。強い規範は従わない標準の条項の表に挙げない。Satisfies か Narrows の行と二つの表のうち、二つ以上には挙げない |
| `no list of the Actors that are GATES roles` | OIDC JWT Profile の「GATES の役割に当たる Actor」の見出しと、「**Actor**：説明」の箇条書きを戻す |
| `has neither trace:formalizes nor trace:unformalized`、`has both`、`is Unconfirmed` | 条項か GOJ を形式化して `trace:formalizes` を置くか、`trace:unformalized` と理由を書く。Evidence が Unconfirmed の条項からは注釈を除く |
| `has trace:formalizes but no trace:examples lists it` | 条項の Quote と本文から期待する判定を導いた例の検査を加え、`trace:examples` に条項の ID を挙げる |
| `which has no trace:formalizes` | 条項を形式化して `trace:formalizes` を置くか、`trace:examples` から ID を外す |
| `has no trace:checks listing both IDs on …` | 報告が示す種類の検査（形式化しない GOJ か条項では Go のテストでもよい）に、GOJ と条項の両方の ID を挙げた `trace:checks` を置く。既にあるなら、期待する判定が関係の種類に合っているかを確かめる |
| `which no relation row of … links`、`which is not a Possibly Rejects relation` | 関係の行を削除したか種類を変えたなら、検査の `trace:checks` から ID を外すか、検査を直す。関係の行を書き忘れたなら、行を加える |
| `must be on the line`、`must be in a formal check`、`needs a check or run command with expect`、`which is not a standard clause`、`unknown annotation`、`is not an ID`、`lists no ID`、`needs one ID and a reason` | §7 の書式と位置に合わせて注釈を直す |

条項と GOJ のそれぞれを、どの述語が形式化し、どの検査とテストが確かめ、どの例の検査が当てはめているかは、`make trace-map` が Markdown の表として標準出力に書きます。
対応は注釈の側だけにあるため、この表は必要なときに生成し、コミットしません。
