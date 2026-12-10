# Lambda Design

## 1. Responsibility

Lambda は GitHub OIDC JWT の検証、Installation の解決、要求された対象と権限の発行認可、KMS 署名、GitHub App Installation Access Token の発行を実行します。
リポジトリポリシーを適用するデプロイでは、発行認可のために、各対象のリポジトリポリシーを GitHub API から取得します。

Invoke の入出力の契約は [Request and Response](request-response.md) に、保護対象の一覧とリポジトリポリシーの書式は [YAML Formats](yaml-formats.md) に定めます。
概念の定義は [Domain Model](domain.md) を正本とします。

## 2. Logical Components

```mermaid
flowchart LR
  E[Runtime Entry] --> H[Lambda Handler]
  H --> V[OIDC Verifier]
  H --> A[認可]
  H --> S[App セッション]
  H --> C[照合]
  S --> C
  S --> K[KMS Signer]
  S --> G[GitHub Client]
  S --> D[書式の読み取り]
```

| 領域 | Component | 責務 |
|---|---|---|
| 起動と組み立て | Runtime Entry | 起動時の固定設定の読み込みと各コンポーネントの組み立て、初期化の失敗の記録と異常終了、Lambda Runtime からの Payload と相関 ID の受け取りと、Lambda Handler の応答か相関 ID を確かめた結果のエラーの返却。Lambda Runtime のライブラリと AWS SDK の設定の読み込みを使う唯一のコンポーネントで、失敗の分類や値の検証の判断を持たない |
| 進行と記録 | Lambda Handler | 相関 ID の検証、Payload の形式検証、認証済みの Caller と発行要求からの認証済みの発行要求の作成、[Processing Flow](#3-processing-flow) の段階の順序（リポジトリポリシーの適用による段階の選択を含む）、各段階で確定した値の監査記録への記録と監査記録の出力、失敗の種別からエラーコードへの対応、応答形式。認可と照合の判定を持たない |
| 認証 | OIDC Verifier | GitHub OIDC JWT の署名・Issuer・Audience・時間・Claim 検証と Caller（Owner ID、Repository ID と、監査のためだけに添えるワークフロー実行 ID と試行番号、ワークフロー起動属性）の確定、署名検証済みの Claims Set の作成、Caller と文字列の Claim の集合を組にした認証済みの Caller の作成、Issuer の Discovery / JWKS の取得と保持 |
| 発行 | 権限 | Permission Entry、Permissions、許可権限、発行上限、権限の上限、水準の包含、付随権限 |
| 発行 | 許可 Caller | Claim の条件、許可 Caller とその集合、Claim の条件の照合（[Domain Model](domain.md) の RULE-017）。文書の中の位置を知らない |
| 発行 | 認可 | 認証済みの発行要求（Caller の Owner ID、文字列の Claim の集合、要求の対象と権限）と、認可の固定設定（許可オーナー、発行上限、保護対象の一覧、リポジトリポリシーの適用）と、取得済み Installation から発行可否を判定し、ポリシー読み取り許可と発行許可を確定。リポジトリポリシーを適用するデプロイでは、各対象のリポジトリポリシーの読み取り結果が要求の対象と同じ順と件数であることを確かめ、その状態からリポジトリポリシーの条件を判定し、読んだリポジトリの Repository ID を発行許可に持たせる。文書を読まず、ネットワーク通信を行わず、段階の順序を持たない |
| 発行 | 照合 | 発行結果、返却可能な発行結果、照合済みのポリシー読み取りトークン、Installation Access Token の型と、発行結果の発行許可とポリシー読み取り許可への照合（[Domain Model](domain.md) の INV-012、INV-019）。GitHub の応答の表現を知らず、ネットワーク通信を行わない |
| 発行 | App セッション | 一回の発行処理の GitHub への操作のまとめ。KMS Signer による GitHub App JWT の作成（セッションの作成）、GitHub Client を使った Installation の解決、トークンの発行と照合と、照合に失敗したトークンの失効。リポジトリポリシーの読み取りとして、ポリシー読み取りトークンの発行、ポリシー読み取り許可への照合、リポジトリポリシーの取得、ポリシー読み取りトークンの失効、取得の結果を文書の書式の読み取りでリポジトリポリシーの状態に翻訳したリポジトリポリシーの読み取り結果の作成も行う。認可条件を判定せず、Caller、発行要求、リポジトリポリシーの適用を知らない |
| 境界 | KMS Signer | 固定設定の Client ID と現在時刻から GitHub App JWT を組み立て、固定された非対称 KMS Key とアルゴリズムで署名 |
| 境界 | GitHub Client | GitHub API（Installation の取得、トークン発行、リポジトリポリシーの取得、トークンの失効）に対する HTTP 通信と応答の復号。発行応答は発行結果に翻訳する |
| 境界 | 書式の読み取り、固定設定の読み込み | 保護対象の一覧とリポジトリポリシーの文書（[YAML Formats](yaml-formats.md)）と、環境変数の値を、発行のモデルの値に翻訳 |

図は呼び出しと値の受け渡しの向きを示し、認可の中で使う権限と許可 Caller と、Runtime Entry から書式の読み取りと固定設定の読み込みへの呼び出しを省きます。
領域は、[Domain Model](domain.md#bounded-contexts-and-ubiquitous-language) の二つの Bounded Context（認証、発行）と、その上で発行処理を進めて記録する層（進行と記録）と、外部の表現を翻訳する境界です。

このコンポーネント区分は責務のモデルであり、Go パッケージへの一対一の対応を要求しません。

GitHub Client は発行応答を照合の発行結果に翻訳し、App セッションは照合を呼びます。
照合が GitHub の応答の表現を知らないのは、照合の規則を、発行応答を経ずに発行結果を値として作るテストで確かめ、発行応答の読み取りの規則を GitHub Client のテストで別に確かめるためです。
発行結果と、その中の Installation Access Token を作れるのは、発行応答を読む GitHub Client だけで、静的な検査で限ります。
ほかのコンポーネントが作れると、GitHub が発行していない値を照合に通し、返却可能な発行結果にできるためです。

GitHub App JWT とポリシー読み取りトークンの型は GitHub Client に置き、ほかのコンポーネントは値を取り出す口のない型として運びます。
値を取り出すメソッドを GitHub Client の外に公開しないことで、GitHub Client だけが取り出せることを、静的な検査でなく型で守るためです。
公開のメソッドを静的な検査で限る形では、資格情報を interface に代入して呼ぶ経路を検査が検出しません。
GitHub App JWT を作る KMS Signer は GitHub Client を参照せず、Runtime Entry が渡す GitHub App JWT の構築関数で署名済みの値を包みます。
KMS Signer が GitHub Client を参照すると、署名の部品の中で GitHub API の通信と、ほかの資格情報の型を使えるためです。
構築関数を参照できるのは Runtime Entry だけで、静的な検査で限ります。
Installation Access Token は、成功応答を書く Lambda Handler が値を取り出すため、取り出す口を公開し、静的な検査で限ります。

認可の固定設定を持つのは Lambda Handler だけで、Runtime Entry は一度だけ渡します。
二つのコンポーネントが別々に持つと、組み立ての誤りで、段階を選ぶ値と認可条件を選ぶ値が食い違い得るためです。
リポジトリポリシーの適用による分岐は、どの認可条件を課すかを選ぶ認可と、どの段階を行うかを選ぶ Lambda Handler の二か所だけにあり、どちらも認可の固定設定の同じ値から決まります。
App セッションは、作るときに Lambda Handler から認可の固定設定の許可オーナーと保護対象の一覧を受け取り、Installation の解決と発行結果の照合に使います。
リポジトリポリシーの適用、Caller、署名検証済みの Claims Set、発行要求、認証済みの発行要求は受け取りません。
発行結果の照合に要るのは、次のものだけです。

- 発行許可かポリシー読み取り許可。リポジトリポリシーを適用するデプロイの発行許可は、各対象のリポジトリポリシーを読んだリポジトリの Repository ID を持つ
- 許可オーナー
- 実効対象の名前と Repository ID の対応を突き合わせる保護対象の一覧

利用者に返すトークンの照合は、発行許可がリポジトリポリシーを読んだリポジトリの Repository ID を持つかどうかで比べるものが決まり、リポジトリポリシーの適用を見ません。
照合の相手を発行許可に集めると、適用の有無で照合の入口が分かれず、適用するデプロイで読んだ Repository ID を比べ忘れる経路ができないためです。

Caller と署名検証済みの Claims Set を見る条件は、認可のポリシー読み取り許可の確定と Grant が判定します。
App セッションは読む対象をポリシー読み取り許可として受け取り、リポジトリポリシーの読み取り結果を Lambda Handler に返し、Lambda Handler がそれを Grant に渡します。
リポジトリポリシーの読み取り結果を作れるのは App セッションだけで、静的な検査で限ります。
読んだリポジトリの Repository ID は照合済みのポリシー読み取りトークンの実効対象からだけ得られ、ほかのコンポーネントが作れると、読んでいないリポジトリの ID を発行許可に持たせられるためです。

資格情報の値を取り出せるコンポーネントは、次のとおりに限ります。
ほかのコンポーネントでは、ログやエラーにどう出力しても値が伏せられる型で運びます。
取り出せる箇所を限ると、資格情報がログやエラー本文に出る経路を、その箇所の確認に絞れるためです。
伏せた値は、資格情報の種類によらず、どの出力でも同じ表記にします。
伏せ方が資格情報ごとに異なると、直すときに一部の資格情報だけが直り、ほかの資格情報が出力に残り得るためです。

| 資格情報 | 値を取り出せるコンポーネント |
|---|---|
| 未検証の GATES 用 OIDC JWT | OIDC Verifier |
| GitHub App JWT | GitHub Client。GitHub App JWT を App セッションの外に出さない |
| Installation Access Token | 成功応答を書く Lambda Handler と、失効を要求する GitHub Client |
| ポリシー読み取りトークン | GitHub Client だけ。リポジトリポリシーの取得と失効の要求に使い、ポリシー読み取りトークンを App セッションの外に出さない |

検証済みの GATES 用 OIDC JWT は、OIDC Verifier が Caller を確定する間だけ存在し、OIDC Verifier の外に出しません。
OIDC Verifier の外に出すのは、認証済みの Caller と、署名を含まない [Domain Model](domain.md#audit-record) の署名検証済みの Claims Set だけです。
署名検証済みの Claims Set を作れるのは OIDC Verifier だけで、使うのは監査記録を出力する Lambda Handler と認可だけです。

認可が署名検証済みの Claims Set に対して使えるのは、Claim の名前から文字列の値を引く操作だけです。
照合に要るのはこの操作だけで、署名検証済みの Claims Set の全体や文字列以外の値を読める形にすると、許可 Caller の Claim の条件との照合（[OIDC JWT Claims](oidc-jwt-claims.md) の GOJ-CLAIM-CONDITION）のほかの判定に Claim を使える経路ができるためです。
名前はエスケープを解いた後の名前の厳密一致で引き、値は JSON のエスケープを解いた後の文字列で返します。
文字列でない Claim（数値、真偽値、配列、オブジェクト、`null`）は、この操作で値を返さず、照合に渡す値に含めません。
数値や配列と条件の文字列の比べ方を決めないためです。
照合に渡す値（[Domain Model](domain.md) の文字列の Claim の集合）を作れるのは署名検証済みの Claims Set だけです。

監査記録に残す値と照合に使う値は、署名を検証した同じ Payload から作ります。
別々に作ると、二つの値の作り方の違いで、監査記録に残した Claim と照合した Claim が食い違い、記録から許可と拒否の理由を調べられなくなるためです。
照合に使う文字列の Claim の集合は、OIDC Verifier が Caller と組にして認証済みの Caller として返し、認可は認証済みの発行要求を通してだけ受け取ります。
Lambda Handler が Caller と文字列の Claim の集合を別々に受け取って組み合わせる形にすると、別の JWT に由来する Caller と Claim で認可できる形になるためです。
認証済みの Caller を作れるのは OIDC Verifier だけ、認証済みの発行要求を作れるのは Lambda Handler だけで、どちらも静的な検査で限ります。

### 2.1 Runtime Entry

Lambda Handler は、Invoke の Payload をバイト列のまま受け取り、応答を JSON に符号化したバイト列で返します。
Lambda の Invoke API は JSON として読めない Payload を関数に渡さずに `InvalidRequestContentException` で拒否しますが、重複したキー、オブジェクトの後に続くデータ、未知のフィールドを含む Payload は関数に渡します。
Payload を Lambda Runtime のライブラリに復号させると、こうした Payload が Lambda Handler に届く前に `FunctionError` になるか、[Validation](request-response.md#22-validation) を経ずに読み替えられ、`invalid_request` の応答と監査記録を返せないためです。

固定設定のうち Issuer と API Host は本ドキュメントが（[§4.1](#41-oidc-validation)、[§4.3](#43-github-client)）、リポジトリポリシーのパスは [YAML Formats](yaml-formats.md#2-repository-policy) が固定し、残りの値（許可オーナー、Client ID、GATES 用 Audience、KMS Key ARN、発行上限、保護対象の一覧、リポジトリポリシーの適用）は Runtime Entry が起動時に環境変数から読みます。
読んだ値を [Domain Model](domain.md) の許可オーナー、発行上限、保護対象の一覧、リポジトリポリシーの適用の不変条件（INV-004、INV-015、INV-016、INV-018）で検証するのは固定設定の読み込みであり、Runtime Entry はその結果を受け取るだけで、値の検証の判断を持ちません。
環境変数の欠落か不正な値、[Domain Model](domain.md) の許可オーナー、認証の固定設定、署名の固定設定、発行上限、保護対象の一覧、リポジトリポリシーの適用の不変条件（INV-004、INV-005、INV-006、INV-015、INV-016、INV-018）の違反、AWS SDK の設定の読み込みの失敗は、どれも初期化の失敗です。
初期化に失敗した Runtime Entry は、ログに記録して異常終了し、Lambda Handler を Lambda Runtime に渡しません。
Lambda はこの Invoke を `Runtime.ExitError` の `FunctionError` にします（[AWS Fault Injection](../research/aws/fault-injection.md)）。

要求ごとに `internal_error` を返す形にしないのは、どの失敗も固定設定かデプロイの誤りで再実行では解消せず、要求を受け付けても発行が一度も成立しないためです。
初期化を失敗させれば、設定の誤りが Invoke の時点で明らかになり、Lambda Handler に未初期化の部品を扱う分岐が要りません。
初期化の失敗のログには、満たさなかった条件と、どの値の条件かを書き、値を書きません。
固定設定の読み込みで見つけた環境変数の欠落と不正な値は、複数あればそのすべてを一度の初期化の失敗として書きます。
デプロイの誤りを、一度の Invoke でまとめて直せるようにするためです。
AWS SDK の失敗も、SDK の文言を含めず、設定を読めなかったことだけを書きます。

発行上限の環境変数は、`contents:read,pull_requests:write` のように、権限名と水準を `:` でつないだ組をカンマで区切って並べた文字列です。
組の並びは意味を持ちません。
要求は水準の包含で照合するため（[Domain Model](domain.md) の水準の包含）、同じ権限名の複数の水準を並べた値（`contents:read,contents:write`）は、最も高い水準だけを書いた値（`contents:write`）と同じ意味になります。
この値を不正な値にしないのは、低い水準の組があってもなくても許す要求が変わらず、運用者が書いた値と Lambda が使う値が食い違わないためです。
固定設定の読み込みは、次のどれかに当たる値を不正な値にします。

- 空文字列、空の要素（先頭、末尾、連続したカンマ）
- `:` をちょうど一つ含まない要素、権限名か水準が[権限名と水準の文字種](request-response.md#権限名と水準の文字種)に合わない要素（前後の空白を含む）
- 同じ組の重複
- 許可権限に含まれない組

前後の空白を除かず、重複を一つにまとめないのは、どちらも書き損じであることが多く、読み替えると運用者が書いた値と Lambda が使う値が食い違うためです。
許可権限に含まれるかも固定設定の読み込みで確かめるため、この誤りも環境変数の名前で示します。
不正な要素が複数あれば、そのすべてを、要素の位置と満たさなかった条件とともに、環境変数の名前を付けた一つの誤りとして書きます。
許可権限に含まれるかは Terraform が確かめず（[AWS Infrastructure Design](aws-infrastructure.md#52-plan-time-validation)）、適用した後の初期化で初めて分かるため、環境変数の誤りと同じく、まとめて直せるようにします。

リポジトリポリシーの適用の環境変数は、`true`（適用する）か `false`（適用しない）の文字列です。
固定設定の読み込みは、`true` と `false` のほかの値（空文字列、`True`、`1`、`yes`、前後の空白を含む値）を不正な値にし、欠落とともに初期化の失敗にします。
読み替えずに拒否するのは、欠落と書き損じをどちらかの値に読むと、運用者が決めていない動作になるためです（[Domain Model](domain.md) の INV-018）。

### 2.2 Dependency Direction

[§2](#2-logical-components) の図が呼び出しと値の受け渡しの向きを示すのに対し、本節は、コンポーネントがほかのコンポーネントの型と関数を参照してよい向きを定めます。
参照の向きを限るのは、発行の判定の規則が外部の表現、通信、進行の順序の変更に巻き込まれず、規則を値だけで確かめられるようにするためです。

```mermaid
flowchart TD
  E[Runtime Entry] --> H[Lambda Handler]
  E --> V[OIDC Verifier]
  E --> S
  E --> B
  H --> V
  H --> M[監査記録]
  H --> S[App セッション]
  S --> C[照合]
  C --> A[認可]
  A --> AC[許可 Caller]
  AC --> P[権限]
  subgraph B[境界]
    K[KMS Signer]
    G[GitHub Client]
    D[書式の読み取り]
    F[固定設定の読み込み]
  end
  B --> C
```

図の矢印は参照してよい向きです。
矢印の先が発行の領域のコンポーネントなら、そこから矢印をたどって届く発行の領域のコンポーネントも参照してよいとします。
図にない向きの参照は、次の規則に当たるものだけを許します。

- **共有する基礎**：名前と ID、失敗、資格情報を伏せる型と、構築関数を経ていないゼロ値で止める部品（[§5](#5-failure-handling)）は、どのコンポーネントも参照してよい。未検証の GATES 用 OIDC JWT の型も共有する基礎に置くが、参照するのは、値を作る Payload の形式検証、運ぶ Lambda Handler、値を取り出す OIDC Verifier だけである。共有する基礎は、ほかのコンポーネントを参照しない
- **認証が渡す値**：認証済みの Caller とその中の Caller、文字列の Claim の集合は、OIDC Verifier が作り、発行の領域と Lambda Handler が参照する。発行の領域は、署名検証済みの Claims Set を含め、OIDC Verifier のほかの部分を参照しない
- **発行要求**：Payload の形式検証が作る発行要求は、Lambda Handler、認可、監査記録が参照する。発行要求は、権限と共有する基礎だけを参照する
- **OIDC Verifier の中**：GitHub の Claim の解釈が標準仕様に沿う検証（[§4.1](#41-oidc-validation)）を参照し、逆向きには参照しない。標準仕様に沿う検証を参照できるのは、GitHub の Claim の解釈と Runtime Entry だけである
- **監査記録**：参照できるのは Lambda Handler だけである。監査記録は、記録する値を持つ認可、認証が渡す値、署名検証済みの Claims Set、発行要求、失効の結果、エラーコードを参照し、未検証の GATES 用 OIDC JWT、GitHub App JWT、Installation Access Token、ポリシー読み取りトークンの型を持つコンポーネントを参照しない。発行要求とともに未検証の GATES 用 OIDC JWT を返す Payload の形式検証は呼ばない
- **外部のライブラリ**：使えるのは、標準仕様に沿う検証、境界、Runtime Entry だけである

境界が照合を参照するのは、外部の表現を発行の領域の値に翻訳するためです。
App セッションは、通信を GitHub Client に任せ、リポジトリポリシーの取得の結果を書式の読み取りでリポジトリポリシーの状態に翻訳しますが、この二つを参照しません。
使う GitHub Client の操作を、発行のモデルの型だけで書いた口（interface）として App セッションの側に定め、書式の読み取りは取得の結果から状態を返す関数として受け取り、Runtime Entry が両方を渡します。
App セッションが境界を参照すると、口に挙げていない GitHub Client の操作と GitHub の表現や、書式の読み取りが扱うほかの文書（保護対象の一覧）の読み取りを、App セッションの中で使えるためです。
逆向きに、GitHub Client も App セッションを参照しません。

コンポーネントごとに参照してよい Go の package と外部のライブラリの列挙は、golangci-lint の設定（`scripts/golangci-lint/.golangci.yml` の depguard）が持ち、許していない参照を `make lint` で拒否します。

## 3. Processing Flow

「（適用時）」を付けた手順は、リポジトリポリシーを適用するデプロイでだけ行います。

1. Lambda Handler が Payload を形式検証し、GATES 用 OIDC JWT と発行要求を取り出す。
2. OIDC Verifier が GATES 用 OIDC JWT を認証し、認証済みの Caller と署名検証済みの Claims Set を確定する。Lambda Handler は、認証済みの Caller と発行要求から認証済みの発行要求を作る。手順 3、5、7 の認可は、この値と認可の固定設定を入力にする。
3. 認可が、[Security Design](security.md#31-authorization-rule) の認可条件 1 から 4 を番号順に判定する（事前認可）。保護対象の条件は、要求した完全名のリポジトリ名が保護対象の名前と一致するすべての保護対象について、署名検証済みの Claims Set をその許可 Caller の Claim の条件と照合して判定する（[Domain Model](domain.md) の RULE-015、RULE-017）。リポジトリポリシーを適用するデプロイでは、続けて[対象の件数の上限](request-response.md#対象の件数の上限)を判定する。
4. Lambda Handler が App セッションを作り、その Installation の解決を呼ぶ。App セッションは、作るときに KMS Signer で GitHub App JWT を作り、Installation の解決で GitHub Client に許可オーナーの Installation を取得させる。Lambda Handler は、取得した Installation を監査記録に詰める。
5. （適用時）認可が取得した Installation の有効性を確かめ、手順 3 の条件を判定し直し、ポリシー読み取り許可を確定する（[Domain Model](domain.md) の INV-020）。
6. （適用時）App セッションが、ポリシー読み取り許可の対象と `single_file:read` を明示してポリシー読み取りトークンを発行させ、発行応答をポリシー読み取り許可と照合する（[Domain Model](domain.md) の INV-019）。照合には、手順 8 と同じく、各実効対象とすべての保護対象の組の照合を含む。照合を通れば、各対象のリポジトリポリシーを要求の対象の順に一つずつ取得する。取得の後か照合の失敗の後に、ポリシー読み取りトークンの失効を試みる。失効を試みた後に、取得の結果を文書の書式の読み取りでリポジトリポリシーの状態にし、照合済みの実効対象の Repository ID と組にしたリポジトリポリシーの読み取り結果を作る。
7. 認可が取得した Installation の有効性を確かめ、手順 3 の条件を判定し直す。リポジトリポリシーを適用するデプロイでは、手順 6 のリポジトリポリシーの読み取り結果が要求の対象と同じ順と件数であることを確かめ、各対象のリポジトリポリシーの条件（[Domain Model](domain.md) の RULE-016）も、手順 3 と同じく署名検証済みの Claims Set を許可 Caller の Claim の条件と照合して判定する。すべてを満たせば、発行許可を確定する（Grant）。適用するデプロイの発行許可は、読み取り結果から、各対象のリポジトリポリシーを読んだリポジトリの Repository ID を持つ。
8. App セッションが発行許可の対象と Permissions を明示して GitHub API にトークンを発行させ、発行応答を発行許可と照合する。照合には、各実効対象とすべての保護対象の組について、リポジトリ名の一致と Repository ID の一致が両方成り立つか両方成り立たないことを含む。発行許可がリポジトリポリシーを読んだリポジトリの Repository ID を持てば、各実効対象の Repository ID が、完全名が同じ対象のその Repository ID と一致することも含む（[Domain Model](domain.md) の INV-012）。
9. Lambda Handler が監査記録を出力し、応答を返す。

どの手順で失敗しても、エラーコードで終わり、以降の手順に進みません。
ただし、手順 6 でポリシー読み取りトークンの文字列を取得していれば、照合と取得の成否によらず、失効を試みてから終わります（[§4.2](#42-github-app-jwt)）。
手順 1 の前に相関 ID が UTF-8 として正しくないと分かった場合は、どの手順にも進まず `FunctionError` になります。

リポジトリポリシーを適用しないデプロイでは、手順 7 はリポジトリポリシーの条件を判定しません。
手順 3 も対象の件数の上限を判定しません。
発行許可がリポジトリポリシーを読んだリポジトリの Repository ID を持たないため、手順 8 の照合にその Repository ID との一致は加わりません。
GitHub API の呼び出しは Installation の取得と発行だけで、時間の予算は [§4.4](#44-call-time-budget) の適用しないデプロイの値です。

手順 6 は、一つの対象の取得が失敗した時点で、残りの対象を取得せずに失効へ進みます。
取得の失敗は、一時的な障害か内部障害で発行処理を終わらせ、残りの対象の結果が判定を変えないためです（[Domain Model](domain.md) の RULE-016、Failure Kinds）。
リポジトリポリシーがない、ファイルでない、大きすぎるという取得の結果は失敗ではなく、残りの対象の取得を続けます。
これらの結果の対象の後ろに取得できない対象があれば、一時的な障害で終わる必要があり（[Domain Model](domain.md) の RULE-016）、それはすべての対象を読むまで分からないためです。
すべての対象を読んでから Grant が判定するため、[§6](#6-audit-record) の示す対象は、要求の対象の順で最初に条件を満たさない対象になります。
取得を並行させないのは、件数の上限の下では直列でも時間の予算に収まるためです。

Owner ID、権限、オーナー名、保護対象の照合（手順 3）を Installation の取得（手順 4）より先に置くのは、KMS と GitHub API の呼び出しを認可の見込みがある要求だけに限るためです。
保護対象の条件は、要求と署名検証済みの Claims Set と保護対象の一覧だけで判定でき、Installation を要しません。
手順 3 で判定すれば、保護対象に当たる対象を含み、許可のない要求では、GitHub 側でトークンが発行されません。

手順 3 では、許可権限の確認を別の条件として判定したうえで、水準の包含の規則そのものにも許可権限に含まれることの条件を持たせます（[Domain Model](domain.md) の水準の包含）。
発行上限が許可権限の一部であること（INV-015）に頼ると、発行上限の `write` が許可権限にない `read` を許し得るためです。
二つの確認のどちらかを誤っても、もう片方が拒否します。
付随権限 `metadata:read` は要求の Permissions に含めず、要求の Permissions だけを権限の上限に照合します。

手順 6 と手順 8 の照合を、名前が一致した保護対象だけでなく、すべての保護対象との組で行うのは、改名した保護対象を新しい名前で要求した場合を検出するためです。
この要求は手順 3 で保護対象に当たらず、実効対象の Repository ID だけが保護対象の ID に一致します。
手順 6 でも保護対象との組を照合するのは、この食い違いを、利用者に返すトークンを発行する前に検出するためです。

手順 7 の Grant は、手順 3 を通った要求にも認可条件を判定し直し、満たさなければ認可拒否を返します。
[Domain Model](domain.md) の発行許可の不変条件（INV-011）を、Grant だけで守れるようにするためです。
手順 5 も同じ理由で手順 3 の条件を判定し直し、ポリシー読み取り許可の不変条件（INV-020）をそれだけで守れるようにします。
保護対象の条件も手順 5 と手順 7 の両方で判定します。
どちらか一方で判定しても保護対象の一覧は守れますが、両方で判定し、それぞれの許可がそれだけで不変条件を満たすようにします。
認可条件と Installation の有効性の両方を満たさない要求は、手順 3 が手順 4 より先にある順序に合わせて、認可拒否として返します。
手順 7 は、手順 3 の条件、Installation の有効性、リポジトリポリシーの条件の順に判定します。
手順 5 を通った要求では、リポジトリポリシーの条件だけが満たされないことがあります。

## 4. External Integrations

### 4.1 OIDC Validation

OIDC Verifier は、GATES 用 OIDC JWT を [OIDC JWT Claims](oidc-jwt-claims.md) と [OIDC JWT Signature](oidc-jwt-signature.md) の受理条件で検証し、成立したときだけ Caller を確定します。
受理条件はこれらの設計を正本とし、検証ライブラリの既定値で置き換えません。
Caller はリポジトリ名を持ちません。
`sub` の名前部分は形式だけを確かめ、Caller の確定に使いません（[OIDC JWT Claims](oidc-jwt-claims.md) の GOJ-SUB-FORMAT）。
`sub` の値も、ほかの Claim と同じく、許可 Caller の Claim の条件として照合され得ます。
許可 Caller の `repository` の条件は、認可が署名検証済みの Claims Set の `repository` の Claim と照合します（[§2](#2-logical-components)）。
署名の検証そのものは暗号ライブラリに任せ、自作しません。

本節は、OIDC JWT Signature がコンポーネント設計に委ねる Discovery / JWKS の取得、保持、再取得、除外した JWK の記録を定めます。

- **取得先**：Issuer は `https://token.actions.githubusercontent.com` に固定する。リダイレクトに従わず、JWT の Header や利用者入力から取得先を変更しない。
- **取得の時点と保持**：Discovery / JWKS は Lambda の初期化ではなく最初の認証で取得する。初期化時に取得すると、取得の失敗を Handler が相関 ID 付きのエラーとして返せないためである。取得に成功した Discovery は実行環境内で保持して再取得せず、取得に失敗した内容は保持しない。そのため Issuer が公開鍵の取得先を変えて古い取得先が使えなくなると、実行環境が入れ替わるまで一時的な障害か内部障害で止まる。JWKS は使用可能な鍵だけを、有効期限を設けずに保持する。有効期限を設けないことで受容するリスクは [Security Design](security.md#5-failure-audit-and-security-risks) に定める。
- **取得前の拒否**：[OIDC JWT Signature](oidc-jwt-signature.md) の直列化の条件（GOJ-SERIALIZATION-COMPACT）と JOSE Header の条件（GOJ-HEADER-JSON、GOJ-HEADER-ALG、GOJ-HEADER-KID、GOJ-HEADER-CTY、GOJ-HEADER-CRIT、GOJ-HEADER-B64）、[OIDC JWT Claims](oidc-jwt-claims.md) の Claims Set の JSON と Claim 名の条件（GOJ-CLAIMS-JSON、GOJ-CLAIM-NAME-ALIAS）と GOJ-EXP の NumericDate の型と範囲は、Issuer の鍵情報に依存しない。これらを満たさない JWT は、Discovery / JWKS を取得せずに `invalid_id_token` で拒否する。不正な JWT が再取得の上限を消費せず、Issuer の障害時にもエラーの種別が変わらないためである。
- **JWKS の再取得の上限**：保持した鍵集合に、JWT の `kid` で一意に選べて署名が一致する使用可能な鍵がなければ、JWKS の再取得を試みる。取得の試行は、成否にかかわらず、同じ実行環境内で前回の試行の開始から 1 分に 1 回までとし、並行した試行は一つにまとめる。上限の間は取得せず、前回の試行が取得失敗なら同じ種別を返す。JWKS の構造の異常、秘密情報の混入、使用可能な鍵が 1 つもない場合も取得失敗とし、直前に取得に成功した鍵集合を置き換えない。1 分は取得頻度の抑制とローテーションへの追従を両立させるために置いた初期値で、実環境のローテーションでは検証していない。
- **除外した JWK の記録**：JWK の受理条件を満たさず除外した JWK は、`keys` 内の位置、`kid`、除外の理由を、運用者向けのログに WARN で記録する。鍵の値、応答本文、ライブラリのエラー文言は記録しない。運用者は位置と `kid` から Issuer の JWKS を直接確かめられるためである。
- **取得の制限**：Discovery と JWKS の応答サイズの上限は、それぞれ 64 KiB とする。調査時の応答（[Discovery](../research/github/oidc-discovery.md)、[JWKS](../research/github/oidc-jwks.md)）が約 10 倍に増えても収まり、想定外に大きい応答を読み込み続けない大きさである。各取得のタイムアウトは [Call Time Budget](#44-call-time-budget) に置く。

OIDC Verifier の中は、知識の出所で二つのモジュールに分けます。
標準仕様とライブラリの更新による変更と、GitHub の Claim の変更が、別々のモジュールに入るようにするためです。

- **標準仕様に沿う検証**：直列化、JOSE Header、取得前の拒否、Discovery / JWKS の取得と保持、JWK の受理、署名の検証、登録済みの Claim（`iss`、`aud`、`exp`、`nbf`、`iat`）の判定。検証ライブラリを使うのは、このモジュールだけである。署名を検証した Payload と、登録済みの Claim の判定の結果を返す
- **GitHub の Claim の解釈**：`sub` の形式、ID の Claim の表記と整合、Caller とワークフロー起動属性の確定、署名検証済みの Claims Set と認証済みの Caller の作成。検証ライブラリを使わない。OIDC Verifier の中で GitHub に固有の Claim の名前を知るのは、このモジュールだけである

GitHub の Claim の解釈は、登録済みの Claim の判定で拒否した JWT からも署名検証済みの Claims Set を作り、Caller は作りません。
Claim 名の一意な解釈（FR-AUTHN-004）は、標準仕様に沿う検証が取得前の拒否で確かめます。
GitHub の Claim の解釈も、GOJ-CLAIMS-JSON と GOJ-CLAIM-NAME-MATCH のとおりに Claim を読みます。

### 4.2 GitHub App JWT

GitHub App JWT の GitHub 側の仕様は [GitHub App Constraints](../external/github/app.md) の「GitHub App and App JWT」の節を参照します。
本節は、GATES が作る GitHub App JWT の内容と使い方を定めます。

- **`iss`**：デプロイ時の固定設定にある GitHub App の Client ID にする。GitHub は App ID も受け付けるが、Client ID を推奨している。Installation ID、Owner ID、要求の値を使わない。
- **`iat`**：生成時刻の 60 秒前にする。GitHub が時計差への備えとして推奨する値である。
- **`exp`**：生成時刻の 5 分後にする。GitHub の上限の 10 分より短くし、Lambda と GitHub の時計がどちらの向きに数分ずれても、上限を超えず、使い終わる前に期限が来ないようにする。使い終わるまでの時間は [Call Time Budget](#44-call-time-budget) にある。
- **時刻の表現**：`iat` と `exp` は、UTC の秒単位の整数を JSON の数値として置く（RFC 7519 の NumericDate）。
- **JOSE Header**：`{"alg":"RS256","typ":"JWT"}` に固定し、JWS Compact Serialization で KMS に署名させる。`typ` は任意の Header Parameter だが置く。GitHub が Installation の取得を受け付けた[調査記録](../research/github/app-installation.md)の GitHub App JWT がこの Header であり、`typ` のない JWT を GitHub が受け付けるかは確かめていないためである。

- GitHub App JWT は要求ごとに 1 回だけ作り、Installation の取得（[Processing Flow](#3-processing-flow) の手順 4）、ポリシー読み取りトークンの発行（手順 6）、発行（手順 8）に使う。要求をまたいで保持しない。保持すると、有効期限の管理と、期限の近い GitHub App JWT を使って GitHub に拒否される失敗が加わる。
- 署名で作った GitHub App JWT は、一回の発行処理の GitHub への操作をまとめる App セッションに持たせる。App セッションは、Installation の解決（手順 4）、リポジトリポリシーの読み取り（手順 6）、発行と照合（手順 8）の三つの操作を持ち、GitHub App JWT を返す口を持たない。各操作は照合と失効の試行までを操作の中で終え、ポリシー読み取りトークンを操作の外に出さない。Lambda Handler は App セッションを持ち、操作の間の手順 5（ポリシー読み取り許可の確定）と手順 7（Grant）で認可を呼ぶが、GitHub App JWT とポリシー読み取りトークンの値を取り出せない。取り出せると、Lambda Handler のログやエラーに出し得る値が増え、手順の間で資格情報を持ち回る経路が App セッションの外にできる。
- 各操作は、失敗した段階の種別をそのまま返し、照合失敗には利用者に返すトークンの失効の結果を添える。リポジトリポリシーの読み取りは、どの結果にもポリシー読み取りトークンの失効の結果を添える。発行と照合は発行許可を、リポジトリポリシーの読み取りはポリシー読み取り許可を入力の型として要求する。どちらの許可も認可の確定だけが作り、ゼロ値は GitHub Client が要求を送らずに止める。照合と失効の試行を操作の単位に持たせるのは、操作を手順と異なる順に呼んでも、照合を通らないトークンを返す経路と、ポリシー読み取りトークンの失効を試みずに抜ける経路を作らないためである。
- App セッションは、Lambda Handler が一回の発行処理の中で手順 3 の後に一つだけ作り、その発行処理の中だけで使い、要求をまたいで保持しない。同じ App セッションの操作は何度でも呼べるため、GitHub App JWT を要求ごとに 1 回だけ作り要求をまたいで使わないことは、App セッションの側ではなく、Lambda Handler が App セッションを一回の発行処理の中でだけ持つ形で守る。作成を経ていないゼロ値の App セッションは GitHub App JWT と GitHub Client を持たず、どの操作も GitHub API に要求を送る前に止まる。
- Grant に渡すのは、対象ごとのリポジトリポリシーの読み取り結果（対象の完全名、読んだリポジトリの Repository ID、リポジトリポリシーの状態）だけで、ポリシー読み取りトークン、文書の文字列、HTTP の応答を渡さない。文書の書式が不正でも、それは有効なリポジトリポリシーがないという状態であり、取得の失敗ではない。取得できない対象があれば Grant を呼ばず、取得の失敗の種別で終わる。
- ポリシー読み取りトークンの失効は、手順 6 でトークン文字列を取得できたときに必ず試みる。照合に失敗したら取得せずに試み、照合を通ったら取得を終えた後に、取得の成否にかかわらず試みる。手順 7 の前に試みるのは、GitHub 側に残る時間を短くするためで、取得の後にポリシー読み取りトークンを使う手順はない。リポジトリポリシーの読み取りは、トークン文字列を取得した後に、失効を試みずに操作を抜ける経路を持たない。panic で抜ける場合も、抜ける前に試みる。

### 4.3 GitHub Client

Installation の取得、トークンの発行と失効、リポジトリポリシーの取得の GitHub API の仕様は、[GitHub App Constraints](../external/github/app.md) を参照します。
本節は、GATES がどのエンドポイントをどう使うかを定めます。

- **Installation の取得**：GitHub App JWT で、許可オーナーの種別が Organization なら `GET /orgs/{org}/installation`、ユーザーアカウントなら `GET /users/{username}/installation` を呼び出す。`GET /repos/{owner}/{repo}/installation` はどちらの種別にも使えるが、採用しない。要求されたリポジトリから Installation を引くことになり、固定した設定から Installation を導出する [Requirements](../spec/requirements.md) FR-OPS-001 から外れるためである。停止の判定は認可が行う。
- **トークンの発行**：`POST /app/installations/{installation_id}/access_tokens` に、発行許可の対象と Permissions を必ず指定する。発行 API の `repositories` はリポジトリ名だけを受け取るため、発行許可の各完全名を一度だけ `/` で分割し、リポジトリ名の部分を渡す。分割前の完全名は、発行応答の `full_name` との照合に使う。
- **ポリシー読み取りトークンの発行**：トークンの発行と同じエンドポイントに、ポリシー読み取り許可の対象のリポジトリ名と `{"single_file":"read"}` を指定する。発行応答は、トークンの発行と同じ規則で読み、読めるファイルのパスを加えて読む（下の表）。
- **リポジトリポリシーの取得**：ポリシー読み取りトークンで、`GET /repos/{owner}/{repo}/contents/gates.yaml` を呼び出す。対象は、照合済みのポリシー読み取りトークンの実効対象に当たる、ポリシー読み取り許可の完全名だけとし、一度だけ `/` で分割したオーナー名とリポジトリ名を、それぞれパスの 1 区画としてエスケープして置く。パスはリポジトリポリシーのパスの定数で、`ref` は付けない。`ref` を省くと既定ブランチを読み（[GitHub App Constraints](../external/github/app.md) の GH-APP-CONTENTS-REF-DEFAULT）、呼び出し元が ref を選ぶ余地がない。応答は下の[リポジトリポリシーの取得の応答の分類](#リポジトリポリシーの取得の応答の分類)で読む。
- **トークンの失効**：照合に失敗したトークンと、ポリシー読み取りトークンの失効には `DELETE /installation/token` を使う。このエンドポイントは App JWT ではなく、失効させる Installation Access Token 自体で認証する。`204` だけを失効の成功とし、失敗しても再試行せずに監査記録へ残す。
- **API Host**：`https://api.github.com` に固定し、利用者入力から変更しない。GATES が対象とするのは GitHub.com だけである。
- **リダイレクト**：従わず、`3xx` は成功以外の応答として扱う。リダイレクト先は GATES が選んだエンドポイントではなく、その応答を Installation や発行応答、リポジトリポリシーとして読む根拠がないためである。また、従うと、固定した API Host の外へ GitHub App JWT かポリシー読み取りトークンを送り得る。
- **TLS**：TLS 1.3 だけを使い、TLS 1.3 に対応しない相手とは接続せず、一時的な障害にする。API Host は TLS 1.3 に対応し、TLS 1.2 を使わなければ、TLS 1.2 の暗号スイートの選び方が問題にならないためである。BCP 195 の RFC 9325 は実装に TLS 1.2 への対応を求めるため、GATES は BCP 195 のすべてに従うとは主張しない。Discovery と JWKS の取得も同じく TLS 1.3 だけを使う（[OIDC JWT Signature](oidc-jwt-signature.md) の GOJ-DISCOVERY-ISSUER と、従わない標準の条項の OIDCD-TLS-BCP195）。
- **API バージョン**：すべての要求の `X-GitHub-Api-Version` に、[GitHub App Constraints](../external/github/app.md) が REST API を確認したバージョンを付ける（同 GH-APP-API-VERSION-HEADER、GH-APP-API-VERSION-CLOSING）。省略すると既定のバージョンが使われ、そのサポートが終わると既定が変わるため、GATES のコードを変えずに応答の形が変わり得る。指定したバージョンのサポートが終わると、GitHub は `410 Gone` を返し、`installation_unavailable` になる。再試行では解消せず、バージョンを更新するまで発行が止まる。更新するときは、GitHub App Constraints と調査記録を新しいバージョンで確かめ直す。
- **`User-Agent`**：すべての要求に、GATES を示す固定の値を付ける。GitHub は `User-Agent` のない要求を拒否し、値にアプリケーションの名前を推奨する（同）。
- **応答サイズの上限**：Installation の取得の応答は 64 KiB、発行応答は 16 MiB、リポジトリポリシーの取得の応答は 2 MiB とする。失効の応答は、成否をステータスだけで判定するため本文を読まず、上限を設けない。Installation の取得の 64 KiB は、Discovery と JWKS の上限と同じく、[調査記録](../research/github/app-installation.md)の応答が増えても収まり、想定外に大きい応答を読み込み続けない大きさとする。発行応答は対象 1 件ごとにリポジトリの完全な表現を持ち、[調査記録](../research/github/installation-access-token.md)では 12 文字のリポジトリ名で 1 件あたり約 6 KB だった。この表現はリポジトリ名を約 40 回、オーナー名を約 50 回繰り返すため、100 文字のリポジトリ名と 39 文字のオーナー名では 1 件あたり約 12 KB になる。16 MiB は対象 500 件で 1 件あたり約 33 KB まで収まる大きさとする。説明文やトピックのような自由記述のフィールドの最大長は確かめていない。ポリシー読み取りトークンの発行応答も発行応答で、上限は同じである。リポジトリポリシーの取得の 2 MiB は、内容を返す 1 MB 以下のファイルの応答が、Base64 の符号化（4/3 倍）と、`content` に含まれ得る改行を含めても収まる大きさとする。リポジトリポリシーの大きさの上限（64 KiB）に合わせないのは、64 KiB を超えて 1 MB 以下のファイルの応答も最後まで読み、`size` で大きすぎるリポジトリポリシーと分類するためである。応答を 64 KiB 程度で読むのをやめると、そのファイルは形が想定と異なる応答になり、リポジトリの側が直す拒否として伝わらない。
- **上限を超えた応答**：Installation の応答は、形式が想定と異なる応答として `installation_unavailable` にする。リポジトリポリシーの取得の応答は、形式が想定と異なる応答として `internal_error` にする。発行応答は、形式が想定と異なる発行応答として `issuance_verification_failed` にし、失効を試みない。トークン文字列は、完全に受信して解釈できた発行応答からだけ取り出す。途中までの本文からトークン文字列を探すと、壊れた JSON の解釈という別の規則が要るためである。この場合、GitHub 側で発行されたトークンは有効期限まで残り得る。
- **発行応答の読み取り**：`201` の本文は、`token` とほかのフィールドを独立に読む。`token` を読み取れれば、ほかのフィールドが欠落しているか読み取れなくても発行結果にし、読み取れなかったことを発行結果に残す。本文を JSON のオブジェクトとして解釈できない場合（JSON でない、読まないフィールドの中を含めて本文のどこかに同じ名前の重複がある、UTF-8 として正しくない文字列がある）は、`token` を含めてどのフィールドも読み取らない。読み取れなかったフィールドは `issuance_verification_failed` になり、どの読み取りも失敗の種別を変えないため、GitHub Client は `201` をエラーにしない。
- **名前の重複**：同じ名前を重複して持つ Installation の応答は、形式が想定と異なる応答として `installation_unavailable` にする。重複した名前のどちらの値を読むかが決まらず、Installation ID やインストール先 Owner ID を一つに定められないためである。

[Domain Model](domain.md) の概念は、GitHub API の応答の次のフィールドから得ます。

| Domain Model の概念 | 応答 | フィールド | 補足 |
|---|---|---|---|
| Installation ID | Installation | `id` | |
| インストール先 Owner ID | Installation | `account.id` | 許可オーナーの Owner ID との照合は認可が行う |
| 停止状態 | Installation | `suspended_at` | `null` なら停止していない。時刻なら停止している。キーの欠落と、`null` でも時刻でもない値は、停止状態を読み取れない応答として `installation_unavailable` にする |
| 対象の選び方 | 発行応答 | `repository_selection` | `selected` が選択したリポジトリに限る、`all` が全リポジトリ。文字列でなければ読み取れない。ほかの文字列も読み取り、照合が `selected` 以外として拒否する |
| Installation Access Token | 発行応答 | `token` | 空でない文字列だけを読み取る。空文字列は失効 API の認証に使えないため、読み取れないものとする |
| 実効権限 | 発行応答 | `permissions` | [権限名と水準の文字種](request-response.md#権限名と水準の文字種)に合わない、空、またはオブジェクトでない値は読み取れない |
| 実効対象の Repository ID | 発行応答 | `repositories[].id` | |
| 実効対象の所有オーナーの Owner ID | 発行応答 | `repositories[].owner.id` | |
| 実効対象の完全名 | 発行応答 | `repositories[].full_name` | 要求の完全名と照合する |
| 有効期限 | 発行応答 | `expires_at` | RFC 3339 形式。時刻として読めなければ読み取れない |
| 読めるファイルのパス | 発行応答 | `single_file_paths` | ポリシー読み取りトークンの発行応答だけで読む。文字列の配列でなければ読み取れない（`null` の要素を含む配列も読み取れない）。利用者に返すトークンの発行応答からは読まない。照合は、要素がちょうど 1 つで、リポジトリポリシーのパスとバイト列として一致することを求める（[Domain Model](domain.md) の INV-019）。`single_file` と `has_multiple_single_files` は読まない |

実効対象の集合は、`repositories` が配列で、どの要素も `null` でなく、`id` と `owner.id` が整数で、`full_name` が完全名の形式であるときだけ読み取ります。

許可オーナーの種別は応答から読まず、固定設定の値を使います。
値は `Organization` か `User` で、Domain Model の「ユーザーアカウント」は `User` を指します。

読めるファイルのパスに `single_file_paths` を使うのは、パスの集合を表すキーだからです。
パスに `README.md` を指定した記録では、発行応答に `single_file`（文字列）、`has_multiple_single_files`、`single_file_paths`（配列）が現れました（[GitHub App Constraints](../external/github/app.md) の GH-APP-SINGLE-FILE-RESPONSE-OBSERVED、GH-APP-ISSUANCE-RESPONSE-SCHEMA）。
`single_file` は一つのパスしか表せず、GitHub App に複数のパスを指定したときに、ほかのパスを読めることを見落とし得ます。
パスを一つだけにした Installation では、この照合を通ってリポジトリポリシーを読めたため、値はそのパス一つの配列だったと推論できます（同 GH-APP-SINGLE-FILE-RESPONSE-PATHS）。
値が予想と違っても、照合はトークンを返さずに照合失敗で終わります。
大文字と小文字を区別して比べるのは、大文字にしたパスの取得が `403` だったためです（同 GH-APP-SINGLE-FILE-OTHER-PATHS-OBSERVED）。

#### リポジトリポリシーの取得の応答の分類

リポジトリポリシーの取得は、`Accept` を `application/vnd.github+json` にして、応答を次のように分類します。
`raw` のメディアタイプを使わないのは、存在しない先を指すシンボリックリンクでリンク先の名前を本文として返し、ファイルの内容と見分けられないためです（[GitHub Single File Permission](../research/github/single-file.md#指定したパスに有効なファイルがない場合)）。

| 応答 | 分類 |
|---|---|
| `200`、オブジェクト、`type` が `file`、`size` が 65,536 以下、`encoding` が `base64`、`content` の改行を除いて復号した長さが `size` と一致 | 文書を取得できた。復号した文書を、リポジトリポリシーの読み取り結果にして認可に渡す。`size` が `0` の文書も渡し、文書が 1 件もない値として不正になる |
| `200`、オブジェクト、`type` が `file`、`size` が 65,536 を超える | 大きすぎる。`content` を復号しない。1 MB を超えて `encoding` が `none` の応答も含む |
| `200`、配列（空の配列を含む） | ファイルでない（ディレクトリ） |
| `200`、オブジェクト、`type` が `file` 以外の文字列 | ファイルでない（存在しない先を指すシンボリックリンクの `symlink` などの、ファイル以外を表す値） |
| `404` | リポジトリポリシーがない |
| 通信の失敗、タイムアウト、5xx、レート制限による 403 / 429 | 一時的な障害（`github_api_unavailable`）。レート制限の判定は[GitHub API の失敗の分類](request-response.md#github-api-の失敗の分類)と同じ |
| ほかのすべての応答 | 内部障害（`internal_error`）。`200` 以外の 2xx、`3xx`、`401`、レート制限でない `403`、ほかの 4xx、形が想定と異なる `200`（JSON のオブジェクトか配列として解釈できない、同じ名前の重複がある、`type` が文字列でない、`type` が `file` で `size` が 0 以上の整数でない（小数と指数の表記を含む）、`size` が上限以下で `encoding` が `base64` でない、`content` を復号できないか長さが `size` と合わない）、応答サイズの上限を超えた応答を含む |

`404` をリポジトリポリシーがないと読むのは、照合済みのポリシー読み取りトークンで、その実効対象のリポジトリの、Single file のパスと照合したパスを読んだ場合だけです。
観測では、`404` が返ったのは、指定したパスにファイルがない場合と、トークンの対象でないリポジトリを読んだ場合で、トークンの対象のリポジトリで指定していないパスは、ファイルの有無にかかわらず `403` でした（[GitHub App Constraints](../external/github/app.md) の GH-APP-SINGLE-FILE-PATH-STATE-OBSERVED、GH-APP-SINGLE-FILE-OTHER-PATHS-OBSERVED）。
トークンの対象であることとパスの一致は照合が確かめているため、残る `404` はファイルがないことを示します。
照合を通らないトークンでは取得しないため、パスの食い違いや対象の取り違えを、リポジトリポリシーがないことと読み違えません。

ファイルの有無を示さない拒否（`401` とレート制限でない `403`）を内部障害にするのは、照合を通ったトークンで照合したパスを読めないことが、GitHub の振る舞いが観測と異なることを示すためです。
利用者の要求にもリポジトリの内容にも起因しないため、リポジトリの側が直す認可拒否にせず、再実行で解消する見込みもないため、一時的な障害にもしません（[Domain Model](domain.md) の Failure Kinds）。
応答の `X-Accepted-GitHub-Permissions` は、Single file で読めた応答でも `contents=read` を示したため（同 GH-APP-SINGLE-FILE-READ-OBSERVED）、分類に使いません。

リポジトリ名が `.` か `..` の対象は、要求を送らずに内部障害にします。
この名前は形式検証を通りますが（[名前の文字種と比較規則](request-response.md#名前の文字種と比較規則)）、パスの区画に置くとドットセグメントとして取り除かれ得て、固定のパスと異なるエンドポイントにポリシー読み取りトークンを送るためです。
照合を通った実効対象がこの名前を持つことは、GitHub がこの名前のリポジトリを作れる場合に限られ、利用者の要求で直せる拒否ではありません。

リンク先がファイルのシンボリックリンクは、GitHub が通常のファイルと同じ形で返すため、文書を取得できたものとして読みます（[Security Design](security.md#37-repository-policies)）。
コミットのない空のリポジトリの応答は観測していません。
どの形で返っても上の表で分類します。
空のリポジトリには固定のパスのファイルもないため、`404` ならリポジトリポリシーがない場合と同じ判定になります。

#### レート制限

リポジトリポリシーを適用するデプロイでは、対象 N 件の要求は、ポリシー読み取りトークンで N 回の取得と 1 回の失効を呼び、Installation のプライマリのレート制限（1 時間に最小 5,000 回）を N + 1 消費します。
観測では、どちらの応答も `x-ratelimit-resource` が `core` で、取得 1 回ごとに使用数が 1 増えました（[GitHub App Constraints](../external/github/app.md) の GH-APP-RATE-LIMIT-TOKEN-HEADERS-OBSERVED）。
利用者に返すトークンも、Docker Action のジョブの終了時の失効で 1 消費し、ワークフローがそのトークンで呼ぶ API も同じ制限に数えられます。
GitHub App JWT による Installation の取得と 2 回の発行がどのレート制限に数えられるかは、資料に記述がありません（同 GH-APP-RATE-LIMIT-APP-JWT）。
対象の件数の上限の 10 件では、GATES と Docker Action だけで 1 回の要求が 12 を消費し、1 時間に約 400 回の要求で 5,000 回に達し得ます。
リポジトリポリシーを適用しないデプロイでは、GATES と Docker Action の消費は、成功したときのジョブの終了時の失効か、照合失敗のときの GATES の失効で、1 回の要求につき最大 1 です。

### 4.4 Call Time Budget

外部の呼び出しで待つ時間には、呼び出しごとに上限を設けます。
上限に達した呼び出しは、失効を除き、タイムアウトとして一時的な障害に分類します。

| 呼び出し | タイムアウト |
|---|---|
| Discovery と JWKS の取得 | 取得ごとに 5 秒、1 回の認証で最大 2 つ取得するため最大 10 秒 |
| KMS の署名 | 5 秒 |
| Installation の取得 | 5 秒 |
| ポリシー読み取りトークンの発行（適用時） | 10 秒 |
| リポジトリポリシーの取得（適用時） | 取得ごとに 5 秒、すべての対象の取得の合計で 15 秒 |
| ポリシー読み取りトークンの失効（適用時） | 5 秒 |
| トークンの発行 | 10 秒 |
| トークンの失効 | 5 秒 |
| 合計 | リポジトリポリシーを適用しないデプロイで 35 秒、適用するデプロイで 65 秒 |

5 秒は、遅延の実測から導いた値ではなく、無限には待てないために置いた初期値です。
短すぎると一時的な障害が増えて利用者に再実行を促しますが、トークンを誤って返すことはありません。
発行だけを 10 秒にするのは、短すぎることの代償がほかの呼び出しより大きいためです。
GitHub 側でトークンを発行した後にタイムアウトすると、トークン文字列を取得できず失効も試みられないまま、有効なトークンが GitHub 側に残ります（[GitHub App Constraints](../external/github/app.md) の GH-APP-REVOKE-TOKEN-REQUIRED、GH-APP-REVOKE-LOST-RESPONSE）。
対象 500 件の発行応答が数 MB になり得ることも、ほかの呼び出しより長く待つ理由です。
ポリシー読み取りトークンの発行も、同じ理由で 10 秒にします。

リポジトリポリシーの取得の合計は、最初の取得を始めた時点から数えます。
各取得のタイムアウトは、5 秒と合計の残りの短いほうです。
合計を使い切ったら、残りの対象を取得せず、タイムアウトとして一時的な障害にします。
取得ごとの 5 秒だけでは、10 件の取得が最大 50 秒になります。
それに合わせて関数のタイムアウトを延ばすと、遅い GitHub API にその分長く待たされます。
15 秒は、通常 3 秒前後の 10 件の取得（[対象の件数の上限](request-response.md#対象の件数の上限)）が、何件か遅くなっても収まるように置いた初期値です。

GATES はどの呼び出しも再試行せず、一時的な障害を呼び出し元の再実行に任せます。
AWS SDK が既定で行う KMS の呼び出しの再試行も止めます。
再試行を残すと、1 回の呼び出しの待ち時間がタイムアウトの数倍に試行の間の待ちを足した値になり、合計を見積もれなくなるためです。

外部の呼び出しはどれも、HTTP の要求ごとに接続を張り、その要求が終われば閉じます。
Lambda は使われていない接続を時間とともに取り除き、取り除かれた接続を次の Invoke が使い回すと接続の失敗になります（[Code best practices for Go Lambda Event Functions](https://docs.aws.amazon.com/lambda/latest/dg/golang-handler.html#go-best-practices)）。
この失敗は HTTP の要求が応答を受け取る前に起き、GATES は再試行しないため、一時的な障害として呼び出し元に返ります。
Go の HTTP クライアントが、使い回した接続の失敗で HTTP の要求を送り直すかは、その内部の条件で決まり、GATES の設計では保証できないため、`GET` の呼び出しも含めて接続を使い回しません。
接続を張る時間は、各呼び出しのタイムアウトに含めます。

Lambda の関数のタイムアウトは、合計より、外部の呼び出し以外の処理と応答を書く時間の分だけ長くし、Terraform で設定します。
値は、適用するデプロイの合計 65 秒に 10 秒を足した 75 秒とし、リポジトリポリシーを適用するかしないかで変えません。
適用するかどうかで関数のタイムアウトまで変えると、リポジトリポリシーの適用が AWS のリソースの設定にも及び、Terraform の条件分岐とその試験が要るためです。
適用しないデプロイでは、外部の呼び出しの待ち時間の上限が 35 秒のまま変わらないため、長くした関数のタイムアウトまで待つことはありません。
関数がタイムアウトすると Handler は応答を書けず、トークン文字列を取得した後なら失効も試みられません（[Domain Model](domain.md#lifecycle-of-an-issuance) の中断）。
要求の ctx の期限は関数のタイムアウトと同じため、期限切れを一時的な障害に分類した監査記録を書いた直後に打ち切られることがあります。
このとき呼び出し元が受け取るのは `Sandbox.Timedout` の `FunctionError` で、監査記録の `result` の失敗の種別は呼び出し元に届いていません（[AWS Fault Injection](../research/aws/fault-injection.md)）。

GitHub App JWT を作ってから発行の応答を受け取るまでは、署名、Installation の取得、発行のタイムアウトの合計で最大 20 秒です。
リポジトリポリシーを適用するデプロイでは、ポリシー読み取りトークンの発行、取得、その失効の 30 秒が加わり、最大 50 秒です。
どちらも GitHub App JWT の `exp`（[§4.2](#42-github-app-jwt) の 5 分）より短いため、同じ GitHub App JWT を手順 4、手順 6、手順 8 に使えます。

失効は、要求の ctx の中断と期限を引き継がない ctx で行い、発行の呼び出しの ctx からも作りません。
要求が中断された後も、発行がタイムアウトの直前に応答を返した後も、照合に失敗したトークンの失効を試みるためです。
ポリシー読み取りトークンの失効も同じ ctx の規則とタイムアウトの規則に従い、取得の合計を使い切った後や、要求の ctx が中断された後にも試みます。
失効のタイムアウトは、5 秒と、関数の残り時間から応答を書くための 1 秒を除いた時間の短いほうとします。
関数の残り時間を超えて待つと、失効を待つ間に関数がタイムアウトし、照合失敗の応答を書けなくなるためです。
Lambda Handler は、要求の ctx を別の期限で包まずに、App セッションの作成と各操作に渡します。
包むと、失効のタイムアウトが、関数の残り時間ではなく包んだ期限から決まるためです。
残り時間が 1 秒以下でも失効は試み、すぐにタイムアウトした失効は失敗として監査記録に残します。
試みなかったことにすると、照合に失敗してトークン文字列を取得できたのに失効を試みない経路が、中断のほかにできるためです（[Domain Model](domain.md) の INV-014 の発行処理の不変条件）。

## 5. Failure Handling

コンポーネントが panic するのは、構築関数を経ていないゼロ値が、その値を前提にする処理に渡った場合と、App セッションを作る部品の構築関数が nil の依存を受け取った場合だけです。
Go の型はゼロ値の生成も nil の interface と関数も禁じられないため、どちらも呼び出し側の誤りとして処理を止めます。
依存の欠けは組み立ての誤りで、構築関数で止めれば、最初の要求まで持ち越さずに Lambda の初期化で止まります。
外部入力と外部呼び出しの失敗は、panic にせずエラーで返します。

Handler は処理中の panic を回復し、`internal_error` の失敗応答として `request_id` とともに返します。
panic の値は、応答にも監査記録にも運用者向けのログにも書きません。
回復した panic は、運用者向けのログに相関 ID とスタックトレースを ERROR で記録します。
このログの行は、`msg` を `panic recovered` とし、相関 ID を `request_id`、スタックトレースを `stack` のキーに書きます。
監査記録の `msg` と同じく、運用者が監視でこの行を見分ける印になるためです。

一時的な障害のエラーコードは失敗した依存先ごとに分かれるため、外部の依存を呼ぶコンポーネントは、失敗の種別を依存先が分かる形で返します。
App セッションも、KMS Signer と GitHub Client の失敗を、依存先が分かる種別のまま返します。
Lambda Handler は、その種別をエラーコードに写します。
部品が返したエラーがどの失敗の種別にも当たらなければ、Lambda Handler は `internal_error` に写します。
写像の漏れを、再実行を促すなどの利用者への誤った案内にしないためです。
部品が返したエラーが複数の失敗の種別に当たる場合も、Lambda Handler は種別の間に優先順位を置かず、`internal_error` に写します。
[Domain Model](domain.md#failure-kinds) では操作が返して発行処理を終わらせる失敗は一つの種別に属するため、複数に当たるのは操作が種別を定め損ねた場合です。
優先順位を置くと、操作が定めていない種別が、写像の順序によって応答と監査記録に残ります。

Payload の形式検証、OIDC Verifier、認可（保護対象の一覧とリポジトリポリシーの判定を含む）、KMS Signer、GitHub Client は、失敗を [Domain Model](domain.md#failure-kinds) の失敗の値で返します。
GitHub Client の失効の失敗は失敗の種別ではないため、失敗の値にせず、拒否の理由に添える失効の失敗の理由だけを返します。
App セッションは、KMS Signer が返した失敗の値を包まずに返し、GitHub Client の失敗の値には失敗した段階の名前を、照合失敗とポリシー読み取りトークンの段階の失敗の値には失効の失敗の理由を、失敗の値の操作で足して返します（[§5.1](#51-応答とエラー文言に出す情報)）。
GitHub Client が失敗の値だけを返すことは App セッションの前提で、失敗の値でないエラーを受け取ると、段階の名前を足せないため panic で止めます。
照合失敗は、失敗の値に、利用者に返すトークンの失効の結果を添えて返します。
Lambda Handler は、認可と App セッションが返した失敗を包まずに扱い、失敗の値の種別と依存先からエラーコードを決めます。
失敗の値を持たない失敗はどの種別にも当たらない失敗として、複数の失敗の値を持つ失敗は複数の種別に当たる失敗として、`internal_error` に写します。
監査記録の拒否の理由には、失敗の値の表記だけを書き、失敗の値を包んだ部品の文言と、失敗の値でないエラーの文言を書きません。
拒否の理由に入れてよい値を型で限っているのが失敗の値だけで、ほかの文言にはその限定が及ばないためです。
複数の失敗の値を持つ失敗は、衝突した種別を監査記録から調べられるよう、それぞれの表記を改行で区切って書きます。
失敗の値を持たない失敗は、固定の文言 `error without a failure value` を書きます。
写像の漏れは、この文言と `request_id` から見つけ、部品が失敗の値を返していない箇所をコードで調べます。

認可は、次の拒否を、認可拒否ではなく内部障害で返します。
リポジトリポリシーの適用の設定に合わない許可の確定を呼んだ場合、リポジトリポリシーの状態の件数が要求の対象の件数と合わない場合、認可の固定設定のゼロ値か、Caller か発行要求がゼロ値の認証済みの発行要求を渡した場合、リポジトリポリシーの状態のゼロ値で拒否した場合です。
どれも利用者の要求ではなく、認可を呼ぶ部品の誤りで起き、認可拒否にすると、監査記録では利用者の要求が許可外だったように見えるためです。
これらのゼロ値は panic にせず拒否の失敗で返します。
認可の固定設定と認証済みの発行要求のゼロ値は、どの認可条件よりも先に判定します。
ゼロ値の許可オーナーとゼロ値の Caller は、どちらも Owner ID がゼロ値で一致するため、認可条件の判定に進めると、照合先のない値で条件を満たし得るためです。
リポジトリポリシーの状態のゼロ値は、認可条件を判定する順序を変えずに判定します。
そのため、先に判定する認可条件を満たさない要求は、状態がゼロ値でも認可拒否で終わります。

### 5.1 応答とエラー文言に出す情報

外部エラーをそのまま応答へ転記しません。認証情報を含む詳細を公開せず、相関 ID によってログと突き合わせます。Lambda の処理結果は `ok` で示し、Invoke 自体の結果と区別します。

認可拒否と、Installation が発行に使えないことによる拒否のエラー文言には、満たさなかった条件を書き、Caller、署名検証済みの Claims Set、要求、許可オーナー、保護対象の一覧、Installation の値を含めません。
文言は監査記録のためのもので、エラー応答には出しません。
拒否の理由を応答に出すと、許可オーナーの Owner ID やオーナー名を、許可されない呼び出し元が探れるためです。
値を含めないのは、Caller、署名検証済みの Claims Set、要求は監査記録が別の項目として持つため文言に重ねる必要がなく、文言が誤って応答に混ざっても許可オーナーと保護対象の一覧を明かさないためです。

保護対象に関わる拒否も、応答はほかの認可拒否と照合失敗と同じく、エラーコードごとの固定の `message` にし、要求した対象が保護対象であること、許可 Caller、権限の上限を応答に出しません。
出すと、許可されない呼び出し元が、どのリポジトリが保護対象か、どのリポジトリが許可 Caller かを探り、許可 Caller を経由した到達（[Security Design](security.md#36-protected-repositories)）の標的を選べるためです。
エラー文言は、どの要求の対象か、一覧のどの保護対象かを、要求の対象の位置と一覧の要素の位置で示し、保護対象の Repository ID と名前、Claim の条件の名前と値、権限の上限、`repository_id` と `repository` のほかのどの Claim が一致しなかったかを含めません。
許可 Caller の位置を示すのは、`repository_id` だけか `repository` だけが一致する拒否に限ります（[§6](#6-audit-record)）。
Installation は許可オーナー名から取得するため、その Installation ID と `account.id` は、許可オーナー名をいま持つアカウントを示します。
`account.id` が許可オーナーの Owner ID と一致しない場合も同じであり、許可オーナーの値と同じに伏せます。

リポジトリポリシーに関わる拒否も、応答はエラーコードごとの固定の `message` にし、どの対象のリポジトリポリシーで拒否したかと、その理由を応答に出しません。
出すと、許可されない呼び出し元が、どの対象にリポジトリポリシーがあり、どの対象が自分を許していないかを探れるためです（[Security Design](security.md#37-repository-policies)）。
どの対象で拒否されたかを知りたい利用者は、対象を 1 件ずつ要求して見分けます。
エラー文言は、どの対象かを要求の対象の位置で示し、リポジトリポリシーの値（Claim の条件の名前と値、権限の上限）、文書の内容、YAML のライブラリのエラー文言、文書の中の誤りの位置、どの許可 Caller に当たったか、どの Claim が一致しなかったかを含めません。
文書の中の位置を示さないのは、文書を直すのは監査記録を読めないリポジトリの側で、その側はファイルを読んで誤りや、要求が当たる許可 Caller を探せるためです。
位置を書く経路がなければ、解析の誤りの文言から文書の断片が監査記録に混ざる経路もありません。

GitHub API の呼び出しの失敗のエラー文言には、応答のステータスを書き、応答本文、GitHub App JWT、Installation Access Token、ポリシー読み取りトークンを含めません。

照合失敗のエラー文言にも満たさなかった条件を書き、トークン、実効対象の完全名、Repository ID と Owner ID の値を含めません。
実効対象は要求の対象か Installation の対象のリポジトリを指すため、要求と Installation の値と同じに伏せます。
失効を試みて失敗した場合は、照合失敗のエラー文言に失効の失敗の理由（失効の応答のステータスと GitHub の request ID、または通信の失敗）を添えます。
ポリシー読み取りトークンの発行から取得までの段階が失敗で終わり、ポリシー読み取りトークンの失効を試みて失敗した場合も、その段階の失敗の文言に同じ形で失効の失敗の理由を添えます。

GitHub API の呼び出しの失敗と照合失敗のエラー文言には、GitHub の request ID を含めます。
失敗の原因を GitHub 側の記録と突き合わせて調べる手がかりになるためです。
GitHub の request ID は、成功応答と失敗応答の相関 ID とは別の値で、資格情報でも、Caller、要求、許可オーナー、Installation の値でもありません。

App セッションは、GitHub API の呼び出しの失敗の文言に、失敗した段階の名前（Installation の解決、ポリシー読み取りトークンの発行、リポジトリポリシーの取得、発行）を前置します。
Installation の取得と発行 API の呼び出しの失敗は、同じ種別になり得て文言の形も同じため、段階の名前がないと監査記録から失敗した呼び出しを見分けられないからです。
ポリシー読み取りトークンの照合失敗の文言にも、ポリシー読み取りトークンの発行の段階の名前を前置します。
利用者に返すトークンの照合失敗と同じ `issuance_verification_failed` になり、どちらのトークンの照合かを見分けるためです。
リポジトリポリシーの取得の失敗の文言には、対象の位置を添えます。
KMS の署名、ポリシー読み取り許可の確定、Grant の失敗には前置しません。
署名の失敗は KMS Signer の文言で、ポリシー読み取り許可の確定と Grant の失敗は満たさなかった条件で、それぞれ段階が分かるためです。

## 6. Audit Record

監査記録の項目と記録する条件は [Domain Model](domain.md#audit-record) を、記録する値と記録しない値は [Security Design](security.md#5-failure-audit-and-security-risks) を正本とします。
本節は、監査記録の出力の形とキー名を定めます。

監査記録は、JSON のオブジェクトを標準出力に 1 行ずつ書き、CloudWatch Logs に送ります。
文字列の値の改行と `"` はエスケープするため、ワークフロー起動属性に改行が入っても 1 行に収まります。
1 回の発行処理につき 1 行を、応答を返す直前に出力します。
途中の手順で出力すると、1 回の発行処理に複数の記録が残るためです。

監査記録の行は、`msg` が `audit record` で、`level` が `INFO` です。
ほかのログ（除外した JWK、初期化の失敗、回復した panic）は別の `msg` を持ち、監査記録のキーを持ちません。
ログの種類を表すキーを別に設けないのは、`msg` と同じ事実を二か所に書くと、二つの印が食い違い得るためです。
結果によらず `INFO` にするのは、拒否は通常の運用で起きる記録であり、監視は `result` の値で行うためです。
時刻はログの共通のキー `time`（RFC 3339）をそのまま監査記録の時刻とし、独自のキーを持ちません。
記録は結果が確定した直後に 1 回書くため、書いた時刻が結果の時刻だからです。

| Domain Model の項目 | キー | 値 |
|---|---|---|
| 相関 ID | `request_id` | 文字列。成功応答と失敗応答の `request_id` と同じ値 |
| 結果 | `result` | 成功なら `success`、失敗ならエラーコード |
| 拒否の理由 | `reason` | [§5](#5-failure-handling) が定める文言。panic を回復した場合は固定の文言で、panic の値を含めない |
| Caller の Owner ID と Repository ID、ワークフロー実行 ID と試行番号 | `caller.owner_id`、`caller.repository_id`、`caller.run_id`、`caller.run_attempt` | 整数 |
| ワークフロー起動属性 | `caller.actor`、`caller.actor_id`、`caller.event_name`、`caller.ref`、`caller.sha`、`caller.workflow_ref`、`caller.job_workflow_ref`、`caller.environment` | 文字列。GATES 用 OIDC JWT の同名の Claim の値をそのまま写す |
| 要求対象 | `request.repositories` | 完全名の文字列の配列。要求の表記と並びのまま |
| 要求権限 | `request.permissions` | 権限名をキー、水準を値とするオブジェクト |
| 取得した Installation の Installation ID とインストール先 Owner ID | `installation.id`、`installation.owner_id` | 整数 |
| 失効の結果 | `revocation` | `not_attempted`、`succeeded`、`failed` のどれか |
| ポリシー読み取りトークンの失効の結果 | `policy_read_revocation` | `not_attempted`、`succeeded`、`failed` のどれか |
| 署名検証済みの Claims Set | `claims_set` | JSON オブジェクト。署名を検証した Payload を JSON として再符号化した値 |

`caller`、`request`、`installation` は JSON のオブジェクトです。
`claims_set` は `caller` の中に置きません。
`caller` は認証に成功した後だけ記録し、`claims_set` は署名検証の後の認証失敗でも記録するためです。
`claims_set` の値の再符号化では RFC 7493 の条件（UTF-8 と名前の一意性）を確かめ直し、文字列のエスケープを書き直し、数値の表記は変えません。
制御文字と U+2028、U+2029 はエスケープされ、Payload の元の表記によらず、ワークフロー起動属性の文字列と同じく 1 行に収まります。
数値の表記を変えないのは、未知の Claim の大きな整数を浮動小数点数に丸めると、調査に使う値が変わるためです。
入れ子にするのは、Domain Model の概念の単位でキーがそろい、記録する条件もその単位で決まるためです。
`time`、`level`、`msg` はほかのログと共通のキーで、監査記録の項目には使いません。

記録する条件を満たさなかった項目は、キーごと出しません。
`null` や空文字列を値として書かないのは、条件を満たさなかったことと、値が空だったことを見分けるためです。
ワークフロー起動属性は、欠落した属性のキーを出しません。

`policy_read_revocation` は、ポリシー読み取りトークンの発行 API を呼んだ発行処理にだけ出します。
リポジトリポリシーを適用しないデプロイの監査記録には現れません。
キーの名前を `revocation` と分けて `policy_read_` を前置するのは、一つの記録が両方を持ち得て、`revocation` が利用者に返すトークンの失効を指すことを変えないためです。
Lambda Handler が panic を回復した記録には出しません。
panic で終わった発行処理では、どの段階で止まったかによって失効の結果を受け取っているかが変わり、値が確定していないためです。

ポリシー読み取りトークンの照合失敗で終わった記録では、`revocation` は `not_attempted` です（[Domain Model](domain.md#audit-record)）。
どちらのトークンの照合失敗かは、`reason` の段階の名前で見分けます。

リポジトリポリシーを読んだリポジトリの Repository ID は記録しません。
監査記録は利用者に返すトークンの実効対象の Repository ID も持たず、対象を要求対象の完全名で示します。
読んだリポジトリの ID だけを加えても、記録の中に比べる相手がありません。
読んだリポジトリと実効対象の ID の不一致は、照合失敗の `reason` が示します。

許可 Caller の `repository` の条件と照合した値は、`caller` ではなく `claims_set` の `repository` の Claim で調べます。
`caller` はリポジトリの名前を持たず、`sub` の名前部分は `repository` の Claim と一致するとは限らないためです。

保護対象の一覧とリポジトリポリシーの許可 Caller による認可拒否は、同じ区分と優先の順で理由を示します（[Domain Model](domain.md#protected-repositories) の許可 Caller の判定結果）。
一つの保護対象か一つのリポジトリポリシーの許可 Caller の集合について、次のうち最初に当たる区分を理由にします。
Claim の一致は、署名検証済みの Claims Set と許可 Caller の Claim の条件の組の一致です（[Domain Model](domain.md) の RULE-017）。

1. **許可 Caller がない**：`policy` が空である
2. **権限の上限に含まれない**：Claim の条件のすべての組が一致する許可 Caller があり、要求の Permission Entry のどれかが、それらの許可 Caller の権限の上限の和に水準の包含で含まれない
3. **ほかの条件を満たさない**：`repository_id` と `repository` の両方の組が一致する許可 Caller はあるが、Claim の条件のすべての組が一致する許可 Caller はない
4. **`repository_id` だけが一致する**：`repository_id` の組が一致し、`repository` の組が一致しない許可 Caller がある。許可 Caller のリポジトリの改名か、許可オーナーの名前の変更を示し得る
5. **`repository` だけが一致する**：`repository` の組が一致し、`repository_id` の組が一致しない許可 Caller がある。許可 Caller のリポジトリの削除と同じ名前での作り直しを示し得る
6. **どちらも一致しない**：上のどれにも当たらない

区分を分けるのは、直す箇所が異なるためです。
権限の上限に含まれない拒否では要求の権限か `permissions` を、ほかの条件を満たさない拒否では呼び出したワークフローか `ref` などの条件を、片方だけが一致する拒否では GitHub 上のリポジトリの変化に合わせて `repository_id` か `repository` を直します。
優先の順は、Caller と同じリポジトリを指す見込みの高い許可 Caller の区分から並べます。
両方の組が一致する許可 Caller は、片方だけが一致する許可 Caller より Caller に近く、`repository_id` だけが一致する許可 Caller と `repository` だけが一致する許可 Caller の両方があれば、`repository_id` だけが一致する区分にします。
同一性は Repository ID で判断し、ID が一致する許可 Caller のほうが Caller と同じリポジトリを指すためです。

保護対象の一覧の拒否の文言は、`repository_id` だけが一致する区分と `repository` だけが一致する区分に限り、該当する許可 Caller のうち最初のものの位置を `policy[k]` で示します。
運用者は、その許可 Caller の `repository_id` か `repository` を直せばよいためです。
権限の上限に含まれない区分とほかの条件を満たさない区分では、位置を示しません。
どちらも複数の許可 Caller が関わり得て、直す箇所を一つの位置に決められないためです。
リポジトリポリシーの拒否の文言は、どの区分でも許可 Caller の位置を示しません（[§5.1](#51-応答とエラー文言に出す情報)）。

保護対象に関わる拒否は、監査記録のキーを増やさず、`reason` の文言で見分けます。
文言は[応答とエラー文言に出す情報](#51-応答とエラー文言に出す情報)に従います。
見分ける事項は次のとおりです。

- **保護対象による認可拒否と、ほかの認可拒否**：保護対象の条件は [Security Design](security.md#31-authorization-rule) の条件 4 で、条件 1 から 3 を満たした要求だけが判定に進む（[§3](#3-processing-flow) の手順 3）。`reason` は最初に満たさなかった条件を示す
- **保護対象による認可拒否の理由**：上の許可 Caller の区分のどれか。要求の対象の位置と、一覧の保護対象の位置を添える
- **保護対象との食い違いによる照合失敗と、ほかの照合失敗**：食い違いの照合失敗は、実効対象のリポジトリ名だけが保護対象の名前に一致する場合（保護対象の削除と作り直し、一覧の ID の誤記）と、Repository ID だけが保護対象の ID に一致する場合（保護対象の改名、一覧の名前の誤記）を、別の文言にする。ポリシー読み取りトークンの照合失敗も同じに見分ける

リポジトリポリシーに関わる記録も、キーを増やさず、`reason` の文言で見分けます。
見分ける事項は次のとおりです。

- **対象の件数の上限による認可拒否**：事前認可で、条件 1 から 4 を満たした要求だけが判定に進む（[§3](#3-processing-flow) の手順 3）
- **リポジトリポリシーによる認可拒否と、ほかの認可拒否**：リポジトリポリシーの条件は [Security Design](security.md#31-authorization-rule) の条件 5 で、条件 1 から 4 と Installation の有効性を満たした要求だけが判定に進む（[§3](#3-processing-flow) の手順 7）。拒否した対象を、要求の対象の位置で示す。条件を満たさない対象が複数あれば、要求の対象の順で最初の対象を示す
- **リポジトリポリシーによる認可拒否の理由**：有効なリポジトリポリシーがない区分（リポジトリポリシーがない（`404`）、ファイルでない、大きすぎる、書式か内容が不正）を、上の許可 Caller の区分より先に判定する。有効なリポジトリポリシーがない区分は、直すのはどれもリポジトリの側だが、ファイルを置き忘れたのか、置き方か中身を誤ったのかで、直す箇所が異なる
- **リポジトリポリシーを読んだリポジトリとの不一致による照合失敗と、ほかの照合失敗**：利用者に返すトークンの実効対象の Repository ID が、同じ完全名でリポジトリポリシーを読んだリポジトリの ID と一致しない場合を、別の文言にする。対象の作り直しか名前の競合を示し、繰り返し起きるかを監視する手がかりになる
- **失敗した段階**：ポリシー読み取りトークンの発行と照合、リポジトリポリシーの取得（対象の位置を添える）の失敗は、段階の名前で見分ける（[応答とエラー文言に出す情報](#51-応答とエラー文言に出す情報)）

## 7. References

- [AWS — Lambda execution environment lifecycle](https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtime-environment.html)
- [AWS — Lambda context object in Go](https://docs.aws.amazon.com/lambda/latest/dg/golang-context.html)
- [AWS — Code best practices for Go Lambda Event Functions](https://docs.aws.amazon.com/lambda/latest/dg/golang-handler.html#go-best-practices)
- [AWS — AWS SDK for Go v2](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/)
- [AWS — KMS Sign](https://docs.aws.amazon.com/kms/latest/APIReference/API_Sign.html)
- [GitHub App Constraints](../external/github/app.md)
- [OIDC JWT Claims](oidc-jwt-claims.md)
- [OIDC JWT Signature](oidc-jwt-signature.md)
- [RFC 7515 JSON Web Signature](../external/standards/rfc7515.md)
- [RFC 7519 JSON Web Token](../external/standards/rfc7519.md)
- [OpenID Foundation — OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
- [IETF — RFC 7519 JSON Web Token](https://www.rfc-editor.org/rfc/rfc7519)
- [Request and Response](request-response.md)
- [YAML Formats](yaml-formats.md)

## Appendix: Impact of Future Scope

[Scope](../spec/scope.md) が将来取り込むことを想定する機能を導入する場合、本ドキュメントには次の影響が及びます。

- **チームに応じた認可**：チームに応じて制御するなら、手順 3、手順 5、手順 7 の許可 Caller の照合の入力に、署名検証済みの Claims Set のほかに、GATES が持たない User と Team の情報が加わる
- **Organization permissions、Account permissions、Enterprise permissions の発行**：手順 3 の権限の確認が変わる
- **OIDC JWT の再利用の検出とレート制限**：処理フローに要求の履歴を照会して記録する手順が加わる
