# Documentation Policy

`docs/` 配下のドキュメントは、依存を少なく、片方向に保ちます。
コードと同じく、相互依存が増えるほど、一つの変更で確かめる範囲が広がるためです。
本ドキュメントは、各ドキュメントの責務、依存してよい範囲、概念名の扱い、記述が食い違ったときに正とするドキュメントを定めます。

## 1. Definition of Dependency

ドキュメント A が B に **依存する** とは、次のいずれかが成り立つことをいいます。

- A を理解するために B を読む必要がある
- B の変更によって A の変更が必要になる
- A が B をリンクや文書名で参照している

案内だけのリンク（「詳細は B に記述します」）や、リンクのない文書名と節番号の参照（「B §7.1」）も依存に含めます。
B のファイル名、節、記述の変更によって A の修正が必要になるうえ、参照の有無で機械的に確かめられるためです。

個別に許可していない依存は禁止します。

依存のうち、sdlc の Relationship テーブル（`alignment`・`grounding`）で書いたものは、`sdlc validate` が、リポジトリのルートの `sdlc.yaml` の `allowed_dependencies` と照合します。
`allowed_dependencies` は、本ドキュメントの依存の規則のうち、参照元と参照先のファイルの組で決まる部分を写したものです。
依存の規則を変えるときは、`allowed_dependencies` も同じ変更で直します。
直さないと、規則に反する Relationship テーブルを `sdlc validate` が見逃すか、規則に沿うものを違反と報告するためです。
リンクや文書名による参照と、付録や末尾の案内に限るといった、ドキュメントの中の位置による条件は照合されないため、レビューで確かめます。

## 2. Dependency Rules by Document

