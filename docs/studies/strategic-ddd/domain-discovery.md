# Domain Discovery

Strategic DDD の導入にあたって行った Problem Space Analysis の記録です。
調査した範囲、得た知識の根拠、Subdomain の分割と分類で比べた候補、未解決の問いを残します。
本ドキュメントは対象のリビジョンに対する分析の記録であり、現在有効な定義ではありません。
分析から導いた Subdomain、戦略的な分類、中核的な知識は [Domain Strategy](../../design/domain-strategy.md) にまとめます。

## Basis

| 項目 | 内容 |
|---|---|
| 対象のリビジョン | `9f6c531f718d1f6db0c394b6cc3a9dd5d6f99732` |
| 分析の目的 | 現在の問題領域を実装の構造から独立して理解し、ドメインモデルとソフトウェア構造の理想像を描くための基準を得る |
| 対象外 | 将来の提供価値と新機能の探索（[Scope](../../spec/scope.md) の Deferred Capabilities を含む）、ソースコードの変更 |

調査した情報源と、読んだ範囲は次のとおりです。

| 情報源 | 読んだ範囲 |
|---|---|
| [Constitution](../../CONSTITUTION.md)、[Requirements](../../spec/requirements.md)、[Scope](../../spec/scope.md) | 全文 |
| [Domain Model](../../design/domain.md)、[Security Design](../../design/security.md)、[System Architecture](../../design/architecture.md)、[OIDC JWT Profile](../../design/oidc-jwt-profile.md) | 全文 |
| [Documentation Policy](../../contributing/docs-policy.md)、[GATES Overview](../../user-guide/ja/overview.md) | 全文 |
| [Acceptance Criteria](../../spec/acceptance-criteria.md)、[Traceability Policy](../../contributing/traceability.md) | 冒頭だけ |
| `docs/design/` のほかの文書、`docs/user-guide/` の鍵の更新と配布物の検証、[Release](../../contributing/release.md)、`formal/` の README | コードとの照合に要る箇所 |
| Lambda のコード（`main.go`、`internal/`） | 本体の全体。テストはケースの名前と一部の本文 |
| Docker Action のコード（`actions/issue-token/`）、`terraform/`、リリースのワークフロー | 本体の全体。テストは見出し |
| `docs/external/`、`docs/research/` | 直接は読まず、設計文書が引く条項を通じて参照した |

テスト、形式モデル、Terraform は実行していません。
コードの調査は、文書に根拠のない条件と、文書と食い違う振る舞いを探すことに絞りました。

## Purpose and Scope

存在理由、解決する問題、提供価値、判断原則、目的の境界は Constitution が、関係者の責任と要求は Requirements が、現在の範囲と対象外は Scope が定めており、分析の基準として足りています。
新しい憲章や要求は作成していません。

Constitution と現在の提供能力を比べて、次の一点を見つけました。

- **アクセスされる側のリポジトリの管理者の価値**：Requirements は、アクセスされる側のリポジトリの管理者を関係者に挙げ、リポジトリポリシーで自分への要求を決められるようにしている。Constitution の Value Proposition が挙げる受益者は、ワークフロー利用者と GATES 運用者だけである。GATES 運用者の価値を「発行の制御を集約」と書く一方で、リポジトリポリシーは制御の一部をアクセスされる側へ分けている

