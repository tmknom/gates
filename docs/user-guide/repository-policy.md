# Repository Policy

GATES のトークンで操作されるリポジトリの管理者に向けて、どのワークフローにどの権限を許すかを決めるリポジトリポリシーの書き方と、許す前に知っておくことを示します。
リポジトリポリシーが効くのは、運用者がリポジトリポリシーを適用する設定でデプロイした GATES だけです。
適用しているかは、運用者に確かめます。

## 1. What the Repository Policy Decides

リポジトリポリシーを適用するデプロイでは、GATES はリポジトリへの要求のたびに、そのリポジトリのリポジトリポリシーを読みます。
要求したジョブがリポジトリポリシーの許可 Caller の Claim の条件を満たし、その許可 Caller に許した権限の範囲で要求したときだけ、そのリポジトリを含むトークンを発行します。

- **ファイルがなければ、どの Caller にも発行しない**：リポジトリポリシーを置いていないリポジトリを含む要求は、どのワークフローからでも拒否される。リポジトリ自身のワークフローが自分のリポジトリを要求する場合も同じである
- **ほかの設定を越えない**：リポジトリポリシーで許しても、GitHub App の権限、発行上限、インストール対象、運用者の保護対象の一覧が許さない要求は通らない
- **一つでも許されなければ全体を拒否する**：複数のリポジトリを一度に要求したとき、どれか一つのリポジトリポリシーが許さなければ、要求全体が失敗する
- **変えても、発行済みのトークンは失効しない**：許可 Caller を外しても、権限を狭めても、それまでに発行されたトークンは、Action がジョブの終わりに試みる失効が成功するか、期限（発行から 1 時間）が来るまで、発行したときの権限で使える

## 2. Writing the File

既定ブランチのリポジトリ直下の `gates.yaml` に置きます。
既定ブランチに入った後の要求から効きます。
ほかのブランチのファイルと、`gates.yml` のようにほかの名前のファイルは読まれません。

次の例は、`tmknom/deploy-tools` のリポジトリのワークフローに、`contents:read` と `pull_requests:write` までを許します。

```yaml
version: v1alpha1
policy:
  # 共通のビルド基盤
  - claims:
      repository_id: "100"
      repository: tmknom/deploy-tools
    permissions:
      contents: read
      pull_requests: write
```

どの Caller にも許可しないときは、`policy` を空にします。
空のファイルは不正として扱われ、結果は同じく拒否ですが、誤りと見分けられるように `policy: []` と書きます。

```yaml
version: v1alpha1
policy: []
```

| キー | 書くもの |
|---|---|
| `version` | 書式のバージョン。`v1alpha1` と書く |
| `policy` | 許可 Caller の列。`[]` は、どの Caller にも許可しないことを示す |
| `claims` | 許可 Caller の Claim の条件。Claim の名前をキー、一致させる値を値にして書く。`repository_id` と `repository` は必ず書く |
| `permissions` | その許可 Caller に許す権限の上限。権限名をキー、許す最も高い水準を値にして、1 組以上書く |

GATES が書式を変えるリリースでは、リリースノートの Upgrade notes が新しい `version` の値と書き換え方を示し、そのリリースに更新された後は、書き換えていないファイルは不正として扱われます。

### 2.1 Claim Conditions

`claims` の組のすべてが、要求したジョブの OIDC JWT の Claim と一致するときだけ、その許可 Caller が要求に当てはまります。
`repository_id` と `repository` は、要求したジョブのリポジトリを指す必須の条件で、ほかの Claim の条件を足すと、当てはまる要求が狭まります。
Claim の値は、OIDC JWT の文字列と同じに書きます。
パターン、前方一致、大文字小文字の同一視はしません。