依存の主な向きは次のとおりで、依存してよい範囲は各節に定めます。
`docs/design/` 内の向きは [§3](#3-dependencies-within-docsdesign) に、`docs/user-guide/` 内の向きは [§2.8](#28-docsuser-guide) に示します。

```mermaid
flowchart TD
    design["docs/design/ (architecture.md 以外)"] --> architecture["docs/design/architecture.md"]
    design --> scope["docs/spec/scope.md"]
    design --> acceptance["docs/spec/acceptance-criteria.md"]
    acceptance --> requirements
    architecture --> requirements["docs/spec/requirements.md"]
    design --> github["docs/external/github/"]
    design --> standards["docs/external/standards/"]
    architecture --> github
    architecture --> standards
    scope --> requirements
    requirements --> constitution["docs/CONSTITUTION.md"]
    scope --> constitution
    requirements --> research["docs/research/"]
    github --> research
    architecture --> research
    standards --> standardDocs["標準仕様"]
    research --> external["調査対象の外部ドキュメント"]
    github --> external
    guide["docs/user-guide/"] --> design
    guide --> architecture
    guide --> requirements
    guide --> scope
    guide --> github
    guide --> constitution
    guide --> research
    guide --> formal["formal/ の README.md"]
    action["actions/README.md"] --> guide
```

### 2.1 docs/research/

外部仕様の調査結果を保持します。

- 各ファイルは自己完結させ、リポジトリ内の他のドキュメントに依存しない
- 調査対象である GitHub や AWS などの外部ドキュメントには依存してよい

### 2.2 docs/spec/

- `docs/design/` に依存しない。`docs/design/` を変更しても `docs/spec/` の変更が必要ない状態を保つ
- `docs/spec/` 内の依存は、次の各ドキュメントの規則で許可したものに限る

| ドキュメント | 責務 | 依存してよい範囲 |
|---|---|---|
| `requirements.md` | 目的、関係者の責任、要求 | `CONSTITUTION.md`、`docs/research/` |
| `acceptance-criteria.md` | 受け入れ条件と、各受け入れ条件が適合を判定する要求 | `requirements.md` |
| `scope.md` | 現在のスコープ、将来取り込む想定の機能、対象外とする範囲 | `CONSTITUTION.md`、`requirements.md` |

`requirements.md` が、GATES の前提とする AWS（Lambda、KMS、IAM）と GitHub（Actions、App）のサービス名を書くことは、`docs/design/` への依存に当たりません。
これらは GATES が動く前提であり、設計の変更では変わらないためです。
構成管理のツールや利用者接点の実装方式のような、設計で選ぶものは `requirements.md` に書きません。

`scope.md` には、設計の内容を書きません。
将来の機能が設計に及ぼす影響は、影響を受ける `docs/design/` のドキュメントの側に書きます。

### 2.3 docs/design/

`CONSTITUTION.md`、`docs/spec/`、`docs/external/`、`docs/research/`、調査対象の外部ドキュメントに依存してよいものとします。

| ドキュメント | 責務 |
|---|---|
| `architecture.md` | コンポーネントの全体構成と処理の流れ、Lambda のアプリケーションの外の Bounded Context と、そこでの語の意味 |
| `domain.md` | Lambda のアプリケーションの概念の名前、意味、ルール、不変条件 |
| `domain-strategy.md` | 問題領域の Subdomain、アプリケーションの前提条件と境界の契約、戦略的な分類、中核的な知識 |
| `security.md` | 信頼境界、認証・認可、資格情報の保護、失敗時の扱い |
| `oidc-jwt-profile.md` | GATES 用 OIDC JWT の受理条件に共通する、対象のトークン、規則の ID と書き方、外部仕様の条項との関係の読み方、標準仕様に従う範囲、標準仕様の条項で GATES が当たる役割 |
| `oidc-jwt-claims.md` | GATES 用 OIDC JWT の Claim の受理条件 |
| `oidc-jwt-signature.md` | GATES 用 OIDC JWT の直列化、JOSE Header、Discovery、JWK の受理条件 |
| `request-response.md` | Lambda の Invoke の入出力の契約とエラーコード |
| `lambda.md` | Lambda のコンポーネント、処理の流れ、外部連携、GitHub App JWT の生成条件、監査記録 |
| `yaml-formats.md` | 保護対象の一覧とリポジトリポリシーの YAML の書式 |
| `aws-infrastructure.md` | AWS リソースの構成 |
| `github-actions.md` | Docker Action の入出力と処理手順 |

`architecture.md` は、`docs/design/` の他のドキュメントと `scope.md` に依存しません。
将来の機能を取り込むときは先に `requirements.md` を変更するため、`architecture.md` への影響は `requirements.md` への依存を通じて確かめられます。

例外として、全体構成から詳細な設計へ読み進められるよう、付録に `domain.md` を除く `docs/design/` の他のドキュメントの案内を置きます。
付録は各ドキュメントへのファイル単位のリンクと主題だけで構成し、節へのリンクや設計の内容を書きません。
`docs/design/` の他のドキュメントを参照するのは付録だけとし、本文は付録とそれらのドキュメントを読まずに理解できるようにします。

`domain.md` の扱いは [§4](#4-concept-names-and-domainmd) に定めます。

`domain-strategy.md` は、規則と不変条件を定義し直さず、`requirements.md` と `domain.md` の ID で参照します。
どの知識に設計の重点を置くかと、その理由だけを書きます。
規則を転記すると、規則の変更のたびに二か所を直すことになるためです。

### 2.4 docs/contributing/

GATES の開発で従う規約と手順を記述します。
`docs/contributing/` は他のドキュメントに依存してよく、`docs/spec/` と `docs/design/` は `docs/contributing/` に依存しません。
手順の変更が仕様や設計の変更を求めないようにするためです。

GATES の開発に固有でない運用者の手順は、`docs/user-guide/` を参照し、`docs/contributing/` に重ねて書きません。
`docs/contributing/` に書くのは、検証用の GitHub App の設定や E2E テストのような、開発に固有の差分だけです。

### 2.5 README.md

`docs/` と、その配下の各ディレクトリに置く `README.md` は、配下のドキュメントを案内します。

- 配下のドキュメントと下位ディレクトリの `README.md` へのファイル単位のリンクと主題だけで構成し、節へのリンクや各ドキュメントの内容を書かない
- `README.md` 以外のドキュメントは `README.md` に依存しない
- ドキュメントを追加、削除、改名したときや、主題が変わったときは、案内している `README.md` も変更する

### 2.6 CONSTITUTION.md

`CONSTITUTION.md` は、GATES の存在理由、解決する問題、提供価値、設計上の判断原則、目的の境界を定めます。
個別の要求、技術の選択、設計の内容は書きません。
それらは目的や原則を具体化した結果であり、`CONSTITUTION.md` に書くと、要求や設計の変更のたびに `CONSTITUTION.md` も変わるためです。

- リポジトリ内の他のドキュメントに依存しない
- `CONSTITUTION.md` に依存してよいのは、`requirements.md`、`scope.md`、`docs/design/`、`docs/contributing/`、`docs/user-guide/` に限る

### 2.7 actions/README.md

`actions/README.md` は、Docker Action の一覧です。

- 各 Docker Action へのリンクと主題、`docs/user-guide/` の `README.md` への案内だけで構成し、入力、出力、使い方のような利用者向けの内容を書かない
- `docs/` 配下のドキュメントは `actions/README.md` に依存しない

利用者向けの内容は `docs/user-guide/` に書きます。
`actions/README.md` に書くと、`docs/user-guide/` がそれを参照するか転記することになり、Action の変更で直す箇所が `docs/` の外にも散るためです。

### 2.8 docs/user-guide/

導入を判断する人、GATES 運用者、ワークフロー利用者、トークンで操作されるリポジトリの管理者に向けて、判断の材料と作業の手順を記述します。
読者は GATES を初めて使う人で、実装を知りません。
多くの読者に欠かせないことを、最小の労力で得られるように書きます。
設計の根拠を知りたい読者は、`docs/user-guide/` の外のドキュメントを読みます。

何を書くかの基準は、ドキュメントの種類で変わります。

| 種類 | ドキュメント | 書くもの |
|---|---|---|
| 手順 | `deployment.md`、`workflow-usage.md`、`repository-policy.md`、`operations.md`、`rotate-key.md`、`import-key-material.md`、`verify-release.md`、`stop-issuance.md` | 本筋を進む読者が、その文がないと作業を誤るか危険を招くことだけを書く。一部の読者だけに要る細部は、リファレンスに置いて案内する |
| リファレンス | `action-reference.md`、`protected-repositories.md`、`audit-records.md`、`troubleshooting.md`、`troubleshooting-operator.md` | 読者が引きに来る事柄を漏れなく書く。注釈の文言やキーの名前のような、読者が手にしている手がかりから引けるように並べる |
| 判断の材料 | `overview.md`、`security-considerations.md`、`without-policy-enforcement.md` | 起きる頻度ではなく、導入や設定の判断を変えるか、被害につながるかで選ぶ |

手順とリファレンスを分けるのは、まれな細部を手順に書くと本筋が埋もれ、リファレンスから省くと、その細部に当たった読者が引けなくなるためです。

依存は次の範囲に限ります。

- 依存してよいのは、`docs/user-guide/` の他のドキュメントと、GitHub や AWS などの公式ドキュメントである。Action の入力、出力、要求できる権限のようなリファレンスは `action-reference.md` に書き、他のドキュメントはそこを参照する
- `actions/` 配下に依存しない。Action のコードと `action.yml` を変えても、`docs/user-guide/` のリンクを直す必要がないようにするためである
- `CONSTITUTION.md`、`docs/spec/`、`docs/design/`、`docs/external/`、`docs/research/`、`formal/` の `README.md` への依存は、`overview.md` と `security-considerations.md` の末尾に置く、根拠や内部の設計を知りたい読者への案内に限る。本文から参照すると、読者が根拠をたどって本筋を見失い、設計の変更も利用者向けの文書に波及するためである
- `docs/contributing/` に依存しない。開発の都合で変わる手順や規約の変更が、利用者向けの文書に波及しないようにするためである
- `docs/spec/`、`docs/design/`、`docs/external/`、`docs/research/` は `docs/user-guide/` に依存しない

書き方は次の規則に従います。

- **主題から始める**：各ドキュメントは、読者とそのドキュメントで得られることを一、二文で述べて始める。GATES とは何かは `overview.md` に一度だけ書き、他のドキュメントで繰り返さない
- **リポジトリポリシーを適用するデプロイを前提に書く**：ユーザーガイドは、リポジトリポリシーの適用を推奨し、適用するデプロイの動作を本筋として書く。適用しないデプロイで変わることは `without-policy-enforcement.md` にだけ書き、他のドキュメントは、適用するかを決める箇所（`overview.md` の制約、`deployment.md` の変数）と、適用しないデプロイで危険が増える箇所に案内を置く。どのドキュメントにも両方の動作を書くと、読者は自分のデプロイに関係のない記述を読み分けることになるためである
- **用語の説明は一か所**：どの役割の読者も使う概念名の平易な説明は、`overview.md` の用語の節に一度だけ置き、他のドキュメントは説明を繰り返さずに概念名を使う。運用者だけが使う概念名（Installation、Audience、鍵素材、使用中の鍵、配布物、Attestation など）は、運用者が最初に読む `deployment.md` か、その語を主題にするドキュメント（鍵の更新なら `rotate-key.md`）の、初めて使う箇所で一度だけ説明する。運用者でない読者が、使わない語を読まずに済むようにするためである。概念名を使うことは、説明を置くドキュメントへの依存に数えない。概念名が変わるときは、`domain.md` に合わせてすべてのドキュメントを直すことになり、依存に数えても確かめる範囲は変わらないためである
- **本筋と例外を分ける**：多くの読者が通る作業は、リンク先を読まずに完了できるように書く。一部の読者だけが通る作業（環境によって要る作業、途中で止まったときの扱い）は、ドキュメントの末尾の節か、リファレンスに置き、本筋には案内の一文だけを残す
- **参照は作業に要る箇所にだけ**：本文中の他の節や他のドキュメントへの参照は、読まないと作業を誤るか進められない箇所と、例外への案内に限る。すぐ前後の節や目次で分かる位置は参照しない。指すときも、節の番号より対象の名前（「最小のワークフロー」など）で書く。補足や詳細への案内は、本文に挟まずドキュメントの末尾の References に置く。参照が多いと、読者がどれを読むべきか判断できず、本筋を見失うためである
- **一つの話題は一つのドキュメント**：同じ話題を複数のドキュメントで説明しない。説明するドキュメントを一つに決め、他のドキュメントは案内だけを置く
- **安全に関わる注意は目立たせる**：トークンで操作できる範囲と権限を決めるもの、トークンを受け取るジョブの分け方、Action の参照の仕方のように、守らないと被害につながる注意は、但し書きに埋めず、見出しか箇条書きで示す
- **理由は必要な箇所にだけ**：理由は、省くと誤りや危険を招く手順にだけ添える
- **実装の詳細を書かない**：内部の処理、検証のアルゴリズム、読者が操作しない設定の値は書かない。読者が実行して確かめる出力に現れるもの（Plan に現れるリソースの名前など）は書いてよい
- **実行環境で変わる値を書かない**：Docker Action のイメージのビルド時間のように、Runner や回線で変わる値は書かず、ジョブのたびにビルドするといった事実だけを書く。値を書くと、読者の実測と食い違い得るためである
- **検証の有無を書かない**：検証環境で確かめたかどうかの注記は書かない。根拠は `docs/research/` が持つ。公式ドキュメントか GATES の設計に基づく事柄は、注記を添えずに書き、どちらにも基づかない推測は書かない。確かめていないことが導入の判断を変えるとき（たとえば、Organization を許可オーナーにした構成）に限り、`overview.md` の制約として一度だけ書く

`docs/user-guide/` の中の依存は、次の向きを基準にします。

```mermaid
flowchart TD
    overview["overview.md"] --> security["security-considerations.md"]
    overview --> without["without-policy-enforcement.md"]
    deployment["deployment.md"] --> security
    deployment --> overview
    deployment --> verify["verify-release.md"]
    deployment --> import["import-key-material.md"]
    deployment --> usage["workflow-usage.md"]
    deployment --> trouble["troubleshooting.md"]
    deployment --> troubleop["troubleshooting-operator.md"]
    deployment --> reference["action-reference.md"]
    deployment --> protected["protected-repositories.md"]
    deployment --> without
    deployment -->|後の作業の案内に限る| operations
    rotate["rotate-key.md"] --> import
    rotate --> deployment
    usage --> security
    usage --> overview
    usage --> trouble
    usage --> reference
    trouble --> reference
    troubleop --> trouble
    troubleop --> import
    troubleop --> reference
    troubleop --> policy
    operations["operations.md"] --> deployment
    operations --> verify
    operations --> rotate
    operations --> troubleop
    operations --> security
    operations --> stop["stop-issuance.md"]
    operations --> protected
    operations --> audit["audit-records.md"]
    operations --> without
    stop --> rotate
    deployment --> policy["repository-policy.md"]
    operations --> policy
    security --> policy
    security --> protected
    security --> audit
    security --> without
    policy --> reference
    protected --> policy
    protected --> reference
    protected --> audit
    protected --> troubleop
    audit --> troubleop
    without --> policy
    without --> protected
    without --> audit
```

図にないドキュメントを加えるときや、図と逆向きの依存を足すときは、先にこの図を変更します。

`deployment.md` と `operations.md` は、図で唯一の相互依存です。
`deployment.md` から `operations.md` への依存は、デプロイを終えた運用者に後の作業の在りかを示す、主題だけを添えたファイル単位のリンク一つに限ります。
節へのリンクや手順の内容を書かなければ、`operations.md` の節や手順を変えても `deployment.md` を直す必要がないためです。
`without-policy-enforcement.md` は、`overview.md`、`security-considerations.md`、`deployment.md`、`operations.md` に依存しません。
これらが `without-policy-enforcement.md` に依存するため、逆向きに依存すると相互依存になります。
`stop-issuance.md` は、特定のリポジトリへの発行を止めるのに要る書式を自分で持ち、`protected-repositories.md` に依存しません。
悪用が疑われるときに、ほかのドキュメントを開かずに止められるようにするためです。
`troubleshooting.md`、`troubleshooting-operator.md`、`security-considerations.md`、`protected-repositories.md` は、`operations.md` と `stop-issuance.md` に依存しません。
`operations.md` はこれらに依存するため、逆向きに依存すると相互依存になります。
`stop-issuance.md` に依存すると、停止の手順を変えるたびにこれらも直すことになります。
`stop-issuance.md` の手順で止めた発行を、運用者が障害と取り違えないよう、`troubleshooting-operator.md` には意図した停止かを確かめる但し書きを書きます。

`docs/user-guide/ja/` には日本語のドキュメントを、`docs/user-guide/en/` にはその英語訳を、同じファイル名で置きます。
本節がファイル名だけで示すドキュメントは、`docs/user-guide/ja/` のドキュメントです。
`docs/user-guide/` 直下の `README.md` には、両方のドキュメントの一覧を載せます。
一覧は `ja/README.md`、`en/README.md` と重複するため、ドキュメントを加えるか主題を変えるときは、三つの `README.md` を同じ変更で直します。
英語訳は、訳す元のドキュメントと同じ構成と内容を保ち、本節の依存と書き方の規則には、訳す元と同じファイル名のドキュメントとして従います。
訳す元を変更するときは、同じ変更で英語訳も直します。
記述が食い違うときは、訳す元を正とします。

`troubleshooting.md` はワークフロー利用者が自分で直せる失敗を、`troubleshooting-operator.md` は運用者が監査記録とログから調べる失敗を扱います。
`troubleshooting-operator.md` は、ワークフロー利用者に伝える直し方を `troubleshooting.md` から引くため、`troubleshooting.md` に依存します。
`troubleshooting.md` は `troubleshooting-operator.md` に依存しません。
ワークフロー利用者は、運用者に伝えるところまでで作業を終えるためです。
`troubleshooting-operator.md` は、`protected-repositories.md` と `audit-records.md` にも依存しません。
これらが `troubleshooting-operator.md` に依存するため、逆向きに依存すると相互依存になります。

### 2.9 docs/external/

GATES が従う外部仕様を、規定として整理して保持します。
`docs/research/` が外部仕様を調査して取得した値の記録であるのに対し、`docs/external/` はそれらと公式資料を根拠に、外部仕様を規定として整理したものです。
`docs/spec/` は GATES の判断が変わると変わりますが、`docs/external/` は外部仕様が変わったときか、読み違いを直すときにだけ変わります。
変更のきっかけが異なるため、`docs/spec/` とディレクトリを分けます。

| ディレクトリ | 責務 | 依存してよい範囲 |
|---|---|---|
| `standards/` | JWT / JWS / JWK / OpenID Connect の標準仕様の規定 | 標準仕様のドキュメント |
| `github/` | GitHub の仕様 | `docs/research/github/`、GitHub の公式ドキュメント |

- `docs/external/` は、GATES の他のドキュメントに依存しない。`docs/spec/` や `docs/design/` に依存すると、規定を GATES の都合で選んだり読んだりできるようになるためである
- `github/` は、標準仕様との差分を説明するためにも `standards/` に依存しない。GitHub の仕様と標準仕様を比べた結論は、`docs/design/` の側に書く
- `docs/external/` に依存してよいのは、`docs/design/`、`docs/user-guide/`、`formal/` と、他のドキュメントへの依存を一般に認めた `docs/contributing/`、`docs/studies/`、`README.md` に限る。`docs/spec/` からの依存は、必要が生じるまで許可しない

### 2.10 docs/studies/

分析と設計の検討の記録を保持します。
記録は対象のリビジョンに対するもので、現在有効な定義ではありません。

- 対象のリビジョンと、調査した範囲を記録する
- `docs/studies/` は他のドキュメントに依存してよい。分析の対象を指すためである
- `docs/studies/` 以外のドキュメントは `docs/studies/` に依存しない。記録から採用した内容は、責務を持つドキュメントに書く。記録を参照させると、過去の時点の分析が現在の定義として読まれるためである

## 3. Dependencies within docs/design

相互依存をなくせない箇所が残ることは、`architecture.md` からの依存を除いて許容し、その箇所も含めて、`docs/design/` 内の依存は次の向きを基準にします。

```mermaid
flowchart TD
    actions["github-actions.md"] --> rr["request-response.md"]
    actions --> lambda["lambda.md"]
    actions --> infra["aws-infrastructure.md"]
    actions --> security["security.md"]
    lambda --> security
    infra --> security
    security --> architecture["architecture.md"]
    lambda --> domain["domain.md"]
    security --> domain
    actions --> domain
    infra --> domain
    lambda --> claims["oidc-jwt-claims.md"]
    lambda --> signature["oidc-jwt-signature.md"]
    security --> claims
    security --> signature
    actions --> claims
    signature --> claims
    claims --> profile["oidc-jwt-profile.md"]
    signature --> profile
    profile --> domain
    claims --> domain
    lambda --> rr
    rr --> lambda
    lambda --> formats["yaml-formats.md"]
    rr --> formats
    formats --> rr
    rr --> security
    rr --> domain
    rr --> claims
    rr --> signature
    formats --> security
    formats --> domain
    formats --> infra
    strategy["domain-strategy.md"] --> domain
    strategy --> security
    strategy --> claims
    strategy --> signature
    strategy --> rr
    strategy --> infra
    strategy --> actions
    domain -->|アプリケーションの外の案内に限る| strategy
```

依存するときは、次の規則を守ります。

- 定める側のドキュメントを一つに決め、使う側がそこへ依存する。たとえば Lambda の応答形式は `request-response.md` が定め、`github-actions.md` がそれに依存する
- 図と逆向きの依存を足す前に、逆向きの記述を定める側へ移せないか、`domain.md` の概念名で言い換えられないかを確かめる
- 参照先の内容を転記しない
- 同じ参照先への依存は、節の冒頭など少数の箇所に集める。文中に散らすと、参照先の変更時に確かめる箇所が増えるためである

## 4. Concept Names and domain.md

`domain.md` には、各ドキュメントから抽出してモデリングした概念を定めます。
内容の面では他のドキュメントから影響を受ける一方、概念の名前と意味の面では他のドキュメントが `domain.md` に従います。

`domain.md` の依存は、次のように扱います。

- `docs/spec/`、`docs/external/`、`docs/research/` には `docs/design/` の他のドキュメントと同じ範囲で依存してよい
- `docs/design/` の他のドキュメントへの依存は、抽出元を示す根拠の表記と References に限る。例外として、Bounded Context の節から、アプリケーションの外の領域の前提と契約を定める `domain-strategy.md` の Preconditions and Contracts を案内する
- 本文の定義やルールは `docs/design/` の他のドキュメントを読まずに理解できるようにする。概念と実装の対応のような、他のドキュメントの責務に当たる記述は、そのドキュメントに書き、そのドキュメントが `domain.md` に依存する
- `domain.md` は Lambda のアプリケーションのモデルだけを持つ。入口制御、利用者接点、鍵管理のようなアプリケーションの外の領域の構成と語は `architecture.md` に、Docker Action の振る舞いは `github-actions.md` に、信頼境界は `security.md` に、鍵の管理は `aws-infrastructure.md` に書く

概念名の適用範囲はドキュメントによって異なります。

| 対象 | 概念名の扱い |
|---|---|
| `architecture.md` 以外の `docs/design/`、コード、`formal/` | `domain.md` の概念名を使う |
| `CONSTITUTION.md`、`architecture.md`、`requirements.md`、`acceptance-criteria.md`、`scope.md` | `domain.md` の概念名を使う。ただし `domain.md` を参照しない |
| `docs/external/`、`docs/research/` | 外部仕様の用語を使う。`domain.md` の概念名を持ち込まない |
| `docs/user-guide/` | `domain.md` の概念名を使い、[§2.8](#28-docsuser-guide) が定める一か所で一度だけ平易な説明を添える（例：「許可オーナー：GATES がトークンを発行してよいと設定した GitHub のアカウント」）。`domain.md` へのリンクは求めない |

コードでは、概念の英語名から空白を除いた形（Token Request を TokenRequest に）を型名と関数名にし、`domain.md` との整合はこの対応で確かめます。
package 名が概念名の一部を表すときは、型名からその部分を除きます（Revocation Outcome を revocation package の Outcome に、Signature-Verified Claims Set を claimsset package の SignatureVerified に、Success Response を response package の Success にするなど）。
Lambda のコードに現れる OIDC JWT は GATES 用 OIDC JWT だけのため、型名と package 名から GATES を除きます（Unverified GATES OIDC JWT を oidcjwt package の Unverified にするなど）。
Docker Action のコードは、Lambda と受け渡す値（成功応答など）に `domain.md` の概念名を使い、Docker Action の中だけで扱う語（Invoke の結果、通信の失敗、要求用トークン、AWS 一時認証情報など）に `github-actions.md` と `architecture.md` の英語名を使います。

外部仕様の用語と概念名の対応は、`docs/design/` の側に書きます。

概念名の変更に伴う `CONSTITUTION.md`、`architecture.md`、`requirements.md`、`acceptance-criteria.md`、`scope.md` の語の置き換えは、`CONSTITUTION.md` が他のドキュメントに依存しないという規則と、`docs/spec/` が `docs/design/` に依存しないという規則と、`architecture.md` が `docs/design/` の他のドキュメントに依存しないという規則の例外です。
例外は語を揃えるだけの変更に限ります。
要求や受け入れ条件の内容まで変わるなら、`domain.md` の都合でそれらを変えることになるため、`requirements.md` や `acceptance-criteria.md` の変更として別に判断します。

## 5. Source of Truth

記述が食い違ったときに正とするドキュメントは、扱う内容によって決まります。

| 内容 | 正とするもの | 従う側 |
|---|---|---|
| 外部仕様の事実 | 外部仕様そのもの | リポジトリ内のすべてのドキュメント |
| 存在理由、解決する問題、提供価値、設計上の判断原則、目的の境界 | `CONSTITUTION.md` | `requirements.md`、`scope.md`、`docs/design/`、`docs/user-guide/` |
| GATES が満たす要求 | `requirements.md` | `acceptance-criteria.md`、`scope.md`、`docs/design/`、`docs/user-guide/` |
| 現在のスコープ、将来取り込む想定の機能、対象外とする範囲 | `scope.md` | `docs/design/`、`docs/user-guide/` |
| 受け入れ条件 | `acceptance-criteria.md` | `docs/design/`、テスト、`formal/` |
| コンポーネントの全体構成と処理の流れ、Lambda のアプリケーションの外の Bounded Context と、そこでの語の意味 | `architecture.md` | `docs/design/` の他のドキュメント、`docs/user-guide/` |
| Lambda のアプリケーションの概念の名前と意味 | `domain.md` | `requirements.md`、`acceptance-criteria.md`、`scope.md`、`docs/design/` の他のドキュメント、`docs/user-guide/`、コード、`formal/` |
| Subdomain、戦略的な分類、中核的な知識の位置づけ | `domain-strategy.md` | `docs/design/` の他のドキュメント |
| GATES 用 OIDC JWT の Claim・JOSE・JWK の受理条件 | `oidc-jwt-profile.md`、`oidc-jwt-claims.md`、`oidc-jwt-signature.md` | `docs/design/` の他のドキュメント、`docs/user-guide/`、コード |
| Docker Action の入出力と処理手順 | `github-actions.md` | `docs/user-guide/`、コード |
| 運用者の手順（デプロイ、鍵素材のインポート、鍵の更新、配布物の検証） | `docs/user-guide/` | `docs/contributing/` |

外部仕様の事実は GATES の文書では決められないため、事実と食い違う要求は `requirements.md` の側を直します。
`domain.md` の定義が要求の内容と食い違うときも、`domain.md` の側を直します。
受け入れ条件が要求と食い違うときは、受け入れ条件は要求への適合を判定するためのものなので、`acceptance-criteria.md` の側を直します。
`docs/user-guide/` は、`docs/spec/` と `docs/design/` が定めた振る舞いを利用者に向けて説明します。
振る舞いの記述が食い違うときは、`docs/user-guide/` の側を直します。

正とするドキュメント自体に誤りがある可能性は残ります。
食い違いを見つけたら、機械的に合わせず、正とするドキュメントの記述が根拠に照らして正しいかを確かめてから、誤っている側を直します。
