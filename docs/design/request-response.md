# Request and Response

Lambda の Invoke の入出力の契約を定めます。
概念の定義は [Domain Model](domain.md) を正本とします。

## 1. Invocation

Lambda は AWS IAM により認証・認可された同期 Invoke を受け付けます。Invoke の Payload に含まれる GATES 用 OIDC JWT の署名と Claim を検証し、要求を処理します。

| 項目 | 契約 |
|---|---|
| Transport | AWS Lambda Invoke API、`InvocationType=RequestResponse` |
| AWS Authentication | 呼び出し元が AWS 一時認証情報で SigV4 署名する |
| Caller Identity | GATES 用 Audience の GitHub OIDC JWT を JSON Payload に含める |
| Payload | JSON。GATES が設ける上限を 16 KiB とする。無効な型・未知フィールドは拒否 |
| Response | JSON。呼び出し元は Invoke の `FunctionError` と Lambda 応答の `ok` をそれぞれ確認 |

Lambda Invoke には HTTP の `Authorization` ヘッダーに相当するアプリケーション層のヘッダーがないため、GATES 用 OIDC JWT は `id_token` フィールドとして Payload に含めます。そのため Payload を丸ごとログに記録しません。

## 2. Request

### 2.1 Invoke Payload

```json
{
  "version": 1,
  "id_token": "<GATES_AUDIENCE_GITHUB_OIDC_JWT>",
  "repositories": ["example-org/repo-a", "example-org/repo-b"],
  "permissions": {"contents": "read", "pull_requests": "write"}
}
```