- **`repository_id`**：Caller のリポジトリの Repository ID。引用符で囲む
- **`repository`**：Caller のリポジトリの、オーナー名を含む完全名。大文字小文字も GitHub 上の表記と同じに書く
- **ほかの Claim**：GitHub の [OpenID Connect reference](https://docs.github.com/en/actions/reference/security/oidc) にある名前と値で書く。どの Claim が制限として効くかは「Choosing Claims」にある
- **OIDC JWT にない Claim と、値が文字列でない Claim を書いた許可 Caller は、どの要求にも当てはまらない**：名前の書き誤り、ジョブで使わない Claim（Environment を参照しないジョブの `environment` など）、数値の Claim（`exp`、`iat`、`nbf`）がこれに当たる

Caller のリポジトリの Repository ID と完全名は、次のコマンドがこの順に出力します。
画面の表示や記憶から書かず、出力を写します。

```bash
gh api repos/<オーナー名>/<リポジトリ名> --jq '[.id, .full_name] | @tsv'
```

```text
1296269	octocat/Hello-World
```

同じリポジトリを、条件を変えて複数の許可 Caller に書けます。
要求に当てはまった許可 Caller が複数あれば、権限の上限はそれらの和になり、要求した権限のどれもが、当てはまったどれかの許可 Caller の権限の上限に含まれれば許されます。
次の例では、`tmknom/deploy-tools` のどのワークフローも `contents:read` を要求でき、main ブランチのワークフローは `contents:read` と `pull_requests:write` をまとめて要求できます。
main 以外のブランチのワークフローが `pull_requests:write` を要求すると拒否されます。

```yaml
version: v1alpha1
policy:
  - claims:
      repository_id: "100"
      repository: tmknom/deploy-tools
    permissions:
      contents: read
  - claims:
      repository_id: "100"
      repository: tmknom/deploy-tools
      ref: refs/heads/main
    permissions:
      pull_requests: write
```

### 2.2 Rules

書くときは、次を守ります。

- **権限名と水準は [Action Reference](action-reference.md) の「要求できる権限」にあるものにする**：GitHub App の設定画面の表示名（`Pull requests` など）ではなく `pull_requests` のように書く
- **権限名ごとに、必要な最も低い水準を書く**：`write` を書くと、同じ権限名の `read` の要求も許す
- **数字だけの値は引用符で囲む**：`repository_id: "100"` のように書く。`run_attempt` のように、OIDC JWT で数字だけの文字列になる Claim の値も同じで、引用符のない数字は不正になる
- **文字列以外に読めるキーと値は引用符で囲む**：`true`、`yes`、`on`、`null` のような値や、`claims` の `1:`、`true:` のようなキーを引用符なしで書くと不正になる。迷ったら囲む
- **空文字列の Claim は `""` と書く**：`environment: ""` は、値が空文字列の Claim にだけ一致する。値を書かない `environment:` は不正になる
- **アンカーなどの YAML の機能を使わない**：アンカー（`&`）、エイリアス（`*`）、マージキー（`<<`）、タグ（`!!str` など）、同じキーの重複、複数の文書（`---` で区切ったもの）は不正になる
- **`claims` がまったく同じ許可 Caller を 2 回書かない**：キーの順序だけが違うものも重複として不正になる。権限を足すときは、同じ許可 Caller の `permissions` に書く
- **64 KiB に収める**

誤りの種類によって、結果が違います。

- **書式の誤り**：一部でもあると、正しく書いた許可 Caller を含めて全体が無効になり、どの Caller の要求も拒否される。`version` の欠落と、上の規則に反する書き方がこれに当たる
- **Claim の名前か値の誤り**：書式としては正しいため、その許可 Caller が要求に当てはまらなくなるだけで、ほかの許可 Caller は効く。気付きにくいため、「Checking the File」の手順で、書いた条件で発行されるかを確かめる

## 3. Choosing Claims

Claim の条件で要求を絞れるのは、Caller のリポジトリでワークフローを動かせる人が値を決められない Claim だけです。
その人が値を決められる Claim は、条件を満たす要求をその人が作れるため、条件に書いても制限になりません。

### 3.1 Claims That Restrict Requests

次の条件は、ブランチ保護や Environment の保護ルールと組み合わせると、要求を絞れます。

- **`ref`（保護されたブランチ）**：`ref: refs/heads/main` は、そのブランチのワークフローからの要求だけに当てはまる。Caller のリポジトリでそのブランチを保護し、レビューを経たコードだけが入るようにしないと、書き込める人がそのブランチにワークフローを置ける。`pull_request_target` と `workflow_run` で起動したジョブの `ref` も既定ブランチになり、Pull Request を作るだけで起動できる。これらのジョブでは Pull Request のコードを動かさない。要求を絞るなら、`event_name` の条件と組み合わせてこれらのイベントを除く
- **`job_workflow_ref`（このリポジトリの Reusable Workflow）**：Reusable Workflow のジョブでは、`job_workflow_ref` が呼ばれた Reusable Workflow のパスと ref を示す（`tmknom/app/.github/workflows/release.yml@refs/heads/main`）。Caller のリポジトリからこのリポジトリの Reusable Workflow を呼んだときの `@` の後ろは、呼ぶワークフローが `uses` に書いた値で決まり、ブランチなら `refs/heads/<ブランチ>`、タグなら `refs/tags/<タグ>`、commit SHA ならその SHA になる。条件の ref には、このリポジトリで保護したブランチを書く。保護していないブランチを書くと、そのブランチに書き込める人が、検証前の Reusable Workflow を呼ばせられる
- **`job_workflow_sha`**：Reusable Workflow のファイルのコミットの SHA。同じコミットにあるほかのワークフローのジョブにも当てはまるため、`job_workflow_ref` と組み合わせる。Reusable Workflow を変えるたびに直す必要がある
- **`environment`（保護ルールのある Environment）**：Environment の保護ルール（承認者、ブランチの制限）を通ったジョブだけに当てはまる。保護ルールは Caller のリポジトリの管理者が設定し、既定では管理者が保護ルールを迂回できるため、迂回を許さない設定にする。非公開のリポジトリでは、プランによって承認者とブランチの制限を使えず、使えないプランでは `environment` の条件は制限にならない。ワークフローが存在しない Environment を参照すると、保護ルールのない Environment が作られるため、保護ルールのない Environment の名前は制限にならない

`job_workflow_ref` で絞るときは、Reusable Workflow を、トークンで操作されるこのリポジトリに置きます。
Reusable Workflow の中身を変えられるのは、このリポジトリに書き込める人で、リポジトリポリシーを書き換えられる人と同じになるため、信頼する相手を増やさずに、このリポジトリが決めた処理の中でだけトークンを使わせられます。
Reusable Workflow を呼ぶワークフローは、そのジョブにステップを差し込めません。
ただし、Reusable Workflow が `inputs` を `run` にそのまま埋め込むと、呼ぶワークフローが処理を差し込めます。
`inputs` は `env` で渡して、シェルの変数として使います。

非公開のリポジトリの Reusable Workflow をほかのリポジトリから呼べるようにするには、そのリポジトリの Settings → Actions → General の Access で、同じオーナーのリポジトリからのアクセスを許します。
この設定で呼べるのは、同じオーナーの非公開のリポジトリだけです。

### 3.2 Claims That Do Not Restrict Requests

次の Claim は、条件に書いても制限になりません。

- **`pull_request` で起動したジョブの `workflow_ref` と `job_workflow_ref`**：`workflow_ref` は `...@refs/pull/<番号>/merge` になり、Reusable Workflow を通さないジョブと、同じリポジトリの Reusable Workflow を相対パスで呼んだジョブの `job_workflow_ref` も同じ ref になる。Pull Request を作った人がそのワークフローの中身を書き換えられる
- **`sub`**：形を Caller のリポジトリの管理者が変えられる
- **`workflow`**：ワークフローの名前で、ワークフローを書く人が決める
- **`head_ref`**：Pull Request のブランチの名前で、Pull Request を作る人が決める

`event_name` は、`pull_request` と `pull_request_target` を見分けられますが、それだけでは、だれのコードがジョブで動くかを限れません。
`ref` のような、ほかの条件と組み合わせて使います。

### 3.3 Finding the Claim Values

条件に書く値は、GitHub の [OpenID Connect reference](https://docs.github.com/en/actions/reference/security/oidc) の Claim の説明から書けます。
実際の値を確かめたいときは、ワークフロー利用者にそのワークフローで一度要求してもらい、注釈の `request_id` を運用者に伝えると、運用者が監査記録の `claims_set` から、そのジョブの Claim の値を調べられます。
拒否された要求でも、`claims_set` は記録されます。

## 4. Before Allowing a Caller

### 4.1 既定ブランチに書き込める人は、許可を変えられる

リポジトリポリシーは、既定ブランチに書き込めるだれでも書き換えられます。
リポジトリの Admin である必要はなく、GATES はだれが変更したかを確かめません。
Claim の条件も、書き換えられる人が外せます。
外させたくない条件は、運用者に保護対象の一覧に書いてもらいます。
変更できる人を絞りたいときは、GitHub の次の機能を使います。

- **ブランチ保護か Rulesets**：既定ブランチへの直接の push を禁じ、Pull Request のレビューを求める
- **CODEOWNERS**：CODEOWNERS ファイルに `/gates.yaml` の行を書いてコードオーナーを決め、ブランチ保護か Rulesets でコードオーナーのレビューを必須にすると、このファイルを変える Pull Request は、コードオーナーが承認するまで既定ブランチにマージできない

ユーザーアカウントの非公開リポジトリでブランチ保護と CODEOWNERS を使うには、GitHub Pro が要ります。
Organization のリポジトリでも、プランによって使えない機能があります。
使えないプランでは、書き込みの権限を持つ人を絞ることが、リポジトリポリシーを守る手段になります。

`gates.yaml` にシンボリックリンクを置くと、リンク先がファイルなら、その内容がリポジトリポリシーとして読まれます。
リンク先を書き換えられる人もリポジトリポリシーを変えられるため、シンボリックリンクにしません。

### 4.2 `contents:write` を許すことは、すべてを許すことと同じ

**ある許可 Caller に `contents:write` を許すと、Claim の条件を書いていても、その許可 Caller に当てはまる要求で得たトークンで、リポジトリポリシーを書き換え、その許可 Caller にほかの権限を許せます。**
そのため、`contents:write` を許すことは、GATES が発行できる範囲で、このリポジトリへのすべての権限を許すことに等しくなります。
`administration:write` も、コラボレーターの追加やブランチ保護の解除で既定ブランチに書き込めるようになるため、同じです。

ブランチ保護でも、この書き換えを止められるとは限りません。
この書き換えでも越えられない上限が要るリポジトリは、運用者に保護対象の一覧に加えてもらいます。
保護対象の一覧は運用者が GATES の設定として持ち、リポジトリポリシーを書き換えても変わりません。

### 4.3 Caller のリポジトリでワークフローを動かせる人

`repository_id` と `repository` だけを書いた許可 Caller には、そのリポジトリのどの要求も当てはまります。
Caller のリポジトリでワークフローを動かせる人は、ブランチや Pull Request から動かすワークフローを含めて、その許可 Caller に許した範囲を使えます。
許す前に、Caller のリポジトリでだれがワークフローを動かせるかを確かめ、範囲を絞るなら「Choosing Claims」の条件を足します。

### 4.4 ファイルは読まれ、複製され得る

リポジトリポリシーは、このリポジトリを読めるだれでも読めます。
秘密の情報ではありませんが、どのリポジトリのどのワークフローを経由すればこのリポジトリに届くかの手がかりになります。

テンプレートからの生成などで、このリポジトリの内容を複製して新しいリポジトリを作ると、リポジトリポリシーも複製され、新しいリポジトリも同じ許可 Caller と権限を許します。
複製したリポジトリの管理者は、リポジトリポリシーを残すかを確かめます。

## 5. When the Caller Repository Is Renamed or Re-created

Caller のリポジトリを改名するか、オーナー名を変えると、`repository` を新しい完全名に直すまで、そのリポジトリからの要求は拒否されます。
`repository_id` は変わらないため、直しません。
Caller のリポジトリの完全名を含むほかの Claim の条件（Caller のリポジトリの Reusable Workflow を指す `job_workflow_ref` など）も直します。

Caller のリポジトリを削除して同じ名前で作り直すと、新しいリポジトリは別の Repository ID を持ち、許可を引き継ぎません。
許すなら、「Claim Conditions」のコマンドで新しい Repository ID を調べて `repository_id` を直します。

同じ Caller を許しているリポジトリが複数あれば、それぞれのリポジトリポリシーを直します。
Caller のリポジトリの管理者が改名の時期を前もって伝えると、許しているリポジトリの管理者が同時に直せるため、拒否される時間を短くできます。

## 6. Checking the File

GATES はファイルの誤りの位置を示さないため、変更の前後に次を確かめます。

1. 既定ブランチに入れる前に、「Rules」に沿っているかを見直す。とくに、`version` の欠落、引用符のない数字だけの値、表示名で書いた権限名、完全名でない `repository`、大文字小文字の違い、同じキーの重複、空のファイルに気を付ける
2. 既定ブランチに入れた後、ファイルが既定ブランチにあり、ファイルとして読めることを確かめる。`file` と出力されれば、置き場所は正しい

    ```bash
    gh api repos/<オーナー名>/<リポジトリ名>/contents/gates.yaml --jq .type
    ```

3. 許可 Caller のワークフロー利用者に、条件を満たすワークフローから、このリポジトリだけを要求して発行されるかを確かめてもらう。条件を満たさないワークフローから拒否されることも確かめると、条件が効いていることが分かる

ワークフロー利用者の要求が `error code "authorization_denied"` で失敗しても、注釈からは、どのリポジトリのリポジトリポリシーが何を許さなかったかを見分けられません。
ワークフロー利用者は、要求に含めたリポジトリを 1 件ずつ要求して、拒否されるリポジトリを絞り込めます。
理由まで知りたいときは、注釈の `request_id` を運用者に伝えると、運用者が監査記録から、拒否したリポジトリが要求の何件目かと、拒否の理由が次のどれかを調べられます。

- ファイルがない、ファイルでない、大きすぎる、不正
- `policy: []` で許可 Caller が空
- 当てはまった許可 Caller の権限の上限の和を超える
- `repository_id` と `repository` が一致する許可 Caller はあるが、ほかの条件を満たさない。ワークフローの起動の仕方（ブランチ、Reusable Workflow の呼び方）か条件の値のどちらかが違う
- `repository_id` だけが一致する。改名かオーナー名の変更の手がかりになる
- `repository` だけが一致する。作り直しの手がかりになる
- どちらも一致しない

監査記録にも、リポジトリポリシーの内容は残りません。

## 7. References

- [GitHub — OpenID Connect reference](https://docs.github.com/en/actions/reference/security/oidc)
- [GitHub — Using OpenID Connect with reusable workflows](https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/oidc-with-reusable-workflows)
- [GitHub — Managing GitHub Actions settings for a repository](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository)
- [GitHub — Deployments and environments](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments)
- [GitHub — Managing environments for deployment](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)
- [GitHub — About protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches)
- [GitHub — About rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets)
- [GitHub — About code owners](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners)
- [GitHub — GitHub's plans](https://docs.github.com/en/get-started/learning-about-github/githubs-plans)
- [GitHub — Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)