この点は現在の提供能力についての記述の不足であり、新しい提供価値の探索ではありません。
Constitution の Value Proposition に、アクセスされる側のリポジトリの管理者の価値を加え、GATES 運用者の価値を、発行できる範囲の上限の管理の集約と書き直しました（[Decisions](#decisions)）。

## Modeling Scope

問題領域はシステムの全体で見渡し、モデルを設計する対象は Lambda で動くアプリケーションに絞ります（[Decisions](#decisions)）。
判定の規則が Lambda のアプリケーションに集まり、署名鍵の保管や Lambda を呼び出すための AWS の認証は、システムの構成では重い判断でも、アプリケーションから見れば、署名を返す外部の能力と、呼び出しの前に済んでいる条件にすぎないためです。

識別した領域は、次の三つに分けます。

| 扱い | 領域 |
|---|---|
| 深いモデルを設計する | 委譲の認可、発行と照合 |
| アプリケーションの中で、必要十分なモデルにとどめる | 呼び出し元の確定、署名付きトークンの検証、追跡と診断 |
| モデルを設計せず、前提条件と境界の契約として扱う | 入口制御、署名の提供、利用者接点、配布物 |

「アプリケーションの外の領域を扱わない」を意味しません。
外の領域を落とすと、Invoke の契約とエラーコード、失効の分担、主体の形式という GitHub の仕様への共通の依存のように、アプリケーションの境界にある知識の置き場がなくなるためです。
As-Is Analysis 以降の調査の対象は、Lambda のアプリケーションのコードと、この境界の契約に絞ります。

## Actors and Activities

問題領域の活動を、主体と対象の関係で整理します。
主体の定義は Requirements の Stakeholders and Responsibilities に従います。

| 場面 | 活動 |
|---|---|
| トークンを得て使う | ワークフロー利用者が、対象と権限を明示して要求する。GATES が呼び出し元を確かめ、上限と突き合わせ、GitHub から得たトークンを照合して返す。利用者は同じジョブの後続のステップで使い、ジョブの終了時に利用者接点が失効を試みる |
| デプロイの上限を決める | GATES 運用者が、許可オーナー、発行上限、保護対象の一覧、リポジトリポリシーの適用を、レビューと Plan を経る設定として決める |
| 自分のリポジトリへの要求を決める | アクセスされる側のリポジトリの管理者が、許可 Caller と権限の上限をリポジトリポリシーに書く |
| GitHub 側の上限を決める | GitHub App / オーナーの管理者が、GitHub App の権限と Installation の対象を決める |
| 鍵を保管し、切り替える | GATES 運用者が、鍵素材をインポートし、発行を止めずに鍵を更新し、GitHub App / オーナーの管理者が旧 Private Key を失効させる |
| 悪用を止める | GATES 運用者が、発行か署名を止め、鍵の更新を通じて再開する |
| 何が起きたかを調べる | GATES 運用者が、相関 ID から監査記録をたどり、ワークフロー実行と AWS 側の記録へつなげる。ワークフロー利用者が、失敗の注釈から直す担当を知る |
| 改名と作り直しに追従する | リポジトリかオーナーの名前が変わるか、リポジトリが作り直されたとき、上限を書いた主体が、保護対象の一覧かリポジトリポリシーを GitHub の現在の状態に合わせる |
| 配布物を確かめて更新する | GATES 運用者が、配布物の出所を確かめてデプロイし、ワークフロー利用者が Action を commit SHA で参照する |

## Nature of Extracted Conditions

文書とコードから抽出した条件を、性質で分けました。
性質ごとの代表例と、後続の活動での扱いを示します。

| 性質 | 代表例 | 扱い |
|---|---|---|
| ドメインルール | 全件成立、条件を加えるだけの上限、Claim の条件の完全一致と必須の 2 つの Claim、不変 ID による同定、照合を通ったトークンだけの返却 | Domain Strategy の中核的な知識として蒸留した |
| 外部制約 | 標準仕様の JWT の検証、GitHub の主体の形式、発行 API の 500 件の上限、Installation Access Token の有効期限 | `docs/external/` を正本とし、分析では出所ごとに Subdomain を分けた |
| 内部の方針 | Fail Closed、許可権限を列挙して固定する、欠落に既定値を置かない、GATES が Claim の値と権限名の意味を解釈しない | Constitution の Design Principles に根拠がある。意味を解釈しない方針は、中核的な知識の限界として明示した |
| 設計判断 | 事前認可と発行許可の確定の二段、ポリシー読み取りトークンを `single_file:read` で得る、対象の件数の上限 10 件、認証と入口制御の独立 | As-Is Analysis と To-Be Design で妥当性を評価する |
| 実装の都合 | 各種のタイムアウトと応答サイズの上限、Lambda の環境変数の大きさ、YAML を解析する前の文字列の走査 | As-Is の情報として扱う |
| 誤った振る舞いの疑い | [Discrepancies](#discrepancies-between-documents-and-behavior) に挙げる | 訂正の要否を後続の活動で判断する |

## Findings on Foundational Concepts

Domain Model の語を、問題領域の理解に照らして確かめ、次の点を見つけました。
どれも現在の定義の誤りではなく、To-Be Design で語とモデルを決めるときの材料です。

- **「Caller が許可 Caller に当たる」の主語**：Caller は Owner ID と Repository ID で識別する値で、許可 Caller に当たるかは Caller ではなく署名検証済みの Claims Set で判定する（Domain Model の Request and Decision）。Claim の条件にブランチや Environment を書けば、同じ Caller でも当たる要求と当たらない要求がある。許可の単位は Caller より細かく、その単位を指す概念に名前がない
- **同じ事実の三つの表現**：要求を出したジョブを表す値として、ワークフロー起動属性（監査）、署名検証済みの Claims Set（監査）、文字列の Claim の集合（認可）がある。用途で分けているが、どれも同じ JWT の Claim から作る
- **「発行」の二つの主語**：発行処理、発行要求、発行許可の「発行」は GATES の行為を指し、発行 API、発行結果の「発行」は GitHub の行為を指す。トークンを作るのは GitHub で、GATES は仲介して確かめる
- **「保護対象」の範囲**：保護対象は、GATES 運用者が一覧に指定したリポジトリだけを指す。リポジトリポリシーを適用するデプロイでは、保護対象でないリポジトリもリポジトリポリシーで守られるため、語の印象より狭い。保護対象に固有なのは、リポジトリポリシーの書き換えでも越えられない上限を、運用者が置くことである
- **上限を表す四つの概念**：GitHub App の権限、許可権限、発行上限、権限の上限は、決める主体と変更の経路が異なる上限として同じ形をしている。Domain Model は対ごとに違いを説明しており、四つを並べた説明は Domain Strategy に置いた
- **空文字列の二つの扱い**：値が空文字列の Claim を、ワークフロー起動属性では欠落として扱い、Claim の条件の照合では空文字列という値として扱う。後者は [YAML Formats](../../design/yaml-formats.md) だけが書く
- **基礎概念の正本の位置**：概念の名前と意味の正本は `docs/design/` の Domain Model で、Constitution と `docs/spec/` はその語を参照せずに使う（Documentation Policy の Concept Names and domain.md）。要求の理解に要る語の意味が、設計文書の側で決まる形になっている

## Discrepancies between Documents and Behavior

文書の規定とコードの振る舞いが食い違う箇所です。
どれもコードを読んで確かめた範囲で、実行はしていません。

| 対象 | 文書 | コード | 影響 |
|---|---|---|---|
| Claim の条件の値に書ける文字 | Claim の条件の名前と値に文字種を求めない（Domain Model の INV-016、INV-017、YAML Formats） | `internal/strictyaml/text.go` は、コメントの外に `!` を含む行を、引用符の中かどうかを見ずに明示的なタグとして拒否する | `ref: "refs/heads/fix!"` のような条件を書いた文書は全体が不正になる。保護対象の一覧では初期化の失敗、リポジトリポリシーでは有効なリポジトリポリシーがない扱いになる。拒否の側に倒れる |
| 利用者接点の失敗の注釈 | `##[` を含む値を書かない（[GitHub Actions Design](../../design/github-actions.md) の Failure Output）。同じ節は、OIDC JWT の取得の `4xx` と `5xx` の応答本文の先頭を書くとも定める | `##[` を除くのは Lambda の応答を読む処理だけで、OIDC JWT の取得の応答本文の先頭を注釈に入れる経路には見当たらない | 文書の二つの規定が両立していない |
| 鍵管理の語 | 署名に使う鍵を「使用中の鍵」と呼び、KMS の状態の有効と区別する | `terraform/kms.tf` と Terraform のテストのコメントは「有効な鍵」と書く | 語の不一致 |
| Attestation の対象 | ビルドの手順に紛れ込んだ処理は、任意の digest に署名できない（Release） | Attestation のジョブは、ビルドのジョブが Output に書いた digest に署名する | ビルドのジョブが決めた digest が署名される。文書の記述が保証より広く読める |
| 発行上限の重複 | INV-015 は、空と許可権限の外だけを挙げる | 同じ組の重複も拒否する。根拠は [Lambda Design](../../design/lambda.md) にある | 不変条件の記述の粒度が、保護対象の一覧（INV-016）と異なる |
| 呼び出しの誤りの分類 | 認可拒否は、利用者が要求を直す失敗である（Domain Model の Failure Kinds） | `internal/authz` は、リポジトリポリシーの適用と呼んだ操作の不一致のような内部の誤りを、認可拒否として返す | 通常は到達しない。到達すると、監査記録では利用者の要求が許可外だったように見える |

次の点は確かめられていません。

- `internal/strictyaml/text.go` は、引用符の中の空白と `#` をコメントの始まりと読むため、その後ろの `!` を見逃す。コードのコメントは、そのような文書は値の文字種に合わずに別の理由で拒否されるとするが、文字種を求めない Claim の条件の値には、この前提が当たらない。明示的なタグを見逃す文書を実際に作れるか、認可に影響するかは確かめていない

## Decomposition Candidates

Subdomain の分割で比べた候補と、採った判断です。

| 論点 | 候補 | 判断と理由 |
|---|---|---|
| 認可と照合 | 一つの Subdomain にする。二つに分ける | 分ける。認可は GATES の中の値で渡してよいかを決め、照合は GitHub の応答が決めたとおりかを確かめる。問いと、変わる契機（認可の粒度の見直しと、GitHub の振る舞いの変化）が異なる。保護対象の同定は両者にまたがるため、対として扱う知識に挙げた |
| 入口制御 | 独立した Subdomain にする。呼び出し元の確定に含める。前提条件にする | 前提条件にする。IAM Role の引き受けの条件と Caller の確定は、主体の先頭が許可オーナーの不変 Owner ID を示すという同じ GitHub の仕様に依存するが、入口制御はアプリケーションが関与しない AWS の認証であり、モデルを設計する対象の外にある。共通の依存は、境界の契約に書く |
| JWT の検証 | 呼び出し元の確定に含める。標準仕様に沿う検証を分ける | 分ける。標準仕様に沿う検証は多くの製品に共通し、GitHub の Claim の意味とは出所も変わる契機も異なる。分類も異なる |
| 保護対象の一覧とリポジトリポリシー | 別の Subdomain にする。委譲の認可に含める | 含める。決める主体と変わる契機は異なるが、許可 Caller の形と照合の規則を共有し、どちらも同じ問いに答える。違いは、上限を決める主体の重なりとして委譲の認可の中で表す |
| リポジトリポリシーの取得 | 委譲の認可に含める。発行と照合に含める | 何をどこから読み、読めないときにどう扱うかは委譲の認可に、読むためのトークンの取得と照合、読んだリポジトリの同定は発行と照合に置く |
| 失効 | 独立した Subdomain にする。利用する Subdomain に含める | 含める。照合に失敗したトークンとポリシー読み取りトークンの失効は発行と照合に、ジョブの終了時の失効と失敗時の失効はトークンの受け渡しに置く。GitHub API の操作は同じだが、試みる理由と結果の残し方が異なる |
| 固定設定 | 独立した Subdomain にする。値を使う Subdomain に含める | 含める。認可の上限の値は委譲の認可に、Audience は呼び出し元の確定に属し、署名鍵は署名の提供の前提として現れる。設定の読み込みと環境変数は実現手段である |
| GitHub の振る舞いの調査 | 独立した Subdomain にする。各 Subdomain の前提にする | 前提にする。調査は設計の時点の活動で、得た事実は各 Subdomain の規則の根拠になる。保証されていない振る舞いを拒否に倒す方針は、複数の Subdomain が共有する知識に挙げた |
| 鍵の保管、利用者接点、配布物の検証 | Subdomain にする。前提条件にする | 前提条件にする。どれも活動と規則を持つが、アプリケーションの外で実現し、アプリケーションには、署名の依頼、Invoke の契約、デプロイされたコードの出所として現れるだけである |
| 追跡と診断 | 監査と失敗の伝達を別にする。一つにする | 一つにする。どちらも、発行処理の結果を、読む主体に応じて見せる値を選んで伝える |

HTTP 通信、JSON と YAML の解析、Terraform、Lambda の実行環境は実現手段であり、Subdomain にしていません。

## Classification Candidates

分類で判断が分かれ得た Subdomain と、採った判断です。

| Subdomain | 候補 | 判断と理由 |
|---|---|---|
| 鍵の保管 | Core Domain。Supporting Subdomain。分類せず前提条件にする | 前提条件にする。Private Key を渡さないことは存在理由そのものだが、取り出せない鍵と署名の限定は AWS KMS と IAM が提供し、アプリケーションは署名を依頼するだけである。独自の規則が集まるのは、渡す範囲を決めて確かめる側である |
| 呼び出し元の確定 | Core Domain。Supporting Subdomain | Supporting Subdomain。Constitution は認証を中核機構に挙げるが、それは正確さを求める対象の指定であり、独自の提供価値の源泉の指定ではない。認可へ渡す値は Caller と署名検証済みの Claims Set に限られる |
| 署名付きトークンの検証 | Supporting Subdomain。Generic Subdomain | Generic Subdomain。現在も確立されたライブラリを使い、GATES の規則は標準仕様との関係（従う、狭める）で書かれている |
| 発行と照合 | Core Domain。Supporting Subdomain | Core Domain。照合がなければ、範囲外のトークンを返さないことが GitHub の応答の振る舞いに依存する。保護対象とリポジトリポリシーの保護も、照合と組で初めて成り立つ |

分類が変える後続の判断は、Domain Strategy の Strategic Classification に書きました。

## Decisions

分析の途中で、プロジェクトの所有者が次の判断を下しました。

| 判断 | 内容 | 反映先 |
|---|---|---|
| モデルを設計する対象 | Lambda のアプリケーションに絞る。独自のモデルを育てる対象は委譲の認可と発行と照合とし、呼び出し元の確定、署名付きトークンの検証、追跡と診断は薄く保つ。入口制御、署名の提供、利用者接点、配布物は前提条件と境界の契約として扱う | Domain Strategy |
| Constitution の Value Proposition | アクセスされる側のリポジトリの管理者の価値を加え、GATES 運用者の価値の記述を直す | Constitution |
| Domain Strategy の採用 | 継続的に維持する文書として採用する | Domain Strategy、Documentation Policy |

## Open Questions

| 問い | 影響する判断 | 状態 |
|---|---|---|
| Domain Model のうち、アプリケーションの外の領域の記述（入口制御、利用者接点、鍵管理の Bounded Context、発行の判定に現れない資格情報、鍵の更新の操作）を、どの文書へ移すか | Domain Model をアプリケーションのモデルに絞るときの、文書の責務の分け方 | To-Be Design で移す先を決め、Migration Planning で実施の単位にする。プロジェクトの所有者の条件として、外の領域の記述は削除せず、責務を持つ文書へ移す。移した後に、Domain Model から除いた記述が移した先にすべてあることを確かめる |
| Claim の条件の値に `!` を書けない制限を、規則の側に書くか、実装の側で直すか | 「Claim の条件の値に文字種を求めない」という規則の成否 | Gap Analysis で扱う |
| 許可の単位を指す概念に名前を与えるか。ワークフロー起動属性、署名検証済みの Claims Set、文字列の Claim の集合の関係をどう表すか | 委譲の認可と呼び出し元の確定の間で受け渡す値 | To-Be Design で扱う |
| 概念の名前と意味の正本を、要求が依存してよい位置に置くか | 用語集と Domain Model の責務の分け方 | To-Be Design と成果物の構成で扱う |
| 明示的なタグの見逃しが実際に起こり、認可に影響するか | YAML の受理範囲の安全性 | [As-Is Analysis](as-is-analysis.md) でコードを読み、読み取りがタグを参照しないため判定に影響しないと推論した。実行では確かめていない |

## Reflection of Results

| 成果 | 反映先 | 状態 |
|---|---|---|
| Subdomain、前提条件と境界の契約、戦略的な分類、中核的な知識 | [Domain Strategy](../../design/domain-strategy.md) | 採用した |
| 提供価値の記述の不足 | [Constitution](../../CONSTITUTION.md) の Value Proposition | 反映した |
| Domain Strategy と `docs/studies/` の責務と依存してよい範囲 | [Documentation Policy](../../contributing/docs-policy.md) | 反映した |
| 文書と振る舞いの食い違い | 本ドキュメント | 後続の活動で訂正の要否を判断する |

Domain Model の絞り込みは、まだ行っていません。
[Open Questions](#open-questions) の条件に従い、移す先を決めてから行います。