| フィールド | ルール |
|---|---|
| `version` | 必須、整数 `1` |
| `id_token` | 必須、GATES 用 Audience の JWT。Bearer 資格情報として慎重に扱う |
| `repositories` | 必須、重複のない 1 件以上 500 件以下の `owner/repo` の配列。上限は GitHub のトークン発行 API が一度に受け付ける件数に合わせる（[GitHub App Constraints](../external/github/app.md) の GH-APP-ISSUANCE-REPOSITORY-MAX）。GATES が設ける 16 KiB の Payload には最短の要素で 2,000 件以上が入るため、Payload サイズより先にこの上限に達する。リポジトリポリシーを適用するデプロイでは、認可が受け付ける件数を[対象の件数の上限](#対象の件数の上限)でさらに限る |
| `permissions` | 必須、権限名をキー、水準を値とする 1 組以上のオブジェクト。許可される組の条件は [Security Design](security.md#31-authorization-rule) に、入力不正と認可拒否の分け方は [Validation](#22-validation) に定める |

形式検証を通った Invoke Payload から、未検証の GATES 用 OIDC JWT と発行要求を分けて取り出します。

- 対象は同一オーナーに属し、GATES で利用する同一の GitHub App Installation に含まれる必要がある。
- Caller / オーナー / Installation ID と GitHub API Host を利用者から指定させない。
- 全リポジトリを対象にする項目（GitHub の `repository_selection`）を設けない。対象は `repositories` で明示したリポジトリだけである。`repository_selection` を含む Payload は、未知のフィールドとして入力不正になる。
- 複数対象のうち一つでも許可条件を満たさなければ全件を拒否し、部分成功も自動分割もしない。
- 各リポジトリに同じ Permissions を適用する。別の権限を必要とする場合は個別に要求する。
- GitHub App に付与された権限のすべてを対象にする項目を設けない。権限は `permissions` で明示した組だけである。

### 2.2 Validation

形式検証は、値を GATES が解釈できるかだけを判定します。
値が許可条件に合うかは、認証後に Authorization が判定します。
この順序の理由は [Security Design](security.md#31-authorization-rule) に記述します。

#### 入力不正と認可拒否の境界

各フィールドの値の形を、入力不正（`invalid_request`）と認可拒否（`authorization_denied`）に次のように分けます。
入力不正の形に当たらない要求だけが、Authorization の判定に進みます。

| フィールド | 入力不正にする形 | 認可拒否にする形 |
|---|---|---|
| `version` | 欠落、`null`、整数 `1` 以外（`1.0`、`"1"`、`2` を含む） | なし |
| `id_token` | 欠落、`null`、文字列以外、空文字列 | なし（JWT の検証失敗は `invalid_id_token`） |
| `repositories` | 欠落、`null`、配列以外、空配列、文字列以外の要素、[完全名の形式](#名前の文字種と比較規則)に合わない要素、大文字小文字を区別しない重複、500 件超 | オーナー名が許可オーナー名と異なる要素を含む。保護対象に当たる要素を含み、その保護対象に Claim の条件を満たす許可 Caller がない。リポジトリポリシーを適用するデプロイで、[対象の件数の上限](#対象の件数の上限)を超える。リポジトリポリシーを適用するデプロイで、有効なリポジトリポリシーがない要素か、そのリポジトリポリシーに Claim の条件を満たす許可 Caller がない要素を含む |
| `permissions` | 欠落、`null`、オブジェクト以外、空オブジェクト、文字列以外の値、[権限名と水準の文字種](#権限名と水準の文字種)に合わないキーまたは値（空文字列を含む） | 許可権限に含まれない組を一つでも含む（`members` のような Repository permissions でない権限名、列挙にない権限名、`metadata` の `write` や `contents` の `admin` のように、許可権限がその権限名に含めない水準）。許可権限に含まれても、発行上限に水準の包含で含まれない組を一つでも含む。保護対象に当たる要素を `repositories` に含む要求で、Claim の条件を満たす許可 Caller の権限の上限の和に水準の包含で含まれない組を一つでも含む。リポジトリポリシーを適用するデプロイで、いずれかの要素のリポジトリポリシーで Claim の条件を満たす許可 Caller の権限の上限の和に、水準の包含で含まれない組を一つでも含む |
| Payload 全体 | 16 KiB 超、JSON として不正、オブジェクト以外、未知のフィールド、重複したキー、不正な UTF-8、オブジェクトの後に続くデータ | なし |

JSON として不正な Payload は、Lambda の Invoke API が関数に渡す前に拒否するため、GATES の応答も監査記録も残りません。
GATES はそれでもこの形を入力不正として判定し、Invoke API の検査に依存しません。

空の Permissions を入力不正にするのは、`permissions` が必須であり、[Requirements](../spec/requirements.md) FR-AUTHZ-003 が欠落・未知値を広い既定値に読み替えないと定めているためです。
空の Map は、要求の欠落と同じく、要求した権限を読み取れない形として扱います。
一方で、許可権限の列挙にないキー（`members` など）は認可拒否にします。
列挙にない水準と同じく、形式は読み取れて値が許可外の要求であり、監査記録に残す対象だからです。

重複したキーを入力不正にするのは、`{"contents":"write","contents":"read"}` のような Payload の解釈が JSON の実装ごとに分かれるためです。
後の値を採る実装はこの Payload を `contents:read` として発行しますが、監査記録や別の処理が先の値を読むと、発行した内容と記録した内容が食い違います。

オーナー名の不一致を認可拒否にするのも、許可権限の列挙にないキーと同じく、形式は読み取れて値が許可外の要求だからです。
形式検証は、`owner/repo` をオーナー名とリポジトリ名に分割できるかまでを見ます。

500 件を超える要求を入力不正にするのは、GitHub API に渡すと、その応答が `422` なら `github_issuance_rejected` に分類され、利用者が直せる件数の超過が、原因を特定できない発行拒否として記録され得るためです。
形式検証で止めれば、KMS と GitHub API を呼ばずに済みます。

#### 対象の件数の上限

リポジトリポリシーを適用するデプロイでは、1 回の要求の対象を 10 件までとし、11 件以上の要求を認可拒否にします。
リポジトリポリシーの取得は、対象ごとに GitHub API を 1 回呼び、接続を使い回さずに直列に行うため（Lambda Design の [GitHub Client](lambda.md#43-github-client)、[Call Time Budget](lambda.md#44-call-time-budget)）、時間も Installation のレート制限の消費も件数に比例します。
上限を置かないと、大きな要求は取得の合計の予算を毎回使い切り、再実行しても発行されません。
取得できない対象を省いて判定することも、以前に読んだ内容で補うこともしないため（[Security Design](security.md#37-repository-policies)）、件数で先に拒否するほうが、利用者が原因に気付けます。

10 件は、取得 1 回の所要時間の観測から決めた値です。
Runner から接続を張り直して取得した 20 回は、中央値 0.24 秒、最大 0.29 秒でした（[GitHub Single File Permission](../research/github/single-file.md#所要時間とレート制限)）。
この値なら 10 件の取得は通常 3 秒前後で、取得の合計の予算（Lambda Design の [Call Time Budget](lambda.md#44-call-time-budget) の 15 秒）に収まります。
観測は Runner から GitHub API までの時間で、Lambda から取得した時間は測っていません。

上限を超えた要求を入力不正にしないのは、件数は読み取れており、デプロイの設定（リポジトリポリシーの適用）によって許すかどうかが変わる値だからです（[Domain Model](domain.md) の RULE-013）。
この条件は事前認可で判定するため、上限を超えた要求には KMS と GitHub API を呼びません。
ポリシー読み取り許可の確定でも判定し直し、ポリシー読み取り許可がそれだけで取得の件数を上限以下に保つようにします（Lambda Design の [Processing Flow](lambda.md#3-processing-flow)）。
リポジトリポリシーを適用しないデプロイでは、この上限を課さず、形式検証の 500 件まで受け付けます。

形式検証のエラー文言には、不正なフィールドの名前（配列の要素なら位置を添える）とその形だけを書き、Payload の断片を含めません。
未知のフィールドの名前、`permissions` のキー、数値のリテラルも断片に当たります。
断片には GATES 用 OIDC JWT が入り得るためです。

#### 権限名と水準の文字種

`permissions` のキー（権限名）と値（水準）は、1 文字以上 64 文字以下の ASCII 小文字とアンダースコア（`_`）の文字列に限ります。
この文字種は、GitHub の Permissions の表現（[GitHub App Constraints](../external/github/app.md) の GH-APP-ISSUANCE-PERMISSIONS、GH-APP-PERMISSIONS-SCHEMA-NAMES）に合わせて GATES が決めた形式の制限で、GitHub が公式に定めた規則ではありません。
この文字種に合わない文字列は、GitHub の権限名や水準として読み取れない形（[Domain Model](domain.md) の RULE-013）として、入力不正にします。

この規則により、監査記録に入る要求の権限は、改行や制御文字を含まない 64 文字以下の語に限られます。
ログのエンコーダが値をどうエスケープするかによらず、記録の 1 行を偽装する値や長大な値が入りません。
値の数には上限を設けず、記録全体の大きさは Payload の 16 KiB の上限で抑えます。

64 文字の上限は GitHub 公式の文字数制限ではなく、発行 API のスキーマの最長の権限名（46 文字）と許可権限の最長の権限名（39 文字）に余裕を持たせて GATES が決めた値です。
許可権限の権限名と水準はどれもこの規則に合うため、正当な要求は拒否されません。
将来 GitHub がこの規則に合わない権限名を加えても、その権限名は GATES が列挙に加えるまで許可権限に含まれず、要求の結果が認可拒否から入力不正に変わるだけです。
その権限名を列挙に加えるときは、この規則も合わせて見直します。

#### 名前の文字種と比較規則

`repositories` の各要素は、`/` をちょうど一つ含み、その前のオーナー名と後のリポジトリ名がどちらも空でない文字列です。
オーナー名とリポジトリ名は、次の文字種に限ります。

| 名前 | 受け付ける文字種と長さ | 根拠 |
|---|---|---|
| オーナー名 | 1 文字以上の ASCII 英数字とハイフン | GATES が決めた形式の制限。GitHub の規則としては確定していない（下記） |
| リポジトリ名 | 1 文字以上 100 文字以下の ASCII 英数字、ハイフン、アンダースコア、ピリオド | GitHub の新規リポジトリ名の制約に合わせる。`.` と `..` は緩い側に寄せた（下記） |

GitHub 側の名前の文字種と長さ、その根拠と未確認事項は [GitHub Owner and Repository Constraints](../external/github/account.md) の GH-ACCOUNT-REPOSITORY-NAME-RULES、GH-ACCOUNT-REPOSITORY-NAME-EXCEPTIONS、GH-ACCOUNT-OWNER-NAME-RULES を参照します。

GitHub の規則として確認できなかった条件は、GitHub が受け付ける名前を拒否しない側に寄せ、形式検証で課しません。
GATES が GitHub より厳しい規則を持つと、正当な要求が入力不正になり、利用者には原因が分からないためです。
該当するのは次の規則です。

- **オーナー名のハイフンの位置**：先頭・末尾のハイフンと連続したハイフンの禁止は、Enterprise Managed Users の命名規則であり、ほかのオーナーに転用しない
- **オーナー名の長さ**：39 文字の上限も、Enterprise Managed Users の命名規則であり、ほかのオーナーに転用しない
- **リポジトリ名 `.` と `..`**：GitHub が受け付けるかを確認できておらず、文字種の規則だけでは拒否できない

一方で、オーナー名の文字種も、User と Organization に一様に適用できる GitHub の規則としては確定していません。
それでもオーナー名に上の文字種を課せるのは、そうしても正当な要求を拒否しないためです。
許可オーナー名は同じ文字種を満たす値としてデプロイ時に固定するため、この文字種に合わないオーナー名の要求は、形式検証を通してもオーナー名の照合で必ず拒否されます。
オーナー名の規則を課すかどうかは、結果を入力不正と認可拒否のどちらにするかだけを変えます。
例外として、Enterprise Managed Users のユーザーアカウントは、ユーザー名にアンダースコアを含むため、この文字種を満たさず、許可オーナーに設定できません。
リポジトリ名の文字種が `/` を含まないため、`a/b/c` は入力不正になり、リポジトリ名 `b/c` が GitHub API の `repositories` に渡ることはありません。

名前の比較と重複判定は、ASCII の範囲で大文字小文字を区別せずに行います。
Unicode の大文字小文字の対応を使わないのは、Kelvin 記号（U+212A）と `k` のように、GitHub 上では別の文字が同じ文字として扱われ得るためです。
比較の規則は、要求の重複判定、オーナー名の照合、発行応答の `full_name` の照合、保護対象のリポジトリ名と要求のリポジトリ名の照合、保護対象のリポジトリ名の重複判定、ポリシー読み取りトークンの実効対象と利用者に返すトークンの実効対象の完全名の対応づけで共通です（[Domain Model](domain.md) の RULE-005）。
許可 Caller の Claim の条件の照合と重複判定はこの規則によらず、`repository` の値も含めて文字列の完全一致で比べます（[Domain Model](domain.md) の RULE-017）。

入力文字列のリポジトリ名だけから所有権を判断せず、要求元のオーナーは検証済み JWT に基づいて決定します。

## 3. Responses

### 3.1 Success

```json
{
  "ok": true,
  "token": "<INSTALLATION_ACCESS_TOKEN>",
  "expires_at": "<RFC3339_EXPIRATION_TIME>",
  "repositories": ["example-org/repo-a", "example-org/repo-b"],
  "permissions": {"contents": "read", "metadata": "read", "pull_requests": "write"},
  "request_id": "<OPAQUE_ID>"
}
```

`repositories` は照合済みの発行対象を GitHub 応答の `full_name` で示します。`permissions` は GitHub 応答の実効権限、`expires_at` は GitHub が定めた有効期限（RFC 3339 形式）です。GATES は有効期限を延長しません。
GitHub 応答の `repository_selection` は返しません。
照合により `selected` 以外の応答はトークンを返さないため、成功応答では値が常に同じで、呼び出し元に伝える情報がないからです。
`request_id` は失敗応答と同じ相関 ID で、資格情報ではありません。
値には Lambda の request ID（Invoke 応答のヘッダー `x-amzn-RequestId` と同じ値）をそのまま使います。
CloudWatch Logs に自動で記録されるため、独自に採番しなくても監査記録と突き合わせられます。
成功時にも返すのは、呼び出し元がワークフローのログに残し、監査記録と突き合わせられるようにするためです（[Requirements](../spec/requirements.md) FR-OPS-003）。

Lambda は、GitHub API の発行応答を発行許可と照合し、照合を通ったときだけトークンを返します。
照合の条件は [Security Design](security.md#34-issuance-result-verification) に、照合を通った発行結果が満たす不変条件は [Domain Model](domain.md) の INV-012 に定めます。
照合の条件に適合しない応答は `issuance_verification_failed` として拒否します。

発行応答から空でない `token` を取得できたうえで照合に失敗した場合、Lambda はそのトークンで `DELETE /installation/token` を呼んで失効を試みます。
失効に失敗してもエラーコードは `issuance_verification_failed` のまま変えず、[Domain Model](domain.md#audit-record) の失効の結果を監査記録に残します。
`token` を取得できない場合は、失効 API の認証に使うトークンがないため、失効を試みません。

### 3.2 Failure

```json
{
  "ok": false,
  "error": {
    "code": "authorization_denied",
    "message": "The requested token is not permitted."
  },
  "request_id": "<OPAQUE_ID>"
}
```

`request_id` は成功応答と同じくトップレベルに置きます。
相関 ID は応答全体の属性であり、呼び出し元が `ok` の値によらず同じ場所から読めるようにするためです。

`FunctionError` になるのは、タイムアウト、メモリ不足、初期化の失敗、相関 ID が UTF-8 として正しくない場合のように Handler が応答を書けない場合だけです。
この場合は応答に `request_id` がないため、呼び出し元は Invoke の時刻と `run_id` で CloudWatch Logs の記録と突き合わせます。
相関 ID は応答に入るため、UTF-8 として正しくなければ、失敗応答も JSON に符号化できません。
Lambda Handler は Payload を読む前に相関 ID を確かめます。
正しくなければ発行処理を始めず、Runtime Entry がそのエラーを Lambda Runtime に返します。
符号化の時点で初めて気づくと、発行したトークンを返せず失効もしないまま残すためです。
発行処理を始めないため、監査記録も書きません。

エラーコードは、[Domain Model](domain.md#failure-kinds) の失敗の種別を応答で表す値です。
種別を分ける理由は Domain Model に置き、本ドキュメントはコードと失敗の条件の対応だけを定めます。

| Error code | 失敗の種別 | 内容 |
|---|---|---|
| `invalid_request` | 入力不正 | Payload が [Validation](#22-validation) の入力不正の形に当たる |
| `invalid_id_token` | 認証失敗 | GATES 用 OIDC JWT が [OIDC JWT Claims](oidc-jwt-claims.md) または [OIDC JWT Signature](oidc-jwt-signature.md) の受理条件を満たさない。JWT の形式・署名、Issuer、Audience、時間条件、必須 Claim、再取得後も一意に選べる使用可能な鍵がない `kid` などを含む |
| `authorization_denied` | 認可拒否 | Caller の Owner ID が許可オーナーと不一致、要求した権限が許可条件外、要求したリポジトリのオーナー名が許可オーナー名と不一致、または保護対象に当たる対象を含む要求で、Claim の条件を満たす許可 Caller がないか、要求した権限がそれらの許可 Caller の権限の上限の和に水準の包含で含まれない。リポジトリポリシーを適用するデプロイでは、対象の件数が上限を超える、有効なリポジトリポリシー（[YAML Formats](yaml-formats.md#2-repository-policy)）がない対象を含む、またはリポジトリポリシーに Claim の条件を満たす許可 Caller がないか、要求した権限がそれらの許可 Caller の権限の上限の和に水準の包含で含まれない対象を含む場合も含む。Installation の対象外であることが GitHub API の呼び出し後に判明した場合は、その処理段階の失敗として扱う |
| `identity_verification_unavailable` | 一時的な障害 | OIDC Discovery / JWKS の取得が一時的に失敗した。通信の失敗、タイムアウト、5xx、403 / 429 で、再試行で解消し得る |
| `signing_unavailable` | 一時的な障害 | KMS 署名が一時的に失敗した。通信の失敗、タイムアウト、呼び出し元の ctx の期限切れと中断、5xx、スロットリングで、再試行で解消し得る |
| `installation_unavailable` | Installation 利用不可 | 固定した GitHub App と許可オーナーから、発行に使える Installation を得られない。一時的な障害を除く GitHub API の失敗（App JWT が受け付けられない 401、GitHub App が許可オーナーにインストールされていないときの 404 など）、Installation の応答に必要な項目がない、停止状態を読み取れない、Installation が停止している（`suspended_at` が時刻である）、`account.id` が許可オーナーの Owner ID と一致しない。ポリシー読み取りトークンの発行 API の呼び出しの失敗も、利用者に返すトークンの発行と同じく分類する |
| `github_api_unavailable` | 一時的な障害 | GitHub API の一時的な障害。通信の失敗、タイムアウト、5xx、レート制限による 403 / 429 で、Installation の取得、発行 API の呼び出し（ポリシー読み取りトークンの発行を含む）、リポジトリポリシーの取得を含む。リポジトリポリシーの取得の合計の予算（Lambda Design の [Call Time Budget](lambda.md#44-call-time-budget)）を使い切った場合も含む。再試行で解消し得る |
| `github_issuance_rejected` | GitHub 発行拒否 | GATES の認可が成立した後、GitHub の発行 API が `422` で要求を拒否した。検証失敗やスパム判定など、原因は応答コードから特定できない（[GitHub App Constraints](../external/github/app.md) の GH-APP-ISSUANCE-422-MEANING、GH-APP-ISSUANCE-422-CAUSE）。ポリシー読み取りトークンの発行の `422`（対象が Installation に含まれない、GitHub App の Single file の権限が Installation で承認されていないなど）を含む |
| `issuance_verification_failed` | 照合失敗 | GitHub API の発行応答が照合を通らない。実効対象のリポジトリ名と Repository ID の対応が保護対象の一覧と食い違う場合を含む。ポリシー読み取りトークンの発行応答が照合を通らない場合（読めるファイルのパスがリポジトリポリシーのパスだけでない場合を含む）と、利用者に返すトークンの実効対象の Repository ID が、同じ完全名でリポジトリポリシーを読んだ対象と一致しない場合も含む。空でないトークン文字列を取得できた場合は失効を試みる |
| `internal_error` | 内部障害 | Handler の panic、部品が返したエラーがどの失敗の種別にも当たらないか複数の種別に当たる場合、Discovery / JWKS の非一時的な取得・構造異常、JWKS に使用可能な鍵がない場合、KMS が再試行では解消しない失敗を返した場合（鍵の無効化、鍵の状態、権限の不足など）、KMS の応答を署名として解釈できない場合、KMS に要求を送る前の AWS SDK の失敗、照合を通ったポリシー読み取りトークンでのリポジトリポリシーの取得が、ファイルの有無を示さない応答を返した場合と、リポジトリ名が `.` か `..` の対象の取得で要求を送らなかった場合（Lambda Design の [GitHub Client](lambda.md#43-github-client)）を含む |

失敗応答の `message` は、エラーコードごとに固定した次の文言です。
部品のエラー文言を含めず、拒否の理由を応答に出しません（Lambda Design の [応答とエラー文言に出す情報](lambda.md#51-応答とエラー文言に出す情報)）。
一時的な障害のコードだけに再実行を促す文を添えます。
再実行では解消しない失敗に再実行を促さないためです。

| Error code | `message` |
|---|---|
| `invalid_request` | `The request payload is invalid.` |
| `invalid_id_token` | `The ID token is not accepted.` |
| `authorization_denied` | `The requested token is not permitted.` |
| `identity_verification_unavailable` | `Identity verification is temporarily unavailable. Retry later.` |
| `signing_unavailable` | `Signing is temporarily unavailable. Retry later.` |
| `installation_unavailable` | `The GitHub App installation is not available for issuance.` |
| `github_api_unavailable` | `The GitHub API is temporarily unavailable. Retry later.` |
| `github_issuance_rejected` | `GitHub rejected the token issuance.` |
| `issuance_verification_failed` | `The issued token did not pass verification and was not returned.` |
| `internal_error` | `An internal error occurred.` |

#### GitHub API の失敗の分類

GitHub API の失敗は、HTTP 応答から次のように分類します。
通信の失敗、タイムアウト、5xx、レート制限による 403 / 429 は `github_api_unavailable` にします。
発行 API の 422 は `github_issuance_rejected` にします。
それ以外の失敗は `installation_unavailable` にします。
Client ID の誤り、KMS Key と GitHub に登録した Private Key の不一致、Installation の削除や停止が、ここに入ります。
発行 API の呼び出しで起きた 401 / 403 / 404 も、直前に同じ App JWT で Installation を取得できているため、その間に Installation か App の状態が変わったものとしてこのコードに含めます。
Installation の応答の形式が想定と異なる場合は `installation_unavailable` に、発行応答の形式が想定と異なる場合は `issuance_verification_failed` にします。
ポリシー読み取りトークンの発行は、発行 API の呼び出しとして、この分類に従います。
リポジトリポリシーの取得はこの分類に従わず、Lambda Design の [リポジトリポリシーの取得の応答の分類](lambda.md#リポジトリポリシーの取得の応答の分類)に従います。
取得では `404` がリポジトリポリシーのないことを示し、`200` も応答の形でファイルでないことや大きすぎることを示すためです。

この分類は GATES のエラー分類であり、GitHub の HTTP ステータスの定義ではありません。
Installation の取得に使う API が公開している応答コードは `200` だけで（[GitHub App Constraints](../external/github/app.md) の GH-APP-INSTALLATION-API-CODES、GH-APP-INSTALLATION-API-ERRORS）、分類は `200` 以外の応答をレート制限と一時的な障害を除いて `installation_unavailable` にすることで成り立ち、特定のステータスには依存しません。
発行 API の `422` を `authorization_denied` と分けるのは、`422` は検証失敗かスパム判定を指し（同）、権限不足や悪意の有無を確定できないためです。

403 と 429 のうちレート制限によるものは、応答のヘッダーで判定します。
429 は常にレート制限とします。
403 は、`x-ratelimit-remaining` が `0` か、`retry-after` のヘッダーがあるときだけレート制限とし、ほかの 403 はレート制限としません。
本文のメッセージは判定に使いません。
GitHub はセカンダリのレート制限を本文のメッセージだけで示す場合があり（[GitHub App Constraints](../external/github/app.md) の GH-APP-RATE-LIMIT-SECONDARY-EXCEEDED）、文言に頼ると、GitHub が文言を変えたときに分類が変わるためです。
この判定は、ヘッダーのないレート制限の 403 を `installation_unavailable` として、レート制限でないのにこれらのヘッダーが付いた 403 を `github_api_unavailable` として伝え得ます。
どちらの誤りでもトークンは返さず、誤りが変えるのは、利用者に再実行を促すかどうかです。

#### Discovery / JWKS と KMS の失敗の分類

Discovery と JWKS の取得では、403 も `identity_verification_unavailable` にします。
Discovery と JWKS は認証を要しない公開の文書で、GATES に起因する 403 が想定できず、レート制限と見なすためです。
Lambda Design の [取得前の拒否](lambda.md#41-oidc-validation)に当たらず手元の鍵で検証できない JWT について取得に失敗した場合は、署名の正否を判定できないため、JWT が不正であっても取得の失敗として返します。
再取得の上限の間に返す種別は、Lambda Design の JWKS の再取得の上限に従います。

KMS に接続できない失敗には、経路の一時的な障害と、ネットワークの設定の誤りのように再試行では解消しない失敗の両方があり、区別できません。
これを `signing_unavailable` に含めるのは、Discovery / JWKS の取得の通信の失敗と同じ扱いにするためです。
設定の誤りは、デプロイ後の試験で発行が一度も成功しないことから気付けます。
本文の受信途中の切断のうち、通信の失敗として報告されないものは、完全に受信して解釈できない本文と区別できず、`internal_error` になります。
`ThrottlingException` を名前で挙げて `signing_unavailable` にするのは、KMS がスロットリングを 5xx ではなく 400 で返すためです（[AWS — KMS Common Error Types](https://docs.aws.amazon.com/kms/latest/APIReference/CommonErrors.html)）。

## 4. References

- [AWS — Invoke a Lambda Event Function synchronously](https://docs.aws.amazon.com/lambda/latest/dg/invocation-sync.html)
- [AWS — Lambda API Reference: Invoke](https://docs.aws.amazon.com/lambda/latest/api/API_Invoke.html)
- [AWS — AWS CLI Lambda Invoke](https://docs.aws.amazon.com/cli/latest/reference/lambda/invoke.html)
- [AWS — KMS Common Error Types](https://docs.aws.amazon.com/kms/latest/APIReference/CommonErrors.html)
- [GitHub App Constraints](../external/github/app.md)
- [GitHub Owner and Repository Constraints](../external/github/account.md)
- [OIDC JWT Claims](oidc-jwt-claims.md)
- [OIDC JWT Signature](oidc-jwt-signature.md)
- [Lambda Design](lambda.md)
- [YAML Formats](yaml-formats.md)

## Appendix: Impact of Future Scope

[Scope](../spec/scope.md) が将来取り込むことを想定する機能を導入する場合、本ドキュメントには次の影響が及びます。

- **Organization permissions、Account permissions、Enterprise permissions の発行**：`permissions` の値と、入力不正と認可拒否の分け方が変わる。対象を `repositories` で表せない権限を扱うなら、Payload の形も見直す
- **OIDC JWT の再利用の検出とレート制限**：その拒否と、要求の履歴の照会の障害を表すエラーコードが加わる
