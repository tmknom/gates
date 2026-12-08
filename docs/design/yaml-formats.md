# YAML Formats

保護対象の一覧とリポジトリポリシーの YAML の書式を定めます。
概念の定義は [Domain Model](domain.md) を正本とします。

## 1. Protected Repositories

保護対象の一覧の環境変数は、[YAML 1.2.2](https://yaml.org/spec/1.2.2/) の文書 1 件です。
運用者が書いた文字列を、コメントを含めてそのまま環境変数に置き、Terraform で別の形式に変換しません。

```yaml
repositories:
  # 共通基盤
  - repository:
      id: "200"
      name: platform-infra
    policy:
      - claims:
          repository_id: "100"
          repository: tmknom/deploy-tools
          ref: refs/heads/main
        permissions:
          contents: write
          pull_requests: read
  # どの Caller にも許可しない
  - repository:
      id: "201"
      name: audit-records
    policy: []
```

受け付ける構造は次のとおりです。
`claims` と `permissions` を除き、どの対応（マッピング）も、表のキーをすべて持ち、ほかのキーを持ちません。

| 位置 | 値 | 規則 |
|---|---|---|
| 文書 | 対応 | キー `repositories` だけを持つ |
| `repositories` | 保護対象の列 | 空の列は、保護対象を置かないことを示す |
| `repositories[i]` | 対応 | キー `repository`、`policy` を持つ |
| `repository` | 対応 | 保護対象のリポジトリ。キー `id`、`name` を持つ |
| `id` | Repository ID | 引用符（`"` か `'`）で囲んだスカラー。中身は符号と先頭の `0` を付けない 10 進表記とし、値は int64 に収まる正の整数（[Domain Model](domain.md) の RULE-002） |
| `name` | リポジトリ名 | オーナー名を含まない。[リポジトリ名の文字種](request-response.md#名前の文字種と比較規則)を満たす |
| `policy` | 許可 Caller の列 | [Repository Policy](#2-repository-policy) の `policy` と同じ書式と規則 |

`repository` の `id` と `name` には値の規則を課し、`policy` の `claims` の値には課しません。
`name` は要求の名前（利用者の入力）と大文字小文字を区別せずに比べ（[Domain Model](domain.md) の RULE-005）、`id` は発行応答の Repository ID と比べます。
どちらも、その比べ方が前提とする形を、運用者の設定として初期化で確かめるためです。
`claims` の値に規則を課さない理由は [Repository Policy](#2-repository-policy) にあります。

トップレベルに書式のバージョンを表すキー（`version` など）を置きません。
この環境変数は、同じリリースの Terraform と Lambda の間の契約だからです。
書式を変えるリリースは、古い書式の値を未知のキーか型の違いとして初期化の失敗にし、古い書式の値を別の意味に読まない形にします。

固定設定の読み込みは、次のどれかに当たる値を不正な値にします。

- **文字の符号化**：UTF-8 として正しくないバイト列、BOM（U+FEFF。先頭に限らない）、NEL（U+0085）、LS（U+2028）、PS（U+2029）
- **構文**：YAML として読めない値
- **文書の数**：2 件目の文書を含む（中身のない 2 件目を含む）。文書が 1 件もない値（コメントだけの値を含む）は、トップレベルが対応でない値に当たる
- **認可に要らない YAML の機能**：ディレクティブ（`%YAML`、`%TAG`）、アンカー、エイリアス、マージキー（引用符のない `<<`）、具体的なタグ（`!!str`、局所タグ `!x`、`!<tag:yaml.org,2002:str>` のような逐語的なタグなど。スカラー、対応、列、キーのどれに付けたものも含む）
- **キー**：同じ対応の中の重複したキー（引用符の有無と種類だけが違う表記を含む）、文字列のスカラーでないキー（列や対応をキーにした複合キー、`1:` のように文字列以外に解決されるキー）、未知のキー（保護対象の一覧では `version` を含む）、必須のキーの欠落
- **値の型**：表の値と種類の違う値（列の位置の対応やスカラー、対応の位置の列やスカラーなど）、`null` と空の値（`~`、`name:` のように値を書かないもの）。スカラーの値は文字列に限り、引用符のないスカラーが [YAML 1.2.2 の Core Schema](https://yaml.org/spec/1.2.2/#103-core-schema) で真偽値、整数、浮動小数点数、`null` に解決される値（`name: true`、`contents: 1`）も、型の違いとして拒否する
- **ID**：`repository` の `id` のうち、引用符で囲んでいない ID、表記の誤り（`0`、負数、先頭の `0`、前後の空白、小数、指数、16 進数、int64 を超える値）
- **名前**：`repository` の `name` のうち、リポジトリ名の文字種と長さに合わない名前（オーナー名を含めた `owner/repo` を含む）
- **保護対象の重複**：保護対象の間の Repository ID の重複とリポジトリ名の重複。リポジトリ名の重複は大文字小文字を区別せずに判定する
- **許可 Caller の列**：`policy` のうち、[Repository Policy](#2-repository-policy) の Claim の条件、許可 Caller の重複、権限の上限の規則に合わない値

認可に要らない YAML の機能、重複したキー、文字列以外に解決される引用符のないキーと値を拒否するのは、運用者が書いた値と Lambda が使う値を食い違わせないためです。
YAML のライブラリやツールは、これらの解釈（重複したキーの後勝ちと先勝ち、引用符のない値の型、タグの扱い）で分かれ、Terraform の `yamldecode` と Lambda でも同じ解釈になる保証がありません。
NEL、LS、PS を拒否するのも同じ理由です。
YAML 1.2.2 は NEL、LS、PS を改行として扱いませんが、改行として扱うライブラリがあり、それで読むと、コメントの中の NEL の後ろがキーになります。
BOM は、先頭のものは文字の符号化の宣言として黙って取り除くライブラリがあり、先頭以外のものは表示では見分けられない文字として名前やキーに入ります。
正しい書式の値は、BOM と NEL、LS、PS のどれも含まないため、位置によらず拒否します。

非特定タグ `!` と、同じタグを逐語的に書いた `!<!>` は拒否せず、値の読み方を変えずに読み飛ばします。
読み飛ばしても値の型は引用符の有無と値で決まり、`k: ! a` は `k: a` と同じく文字列として受け付け、`k: ! 1` は `k: 1` と同じく型の違いとして拒否し、`! <<` は `<<` と同じくマージキーとして拒否します。
YAML 1.2.2 は `! 1` を文字列に解決しますが、この読み方は文字列でない値を拒否する側に倒れるため、許可を広げません。
引用符の中の `!` と、引用符のない値の途中の `!`（`"a!b"`、`a!b`）はタグではなく、値の一部として読みます。

`repository` の `id` を引用符で囲んでいないと拒否するのは、YAML の数値の解釈が、8 進数、指数、16 進数の表記と、int64 を超える値の扱いで、ライブラリごとに分かれるためです。
文字列として書かせれば、Lambda は書かれた 10 進の文字列だけを読みます。
引用符の中のエスケープは展開した値で確かめ、ブロックスカラー（`|`、`>`）の ID は引用符で囲んでいない ID として拒否します。

名前、権限、Claim の条件のキーと値は、引用符で囲んでも囲まなくても受け付けます。
引用符のない値が文字列に解決されるかは、Core Schema の表で決めます。
YAML のライブラリには、`2001-12-14` を日時に、`1_000` と `0b10` を整数に解決するものがあり、Core Schema と食い違うためです。
Core Schema で文字列に解決される `yes`、`on`、`2001-12-14` は、文字列として受け付けます。
正しい権限名と水準は引用符がなくても文字列に読めるため、名前と権限で引用符を求められるのは、`true` や `1` のように文字列以外に読める名前だけです。

保護対象が自分自身を許可 Caller に持つ一覧は受け付けます。
異なる保護対象の `policy` に Claim の条件が同じ許可 Caller を書いた一覧も受け付けます。
許可は保護対象ごとに決まり、許可 Caller の重複は一つの `policy` の中でだけ判定するためです（[Repository Policy](#2-repository-policy)）。

入力の大きさの上限は、固定設定の読み込みでは設けません。
Lambda は環境変数の合計が 4096 バイトを超える設定を適用させないため（[AWS Infrastructure Design](aws-infrastructure.md#52-plan-time-validation)）、入力はその大きさに収まります。
エイリアスを拒否するため、入力より大きな値を作る経路もありません。

不正な値は、発行上限と同じく、すべてを位置と満たさなかった条件とともに、環境変数の名前を付けた一つの誤りにまとめて書きます。
位置は、YAML として読めない値と YAML の機能の誤りでは行で、構造と値の誤りでは `repositories[1].policy[0].permissions` のような要素のパスで示します。
権限の上限と Claim の条件の組の誤りは、`permissions` か `claims` のパスと、書かれた順の組の位置で示します。
許可 Caller の重複は、重複した許可 Caller のパスで示します。
Repository ID とリポジトリ名の重複は、後に書いた保護対象の `id` か `name` のパスで示します。
誤りには、ID、名前、権限の値、Claim の条件のキーと値と、YAML のライブラリのエラー文言を含めません。
ライブラリのエラー文言は入力の断片を含み得るためです。
未知のキーの名前も含めません。
書き誤った構造では、キーの位置に名前や権限が来るためです。

## 2. Repository Policy

リポジトリポリシーは、対象のリポジトリの既定ブランチのリポジトリ直下の `gates.yaml` に置く、[YAML 1.2.2](https://yaml.org/spec/1.2.2/) の文書 1 件です。
Lambda は、取得した文書の文字列を読み、[Domain Model](domain.md) の INV-017 を満たすリポジトリポリシーを作ります。

```yaml
version: v1alpha1
policy:
  # 共通のビルド基盤。main に入ったコードからだけ許す
  - claims:
      repository_id: "100"
      repository: tmknom/deploy-tools
      ref: refs/heads/main
    permissions:
      contents: read
      pull_requests: write
  # このリポジトリが提供する Reusable Workflow からだけ許す
  - claims:
      repository_id: "101"
      repository: tmknom/app
      job_workflow_ref: tmknom/target/.github/workflows/release.yml@refs/heads/main
    permissions:
      contents: write
```

どの Caller にも許可しないリポジトリポリシーは、次のように書きます。

```yaml
version: v1alpha1
policy: []
```

受け付ける構造は次のとおりです。
`claims` と `permissions` を除き、どの対応も、表のキーをすべて持ち、ほかのキーを持ちません。
この `policy` の書式は、保護対象の一覧の `policy` にも使います。
許可 Caller を保護対象の一覧とリポジトリポリシーに同じ形で書け、Caller が許可 Caller に当たる条件（[Domain Model](domain.md) の RULE-017）を一つの規則で判定できるようにするためです。

| 位置 | 値 | 規則 |
|---|---|---|
| 文書 | 対応 | キー `version`、`policy` を持つ |
| `version` | 書式のバージョン | `v1alpha1` |
| `policy` | 許可 Caller の列 | 空の列は、どの Caller にも許可しないことを示す |
| `policy[j]` | 対応 | 許可 Caller。キー `claims`、`permissions` を持つ |
| `claims` | Claim の条件 | Claim の名前をキー、Claim の値を値とする対応。キー `repository_id` と `repository` を必ず持ち、ほかのキーを持ってもよい。キーも値も文字列のスカラーで、文字種、長さ、ID の表記を問わない |
| `permissions` | 権限の上限 | 権限名をキー、水準を値とする対応で、1 組以上。その許可 Caller に許す、権限名ごとの最も高い水準を書く。キーと値は[権限名と水準の文字種](request-response.md#権限名と水準の文字種)を満たし、組は許可権限に含まれる |

`claims` の各組は OIDC JWT の同じ名前の Claim と照合し、すべての組が一致する許可 Caller に Caller が当たります（[Domain Model](domain.md) の RULE-017）。
`claims` の `repository` の値はオーナー名を含む完全名で、大文字小文字を区別して比べます。
`claims` の値に ID の表記や文字種の規則を課さないのは、書き誤った値も、Claim と一致しないだけで拒否の側に倒れるためです（[Domain Model](domain.md) の RULE-017）。
`repository_id: "0100"` は受け付けますが、どの Claim とも一致しません。
値が文字列であることは求めます。
これは値の検証ではなく、数値や配列の条件の値と Claim の値の比べ方を決めないための規則です。

引用符のない値が文字列かは、保護対象の一覧と同じく Core Schema の表で決めます。
`ref: refs/heads/main` は文字列として受け付け、`repository_id: 100` と `run_attempt: 1` は整数に解決されるため不正です。
ID や試行番号のような数字だけの値は、`"100"` のように引用符で囲みます。
空文字列（`environment: ""`）は文字列として受け付け、値が空文字列の Claim にだけ一致します。
`environment:` のように値を書かないものは、`null` として不正です。

Lambda が受け付ける `version` の値は、常に一つ（`v1alpha1`）です。
互換のない書式の変更では、`v1alpha2` のように値を上げます。
同じキーの意味が変わっても値が同じままだと、古いファイルが黙って新しい意味で読まれるためです。
値を上げれば、古い値のファイルは不正な値として拒否され、有効なリポジトリポリシーがない対象になります。
`v1alpha1` は引用符がなくても Core Schema で文字列に解決されるため、スカラーの値を文字列に限る規則に例外を作りません。

Lambda は、次のどれかに当たる文書を不正な値にします。

- **保護対象の一覧と同じ規則**：[Protected Repositories](#1-protected-repositories) の不正な値のうち、文字の符号化、構文、文書の数、認可に要らない YAML の機能、キー、値の型
- **書式のバージョン**：`version` の欠落と、`v1alpha1` 以外の値
- **Claim の条件**：空の `claims`、キー `repository_id` か `repository` の欠落
- **許可 Caller の重複**：同じ `policy` の中で、`claims` がまったく同じ許可 Caller。キーの順序だけが違うものと、`permissions` だけが違うものを含む。比べるのは、引用符とエスケープを解いた後のキーと値で、`ref: main` と `ref: "main"` は同じ組である
- **権限の上限**：空の `permissions`、権限名と水準の文字種に合わないキーか値（大文字を含む `READ` など）、許可権限に含まれない組（`members: read`、`contents: admin` など）

文字の符号化から値の型までを保護対象の一覧と同じ規則にするのは、書いた主体の意図と Lambda の読み方を食い違わせないためです。
リポジトリポリシーは運用者ではなく対象のリポジトリに書き込める主体が書くため、YAML のライブラリの解釈が書いた主体の意図と分かれる範囲を、保護対象の一覧より広げる理由がありません（[Security Design](security.md#36-protected-repositories) の YAML を読む外部のライブラリ）。

空のファイルとコメントだけのファイルは、文書が 1 件もない値として不正です（どの Caller にも許可しないなら `policy: []` と書く）。

許可 Caller の重複を不正にするのは、権限の上限は和で一つに決まり害はないものの、書き写しの誤りであることが多いためです。

空の `permissions` の許可 Caller を拒否するのは、その許可 Caller にどの権限も許さないことになり、許可 Caller を書かないことと区別できず、書き忘れであることが多いためです。

保護対象の一覧と扱いが異なるのは、次の点です。

- **大きさの上限**：64 KiB（65,536 バイト）を超える文書は、有効なリポジトリポリシーがないものとする。保護対象の一覧は Lambda の環境変数の上限で大きさが限られるが、リポジトリポリシーは書き込める主体がどの大きさにもできるため、YAML のライブラリに読ませる前に限る
- **誤りの示し方**：一部でも不正な文書は、文書全体を無効にし（[Domain Model](domain.md) の INV-017）、どこが誤っているかを示さない（[Security Design](security.md#5-failure-audit-and-security-risks)）
- **書式のバージョン**：リポジトリポリシーは `version` を持つ。リポジトリポリシーは多くのリポジトリに置かれ、GATES のリリースとは別に書かれるため、Terraform と Lambda のように同じリリースの間の契約にできない

64 KiB は、正当な文書を拒否しない大きさで、Discovery と JWKS の応答サイズの上限と同じ値です。
許可 Caller 1 件は、必須の 2 つの Claim のほかに Claim を 2 つ、権限を 2 行書き、コメントを添えても 400 バイト程度で、64 KiB には 150 件以上が入ります。
GitHub の Contents API は、GATES が使う既定のメディアタイプ（`application/vnd.github+json`）では 1 MB を超えるファイルの内容を返さないため（[GitHub App Constraints](../external/github/app.md) の GH-APP-CONTENTS-SIZE）、上限を 1 MB より十分小さくしておけば、内容を返さない応答の形に出会う前に、応答の `size` で大きすぎると判定できます。
大きさは、取得したときの応答の `size` と、読み取るときの文書の長さの両方で確かめます。
文書を読む側の制限を、取得する側の確認に依存させないためです。

**リポジトリポリシーのパス** の `gates.yaml` は、本ドキュメントが固定する定数で、環境変数にしません。
リポジトリポリシーを書くのは、デプロイごとの GATES 運用者ではなく、各対象のリポジトリに書き込める主体です。
パスがデプロイによらず同じなら、その主体に示す置き場所が一つで済みます。
また、Issuer と API Host と同じく（[AWS Infrastructure Design](aws-infrastructure.md#51-environment-variables)）、Lambda の設定を変更できる主体が、読むファイルを差し替えられる値を増やしません。
GitHub App の Single file のパスは、運用者がこのパスと同じに設定し、ポリシー読み取りトークンの照合が一致を確かめます（[Domain Model](domain.md) の INV-019）。

リポジトリ直下に置くのは、`.github/` には GitHub が意味を定めるファイル（`.github/workflows/` など）があり、GitHub がその扱いを広げると、GATES のファイルの扱いまで変わり得るためです。
対象のリポジトリに置く GATES の設定は、このファイルだけにします。
ポリシー読み取りトークンで読めるファイルを一つに保つためです。

## 3. References

- [YAML Ain't Markup Language (YAML™) revision 1.2.2](https://yaml.org/spec/1.2.2/)
- [GitHub App Constraints](../external/github/app.md)
- [Request and Response](request-response.md)

## Appendix: Impact of Future Scope

[Scope](../spec/scope.md) が将来取り込むことを想定する機能を導入する場合、本ドキュメントには次の影響が及びます。

- **チームに応じた認可**：チームに応じて制御するなら、許可 Caller の書式（保護対象の一覧とリポジトリポリシーで共通の `policy` の要素）に、OIDC JWT の Claim ではない条件が加わる
