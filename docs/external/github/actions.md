# GitHub Actions Integration Constraints

この文書は、GitHub.com の GitHub Actions で Action とワークフローを動かすときの仕様を、GitHub の公式資料と、GitHub Actions の実行の調査記録を根拠に、ID の付いた条項に分けて整理したものです。
GitHub の公式資料そのものではなく、GitHub の仕様が変更された場合は、該当する公式資料を確認し、Documented の条項の Quote が資料に残っているかを確かめます。

- **対象**：GitHub.com の GitHub Actions における OIDC JWT の取得、Output とマスク、Secrets と Variables、Dependabot、Docker Action、Runner の上のジョブ
- **対象外**：GitHub Enterprise Server。OIDC JWT の内容は [GitHub Actions OIDC Constraints](oidc.md) が扱う
- **取得した値の調査記録**：[GitHub Composite Action Outputs](../../research/github/composite-action-outputs.md)、[GitHub Docker Action Runtime](../../research/github/docker-action-runtime.md)、[GitHub Docker Action Failure and Cancellation](../../research/github/docker-action-cancellation.md)。取得日、取得方法、記録した応答はこれらの記録にある

各条項の Evidence は、Statement がどのように知られたかを表します。
Documented は公式資料の記述、Published は GitHub が公開するエンドポイントから取得した値、Observed は実環境で観測した値、Inferred はそれらの条項から導いた解釈、Unconfirmed は参照した公式資料で確定できない事項です。
Published と Observed は、記録した時点と条件での値で、将来やほかの条件でも同じ値であることを GitHub が保証したものではありません。
Documented の条項の Quote は、Statement の根拠となる公式資料の原文です。
公式資料の表が挙げる名前の列挙と、公式資料の例を根拠にする条項にはありません。
Condition は Statement が成り立つ条件で、Observed の条項では記録した条件です。
Unconfirmed の条項には、確定に要る確認を Confirmation に書きます。

## OIDC JWT Request

### GH-ACTIONS-OIDC-PERMISSION OIDC JWT の要求に要る権限

- **Evidence**：Documented
- **Source**：[OIDC reference — Workflow permissions for the requesting the OIDC token](https://docs.github.com/en/actions/reference/security/oidc#workflow-permissions-for-the-requesting-the-oidc-token)
- **Quote**：
    - `` The job or workflow must grant the `id-token: write` permission to allow GitHub's OIDC provider to create a JSON Web Token (JWT): ``
    - `` Without `id-token: write`, the OIDC JWT ID token cannot be requested. ``
- **Statement**：ジョブかワークフローが `id-token: write` の権限を付与しなければ、OIDC JWT を要求できない

### GH-ACTIONS-OIDC-REQUEST-VARIABLES OIDC JWT を要求する環境変数

- **Evidence**：Documented
- **Source**：[OIDC reference — Methods for requesting the OIDC token](https://docs.github.com/en/actions/reference/security/oidc#methods-for-requesting-the-oidc-token)
- **Quote**：
    - `Custom actions can request the OIDC token using:`
    - `ACTIONS_ID_TOKEN_REQUEST_URL`：`The URL for GitHub's OIDC provider.`
    - `ACTIONS_ID_TOKEN_REQUEST_TOKEN`：`Bearer token for the request to the OIDC provider.`
- **Statement**：Action は、Runner の環境変数 `ACTIONS_ID_TOKEN_REQUEST_URL`（OIDC Provider の URL）と `ACTIONS_ID_TOKEN_REQUEST_TOKEN`（その要求の Bearer トークン）で、OIDC JWT を要求できる

公式資料の要求の例は、`ACTIONS_ID_TOKEN_REQUEST_URL` に `audience` のクエリパラメーターを付けています。
Actions Toolkit の `getIDToken()` も、同じ資料が要求の手段に挙げています。

## Outputs and Masking

### GH-ACTIONS-OUTPUT-STEP ステップの Output

- **Evidence**：Documented
- **Source**：[Workflow commands — Setting an output parameter](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands#setting-an-output-parameter)
- **Quote**：`` Sets a step's output parameter. Note that the step will need an `id` to be defined to later retrieve the output value. ``
- **Statement**：ステップは、`GITHUB_OUTPUT` のファイルに `{name}={value}` を書いて Output を設定する。後で値を読むには、ステップに `id` が要る

Quote は `GITHUB_OUTPUT` に書くコマンドの説明の文で、コマンドは資料の例（`echo "{name}={value}" >> "$GITHUB_OUTPUT"`）にあります。

### GH-ACTIONS-OUTPUT-COMPOSITE Composite Action の Output

- **Evidence**：Documented
- **Source**：[Metadata syntax — outputs.<output_id>.value](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax#outputsoutput_idvalue)
- **Quote**：`` The value that the output parameter will be mapped to. You can set this to a `string` or an expression with context. For example, you can use the `steps` context to set the `value` of an output to the output value of a step. ``
- **Statement**：Composite Action の `outputs.<output_id>.value` に `steps` コンテキストの式を書くと、ステップの Output を Action の Output にできる

### GH-ACTIONS-MASK マスクの効果

- **Evidence**：Documented
- **Source**：[Workflow commands — Masking a value in a log](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands#masking-a-value-in-a-log)
- **Quote**：`` Masking a value prevents a string or variable from being printed in the log. Each masked word separated by whitespace is replaced with the `*` character. ``
- **Statement**：`add-mask` でマスクした値は、ログに表示されず、空白で区切った語ごとに `*` に置き換えられる

### GH-ACTIONS-MASK-SCOPE マスクの登録の単位

- **Evidence**：Documented
- **Source**：[Workflow commands — Masking a value in a log](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands#masking-a-value-in-a-log)
- **Quote**：`This must be done once per value per job.`
- **Statement**：マスクは、ジョブごと、値ごとに登録する

### GH-ACTIONS-MASK-OUTPUT マスクした値と Output

- **Evidence**：Documented
- **Source**：[Workflow commands — Masking a value in a log](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands#masking-a-value-in-a-log)
- **Quote**：`When you mask a value, it is treated as a secret and will be redacted on the runner. For example, after you mask a value, you won't be able to set that value as an output.`
- **Statement**：マスクした値は Secret として扱われ、Output に設定できない

この文がどの Output を指すかは、GH-ACTIONS-MASK-OUTPUT-SCOPE が扱います。

### GH-ACTIONS-MASK-WITHIN-JOB 同じジョブの中でマスクした値を渡す手順

- **Evidence**：Documented
- **Source**：[Workflow commands — Example: Masking a generated output within a single job](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands#example-masking-a-generated-output-within-a-single-job)
- **Quote**：
    - `If you do not need to pass your secret from one job to another job, you can:`
    - `Generate the secret (without outputting it).`
    - `` Mask it with `add-mask`. ``
    - `` Use `GITHUB_OUTPUT` to make the secret available to other steps within the job. ``
- **Statement**：値を生成し、`add-mask` でマスクし、`GITHUB_OUTPUT` に書く順で、マスクした値を同じジョブの後続のステップに渡せる
- **Condition**：値をほかのジョブに渡さない

### GH-ACTIONS-MASK-BETWEEN-JOBS ジョブをまたいでマスクした値を渡す手順

- **Evidence**：Documented
- **Source**：[Workflow commands — Example: Masking and passing a secret between jobs or workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands#example-masking-and-passing-a-secret-between-jobs-or-workflows)
- **Quote**：`If you want to pass a masked secret between jobs or workflows, you should store the secret in a store and then retrieve it in the subsequent job or workflow.`
- **Statement**：マスクした値をジョブかワークフローをまたいで渡すには、Secret のストアに保存し、後のジョブかワークフローで取り出す

### GH-ACTIONS-MASK-OUTPUT-OBSERVED Composite Action の Output で渡したマスクした値

- **Evidence**：Observed
- **Source**：[GitHub Composite Action Outputs](../../research/github/composite-action-outputs.md)
- **Statement**：呼び出し元の同じジョブの後続ステップは、値を欠けずに受け取り、その値はログで `***` にマスクされる。呼び出し元は `add-mask` を実行していない。`name=value` の形式と区切り文字の形式の両方で、`+`、`/`、`=` を含む 64 文字の値と、500 文字の値が、どちらも同じ値で届く
- **Condition**：リポジトリ内の Composite Action の内部ステップで `add-mask` した値を `GITHUB_OUTPUT` に書き、`action.yml` の `outputs` で公開した

### GH-ACTIONS-JOB-OUTPUT-OBSERVED ジョブの Output に置いたマスクした値

- **Evidence**：Observed
- **Source**：[GitHub Composite Action Outputs — Job Outputs](../../research/github/composite-action-outputs.md#job-outputs)
- **Statement**：GitHub は「Skip output ... since it may contain secret」の警告を出して Output を設定せず、次のジョブでは空文字列である
- **Condition**：GH-ACTIONS-MASK-OUTPUT-OBSERVED のマスクした値を、ジョブの `outputs` に置いた

### GH-ACTIONS-MASK-OUTPUT-SCOPE マスクした値を設定できない Output

- **Evidence**：Inferred
- **Source**：[Workflow commands — Masking a value in a log](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands#masking-a-value-in-a-log)、[GitHub Composite Action Outputs](../../research/github/composite-action-outputs.md)
- **Statement**：GH-ACTIONS-MASK-OUTPUT の「マスクした値は Output に設定できない」は、同じジョブの中で渡す手順（GH-ACTIONS-MASK-WITHIN-JOB）と、ステップと Action の Output では渡り（GH-ACTIONS-MASK-OUTPUT-OBSERVED）、ジョブの Output では渡らなかった記録（GH-ACTIONS-JOB-OUTPUT-OBSERVED）と照らすと、ジョブの Output を指すと読める

## Secrets and Variables

### GH-ACTIONS-SECRETS-LEVELS Secrets を作成できる単位

- **Evidence**：Documented
- **Source**：[Using secrets in GitHub Actions](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets)
- **Quote**：`Learn how to create secrets at the repository, environment, and organization levels for GitHub Actions workflows.`
- **Statement**：GitHub Actions の Secrets は、リポジトリ、Environment、Organization の単位で作成できる

### GH-ACTIONS-VARIABLES-LEVELS Variables を設定できる単位

- **Evidence**：Documented
- **Source**：[Variables reference](https://docs.github.com/en/actions/reference/workflows-and-actions/variables)
- **Quote**：`If a variable with the same name exists at multiple levels, the variable at the lowest level takes precedence. For example, if an organization-level variable has the same name as a repository-level variable, then the repository-level variable takes precedence. Similarly, if an organization, repository, and environment all have a variable with the same name, the environment-level variable takes precedence.`
- **Statement**：Variables は、Organization、リポジトリ、Environment の単位で設定でき、同じ名前の Variables があれば、Environment、リポジトリ、Organization の順に優先される

### GH-ACTIONS-ORG-SECRETS-POLICY Organization の Secrets と Variables の利用の制限

- **Evidence**：Documented
- **Source**：[Using secrets in GitHub Actions — Creating secrets for an organization](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets#creating-secrets-for-an-organization)
- **Quote**：`When creating a secret or variable in an organization, you can use a policy to limit access by repository.`
- **Statement**：Organization の Secrets と Variables は、ポリシーで利用できるリポジトリを限れる

### GH-ACTIONS-ORG-SECRETS-FREE GitHub Free の private リポジトリと Organization の Secrets と Variables

- **Evidence**：Documented
- **Source**：[Using secrets in GitHub Actions — Creating secrets for an organization](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets#creating-secrets-for-an-organization)
- **Quote**：`Organization-level secrets and variables are not accessible by private repositories for GitHub Free.`
- **Statement**：Organization の Secrets と Variables を利用できない
- **Condition**：GitHub Free の private リポジトリ

### GH-ACTIONS-USER-REPOSITORY-LEVELS 個人アカウントのリポジトリで Secrets と Variables を置く単位

- **Evidence**：Inferred
- **Source**：[Using secrets in GitHub Actions](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets)、[Variables reference](https://docs.github.com/en/actions/reference/workflows-and-actions/variables)
- **Statement**：個人アカウントが所有するリポジトリは Organization に属さないため、GH-ACTIONS-SECRETS-LEVELS と GH-ACTIONS-VARIABLES-LEVELS の単位のうち、使えるのはリポジトリと Environment である

## Dependabot

### GH-ACTIONS-DEPENDABOT-FORK-TREATMENT Dependabot が起動したワークフローの扱い

- **Evidence**：Documented
- **Source**：[Troubleshooting Dependabot on GitHub Actions](https://docs.github.com/en/code-security/reference/supply-chain-security/troubleshoot-dependabot/dependabot-on-actions)
- **Quote**：`` By default, GitHub Actions workflow runs that are triggered by Dependabot from `push`, `pull_request`, `pull_request_review`, or `pull_request_review_comment` events are treated as if they were opened from a repository fork. Unlike workflows triggered by other actors, this means they receive a read-only `GITHUB_TOKEN` and do not have access to any secrets that are normally available. ``
- **Statement**：既定では、フォークから開いたものと同じに扱われ、`GITHUB_TOKEN` は読み取り専用になり、通常参照できる Secrets を参照できない
- **Condition**：Dependabot が `push`、`pull_request`、`pull_request_review`、`pull_request_review_comment` のイベントで起動したワークフロー実行

### GH-ACTIONS-DEPENDABOT-PERMISSIONS Dependabot が起動したワークフローの権限の引き上げ

- **Evidence**：Documented
- **Source**：[Troubleshooting Dependabot on GitHub Actions](https://docs.github.com/en/code-security/reference/supply-chain-security/troubleshoot-dependabot/dependabot-on-actions)
- **Quote**：`` You can provide workflows triggered by Dependabot access to secrets and allow the `permissions` term to increase the default scope of the `GITHUB_TOKEN`. ``
- **Statement**：`permissions` キーで `GITHUB_TOKEN` の既定の範囲を広げられる
- **Condition**：Dependabot が起動したワークフロー

### GH-ACTIONS-DEPENDABOT-SECRETS Dependabot が起動したワークフローの Secrets

- **Evidence**：Documented
- **Source**：[Troubleshooting Dependabot on GitHub Actions — Accessing secrets](https://docs.github.com/en/code-security/reference/supply-chain-security/troubleshoot-dependabot/dependabot-on-actions#accessing-secrets)
- **Quote**：`When a Dependabot event triggers a workflow, the only secrets available to the workflow are Dependabot secrets. GitHub Actions secrets are not available.`
- **Statement**：参照できる Secrets は Dependabot の Secrets だけで、GitHub Actions の Secrets は参照できない
- **Condition**：Dependabot のイベントが起動したワークフロー

### GH-ACTIONS-DEPENDABOT-SECRETS-CONTEXT Dependabot の Secrets の参照の書き方

- **Evidence**：Documented
- **Source**：[Troubleshooting Dependabot on GitHub Actions — Accessing secrets](https://docs.github.com/en/code-security/reference/supply-chain-security/troubleshoot-dependabot/dependabot-on-actions#accessing-secrets)
- **Quote**：`` Dependabot secrets are added to the `secrets` context and referenced using exactly the same syntax as secrets for GitHub Actions. ``
- **Statement**：Dependabot の Secrets は `secrets` コンテキストに入り、GitHub Actions の Secrets と同じ書き方で参照する

### GH-ACTIONS-DEPENDABOT-VARIABLES Dependabot が起動したワークフローの Variables

- **Evidence**：Unconfirmed
- **Source**：[Troubleshooting Dependabot on GitHub Actions](https://docs.github.com/en/code-security/reference/supply-chain-security/troubleshoot-dependabot/dependabot-on-actions)
- **Statement**：参照した公式資料は、Dependabot が起動したワークフローが Variables を参照できるかを定めていない
- **Confirmation**：公式資料に、Dependabot が起動したワークフローの Variables の記述があるかを確かめるか、Dependabot が起動したワークフローで Variables を参照した結果を記録する

GH-ACTIONS-DEPENDABOT-FORK-TREATMENT と GH-ACTIONS-DEPENDABOT-SECRETS が制限の対象に挙げるのは Secrets と `GITHUB_TOKEN` の権限で、Variables には触れていません。
制限の対象に挙げていないことは、Variables を参照できることを示しません。

### GH-ACTIONS-DEPENDABOT-ACTIONS-DIRECTORY Dependabot の `github-actions` が探すファイル

- **Evidence**：Documented
- **Source**：[Dependabot options reference](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference)
- **Quote**：`` For GitHub Actions, use the value `/`. Dependabot will search the `/.github/workflows` directory, as well as the `action.yml/action.yaml` file from the root directory. ``
- **Statement**：Dependabot は、`/.github/workflows` のディレクトリと、ルートの `action.yml` か `action.yaml` を探す
- **Condition**：`package-ecosystem: github-actions` の `directory` に `/` を指定した

### GH-ACTIONS-DEPENDABOT-DIRECTORIES `directories` と `directory` のグロブ

- **Evidence**：Documented
- **Source**：[Dependabot options reference](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference)
- **Quote**：`` The `directories` key supports globbing and the wildcard character `*`. These features are not supported by the `directory` key. ``
- **Statement**：`directories` はグロブとワイルドカード `*` を受け付け、`directory` は受け付けない

### GH-ACTIONS-DEPENDABOT-DOCKER-EXAMPLE Dependabot の `docker` の設定の例

- **Evidence**：Documented
- **Source**：[Dependabot options reference](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference)
- **Statement**：公式の設定の例では、`package-ecosystem: docker` の更新は、`directory` に置いた `Dockerfile` を探す（例のコメントは「Look for a `Dockerfile` in the `root` directory」）

`FROM` の digest を更新するかは、参照した公式資料から確定できません（GH-ACTIONS-DEPENDABOT-DOCKER-DIGEST）。

### GH-ACTIONS-DEPENDABOT-DOCKER-TAGS Dependabot の `docker` のタグの解釈

- **Evidence**：Documented
- **Source**：[Dependabot supported ecosystems and repositories](https://docs.github.com/en/code-security/reference/supply-chain-security/supported-ecosystems-and-repositories)
- **Quote**：`Dependabot parses Docker image tags for Semantic Versioning (SemVer).`
- **Statement**：Dependabot は、Docker のイメージのタグを Semantic Versioning として解釈する

### GH-ACTIONS-DEPENDABOT-DOCKER-DIGEST Dependabot の `docker` と `FROM` の digest

- **Evidence**：Unconfirmed
- **Source**：[Dependabot options reference](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference)、[Dependabot supported ecosystems and repositories](https://docs.github.com/en/code-security/reference/supply-chain-security/supported-ecosystems-and-repositories)
- **Statement**：参照した公式資料は、`package-ecosystem: docker` の Dependabot が、`Dockerfile` の `FROM` のタグと並べた digest を更新するかを定めていない
- **Confirmation**：公式資料に digest の更新の記述があるかを確かめるか、タグと digest を並べた `FROM` に対する Dependabot の Pull Request を記録する

公式の設定の例は GH-ACTIONS-DEPENDABOT-DOCKER-EXAMPLE にあります。

## Docker Action

### GH-ACTIONS-DOCKER-LINUX Docker Action が動く Runner

- **Evidence**：Documented
- **Source**：[About custom actions](https://docs.github.com/en/actions/concepts/workflows-and-actions/custom-actions)
- **Quote**：`Docker container actions can only execute on runners with a Linux operating system. Self-hosted runners must use a Linux operating system and have Docker installed to run Docker container actions.`
- **Statement**：Docker Action は Linux の Runner だけで動き、セルフホストの Runner には Linux と Docker が要る

### GH-ACTIONS-DOCKER-IMAGE-DOCKERFILE `runs.image` の `Dockerfile`

- **Evidence**：Documented
- **Source**：[Metadata syntax — runs.image](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax#runsimage)
- **Quote**：`` To reference a `Dockerfile` local to your repository, the file must be named `Dockerfile` and you must use a path relative to your action metadata file. The `docker` application will execute this file. ``
- **Statement**：`runs.image` でリポジトリの `Dockerfile` を指すには、ファイル名を `Dockerfile` とし、`action.yml` からの相対パスで書く。Runner の `docker` がそのファイルからイメージを作る

### GH-ACTIONS-DOCKER-INPUT-ENV Action の入力の環境変数

- **Evidence**：Documented
- **Source**：[Metadata syntax — inputs](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax#inputs)
- **Quote**：`` When you specify an input, GitHub creates an environment variable for the input with the name `INPUT_<VARIABLE_NAME>`. The environment variable created converts input names to uppercase letters and replaces spaces with `_` characters. ``
- **Statement**：入力は `INPUT_<大文字の入力名>` の環境変数で渡され、入力名の空白は `_` に置き換わる

同じ資料の例は、`num-octocats` の入力を `INPUT_NUM-OCTOCATS` で読むとしており、ハイフンは残ります（GH-ACTIONS-DOCKER-INPUT-ENV-OBSERVED）。

### GH-ACTIONS-DOCKER-ARGS `runs.args`

- **Evidence**：Documented
- **Source**：[Metadata syntax — runs.args](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax#runsargs)
- **Quote**：`` GitHub passes the `args` to the container's `ENTRYPOINT` when the container starts up. The `args` are used in place of the `CMD` instruction in a `Dockerfile`. ``
- **Statement**：`runs.args` はコンテナの `ENTRYPOINT` に渡す引数で、`Dockerfile` の `CMD` を置き換える

### GH-ACTIONS-DOCKER-ENTRYPOINT `runs.entrypoint`

- **Evidence**：Documented
- **Source**：[Metadata syntax — runs.entrypoint](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax#runsentrypoint)
- **Quote**：`` Overrides the Docker `ENTRYPOINT` in the `Dockerfile`, or sets it if one wasn't already specified. ``
- **Statement**：`runs.entrypoint` は、`Dockerfile` の `ENTRYPOINT` を置き換えるか、ないときに設定する

### GH-ACTIONS-DOCKER-POST-ENTRYPOINT `runs.post-entrypoint`

- **Evidence**：Documented
- **Source**：[Metadata syntax — runs.post-entrypoint](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax#runspost-entrypoint)
- **Quote**：`` Allows you to run a cleanup script once the `runs.entrypoint` action has completed. GitHub Actions uses `docker run` to launch this action. Because GitHub Actions runs the script inside a new container using the same base image, the runtime state is different from the main `entrypoint` container. You can access any state you need in either the workspace, `HOME`, or as a `STATE_` variable. The `post-entrypoint:` action always runs by default but you can override this using `runs.post-if`. ``
- **Statement**：`runs.post-entrypoint` は、`runs.entrypoint` が終わった後に、同じイメージの新しいコンテナで動く。状態は、ワークスペース、`HOME`、`STATE_` の環境変数で受け渡す。既定では常に動き、`runs.post-if` で変えられる

失敗とキャンセルでの動作は GH-ACTIONS-POST-ENTRYPOINT-OBSERVED と GH-ACTIONS-POST-ENTRYPOINT-GUARANTEE にあります。

### GH-ACTIONS-POST-IF-DEFAULT `runs.post-if` の既定

- **Evidence**：Documented
- **Source**：[Metadata syntax — runs.post-if](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax#runspost-if)
- **Quote**：`` Allows you to define conditions for the `post:` action execution. The `post:` action will only run if the conditions in `post-if` are met. If not set, then `post-if` defaults to `always()`. In `post-if`, status check functions evaluate against the job's status, not the action's own status. ``
- **Statement**：`post-if` の既定は `always()` で、`post-if` の中の状態の関数は、Action ではなくジョブの状態を評価する

### GH-ACTIONS-STATE `GITHUB_STATE`

- **Evidence**：Documented
- **Source**：[Workflow commands — Sending values to the pre and post actions](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands#sending-values-to-the-pre-and-post-actions)
- **Quote**：
    - `` You can create environment variables for sharing with your workflow's `pre:` or `post:` actions by writing to the file located at `GITHUB_STATE`. ``
    - `` The `GITHUB_STATE` file is only available within an action. The saved value is stored as an environment value with the `STATE_` prefix. ``
- **Statement**：`GITHUB_STATE` に書いた値は、同じ Action の `pre:` か `post:` で、`STATE_` を前置した環境変数として読める

### GH-ACTIONS-DOCKER-ROOT Docker Action の実行ユーザー

- **Evidence**：Documented
- **Source**：[Dockerfile support for GitHub Actions — USER](https://docs.github.com/en/actions/reference/workflows-and-actions/dockerfile-support#user)
- **Quote**：`` Docker actions must be run by the default Docker user (root). Do not use the `USER` instruction in your `Dockerfile`, because you won't be able to access the `GITHUB_WORKSPACE` directory. ``
- **Statement**：Docker Action は既定の Docker のユーザー（root）で動かす必要があり、`USER` を使うと `GITHUB_WORKSPACE` にアクセスできなくなる

### GH-ACTIONS-DOCKER-WORKDIR `WORKDIR`

- **Evidence**：Documented
- **Source**：[Dockerfile support for GitHub Actions — WORKDIR](https://docs.github.com/en/actions/reference/workflows-and-actions/dockerfile-support#workdir)
- **Quote**：`` It's recommended to not use the `WORKDIR` instruction in your `Dockerfile`. ``
- **Statement**：公式資料は、`Dockerfile` で `WORKDIR` を使わないよう勧める

### GH-ACTIONS-DOCKER-ENTRYPOINT-FORM `ENTRYPOINT` の書き方

- **Evidence**：Documented
- **Source**：[Dockerfile support for GitHub Actions — ENTRYPOINT](https://docs.github.com/en/actions/reference/workflows-and-actions/dockerfile-support#entrypoint)
- **Quote**：`` The Docker `ENTRYPOINT` instruction has a shell form and exec form. The Docker `ENTRYPOINT` documentation recommends using the exec form of the `ENTRYPOINT` instruction. For more information about exec and shell form, see the ENTRYPOINT reference in the Docker documentation. You should not use `WORKDIR` to specify your entrypoint in your Dockerfile. Instead, you should use an absolute path. ``
- **Statement**：公式資料は、`ENTRYPOINT` を exec 形式で書き、`WORKDIR` ではなく絶対パスで指すよう勧める

### GH-ACTIONS-DOCKER-EXEC-ARGS exec 形式の `ENTRYPOINT` と `args`

- **Evidence**：Documented
- **Source**：[Dockerfile support for GitHub Actions — ENTRYPOINT](https://docs.github.com/en/actions/reference/workflows-and-actions/dockerfile-support#entrypoint)
- **Quote**：`` If you configure your container to use the exec form of the `ENTRYPOINT` instruction, the `args` configured in the action's metadata file won't run in a command shell. If the action's `args` contain an environment variable, the variable will not be substituted. ``
- **Statement**：`args` はシェルを通らず、`args` の中の環境変数は展開されない
- **Condition**：`ENTRYPOINT` を exec 形式で書いた

### GH-ACTIONS-DOCKER-INPUT-ENV-OBSERVED 記録した入力の環境変数

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Runtime — Inputs](../../research/github/docker-action-runtime.md#inputs)
- **Statement**：`role-arn` の入力は `INPUT_ROLE-ARN` の環境変数で届き、ハイフンは残る
- **Condition**：リポジトリ内の Docker Action を `args` なしで動かした

### GH-ACTIONS-DOCKER-OIDC-ENV-OBSERVED Docker Action のコンテナに渡る要求用の環境変数

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Runtime — OIDC](../../research/github/docker-action-runtime.md#oidc)
- **Statement**：`id-token: write` のあるジョブでは、`ACTIONS_ID_TOKEN_REQUEST_URL` と `ACTIONS_ID_TOKEN_REQUEST_TOKEN` がコンテナに渡り、コンテナの中から `sts.amazonaws.com` を Audience とする OIDC JWT を取得できる。`id-token: write` のないジョブでは、両方とも渡らない。`ACTIONS_RUNTIME_TOKEN` はどちらのジョブでも渡る
- **Condition**：リポジトリ内の Docker Action を動かした

### GH-ACTIONS-DOCKER-MOUNTS-OBSERVED Docker Action のコンテナのマウント

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Runtime — Mounts](../../research/github/docker-action-runtime.md#mounts)
- **Statement**：コンテナには `/var/run/docker.sock`、`RUNNER_TEMP`、`HOME`、ファイルコマンドのディレクトリ、ワークスペースがマウントされ、`docker run` に `--user` は付かない
- **Condition**：リポジトリ内の Docker Action を動かした

### GH-ACTIONS-DOCKER-NONROOT-OBSERVED root 以外で動く Docker Action のファイルコマンド

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Runtime — Non-root User](../../research/github/docker-action-runtime.md#non-root-user)
- **Statement**：`GITHUB_OUTPUT`、`GITHUB_STATE`、`GITHUB_ENV` に書き込めず（所有者は Runner のユーザーで、ほかのユーザーに書き込み権限がない）、標準出力のワークフローコマンドだけが効く
- **Condition**：`USER 65534:65534` のイメージの Docker Action を動かした

### GH-ACTIONS-DOCKER-MASK-OBSERVED root で動く Docker Action のマスクした値の受け渡し

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Runtime — Output and Mask](../../research/github/docker-action-runtime.md#output-and-mask)
- **Statement**：メインで `add-mask` した値は、`GITHUB_OUTPUT` を経て呼び出し元の後続ステップに欠けずに届いてマスクされ、`GITHUB_STATE` を経て post-entrypoint に `STATE_` の環境変数として届いてマスクされる
- **Condition**：root で動く Docker Action

### GH-ACTIONS-POST-ENTRYPOINT-OBSERVED 失敗とキャンセルでの post-entrypoint

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Runtime — Post-entrypoint](../../research/github/docker-action-runtime.md#post-entrypoint)、[GitHub Docker Action Failure and Cancellation](../../research/github/docker-action-cancellation.md)
- **Statement**：post-entrypoint は、次のどの場合にも動く。メインが終了コード 1 で終えたステップ（`continue-on-error: true`）、`continue-on-error` を付けないメインの失敗でジョブが失敗した場合、後続のステップの失敗でジョブが失敗した場合、後続のステップの実行中にワークフロー実行をキャンセルした場合
- **Condition**：リポジトリ内の Docker Action を動かした

Runner が post-entrypoint を必ず動かすことは、参照した公式資料から確定できません（GH-ACTIONS-POST-ENTRYPOINT-GUARANTEE）。

### GH-ACTIONS-CANCEL-DURATION-OBSERVED キャンセルからステップの終了までの時間

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Failure and Cancellation — Cancellation of a Workflow Run](../../research/github/docker-action-cancellation.md#cancellation-of-a-workflow-run)
- **Statement**：ワークフロー実行のキャンセルの API を呼んでから Runner がステップを終えるまでに、12〜13 秒かかる
- **Condition**：リポジトリ内の Docker Action の後続のステップの実行中に、ワークフロー実行をキャンセルした

### GH-ACTIONS-SIGINT-OBSERVED `docker run` のプロセスへの SIGINT

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Failure and Cancellation — SIGINT to the Docker Run Process](../../research/github/docker-action-cancellation.md#sigint-to-the-docker-run-process)
- **Statement**：`docker run` のプロセスに送った SIGINT は、コンテナの中のプロセスに届く
- **Condition**：リポジトリ内の Docker Action を動かした

### GH-ACTIONS-DOCKER-ROOT-REQUIRED Output と `STATE_` を使う Docker Action の実行ユーザー

- **Evidence**：Inferred
- **Source**：[Dockerfile support for GitHub Actions — USER](https://docs.github.com/en/actions/reference/workflows-and-actions/dockerfile-support#user)、[GitHub Docker Action Runtime — Non-root User](../../research/github/docker-action-runtime.md#non-root-user)
- **Statement**：公式資料が `USER` を禁じる理由に挙げるのは `GITHUB_WORKSPACE` だけだが（GH-ACTIONS-DOCKER-ROOT）、root 以外ではファイルコマンドにも書き込めなかった（GH-ACTIONS-DOCKER-NONROOT-OBSERVED）。ファイルコマンドのファイルの所有者は Runner を動かすユーザーで、その uid は Runner の環境ごとに決まるため、Action のイメージが固定の uid で書き込める保証はない。そのため、Output と `STATE_` を使う Docker Action は、root で動かす前提になる

### GH-ACTIONS-POST-ENTRYPOINT-GUARANTEE 失敗とキャンセルでの post-entrypoint の保証

- **Evidence**：Unconfirmed
- **Source**：[Metadata syntax — runs.post-entrypoint](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax#runspost-entrypoint)
- **Statement**：参照した公式資料は、ジョブが失敗した状態と、ワークフロー実行をキャンセルした状態で、Runner が post-entrypoint を必ず動かすことを定めていない
- **Confirmation**：公式資料に、失敗とキャンセルでの post の実行の記述があるかを確かめる

公式資料は post-entrypoint が既定で常に動くとし（GH-ACTIONS-DOCKER-POST-ENTRYPOINT、GH-ACTIONS-POST-IF-DEFAULT）、記録した失敗とキャンセルでも動きました（GH-ACTIONS-POST-ENTRYPOINT-OBSERVED）。
Runner がコンテナを強制終了した場合や、Runner が停止した場合の動作は、記述も記録もありません。

### GH-ACTIONS-POST-ORDER 複数の Action の post の順序

- **Evidence**：Unconfirmed
- **Source**：[Metadata syntax — runs.post](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax#runspost)
- **Statement**：参照した公式資料は、一つのジョブで複数の Action が post を持つときに、それらが動く順序を定めていない
- **Confirmation**：公式資料に post の順序の記述があるかを確かめる

### GH-ACTIONS-DOCKER-BUILD 別のリポジトリの Docker Action のビルド

- **Evidence**：Unconfirmed
- **Source**：[Metadata syntax — runs.image](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax#runsimage)、[GitHub Docker Action Runtime — Build Time](../../research/github/docker-action-runtime.md#build-time)
- **Statement**：別のリポジトリの Docker Action を `uses:` で参照したときのビルドにかかる時間と、post-entrypoint でイメージをビルドし直すかは、参照した資料から確定できない
- **Confirmation**：別のリポジトリの Docker Action を `uses:` で参照したジョブで、メインと post-entrypoint の前のビルドの記録を取る

## Runner

### GH-ACTIONS-HOSTED-RUNNER-ISOLATION GitHub がホストする Runner の隔離

- **Evidence**：Documented
- **Source**：[Secure use reference](https://docs.github.com/en/actions/reference/security/secure-use)
- **Quote**：`GitHub-hosted runners execute code within ephemeral and clean isolated virtual machines, meaning there is no way to persistently compromise this environment, or otherwise gain access to more information than was placed in this environment during the bootstrap process.`
- **Statement**：GitHub がホストする Runner は、使い捨ての隔離された仮想マシンでコードを実行する

### GH-ACTIONS-JOB-INTERACTION ジョブどうしの影響

- **Evidence**：Documented
- **Source**：[Secure use reference](https://docs.github.com/en/actions/reference/security/secure-use)
- **Quote**：`The individual jobs in a workflow can interact with (and compromise) other jobs. For example, a job querying the environment variables used by a later job, writing files to a shared directory that a later job processes, or even more directly by interacting with the Docker socket and inspecting other running containers and executing commands in them.`
- **Statement**：ワークフローの中のジョブは、後のジョブが使う環境変数を読む、後のジョブが処理する共有のディレクトリに書く、Docker ソケットを通じてほかのコンテナを検査してその中でコマンドを実行する、といった形で互いに影響し得る

### GH-ACTIONS-HOSTED-RUNNER-SUDO GitHub がホストする Runner の `sudo`

- **Evidence**：Documented
- **Source**：[GitHub-hosted runners reference](https://docs.github.com/en/actions/reference/runners/github-hosted-runners)
- **Quote**：`` The Linux and macOS virtual machines both run using passwordless `sudo`. ``
- **Statement**：Linux と macOS の仮想マシンは、パスワードなしの `sudo` で動く
- **Condition**：GitHub がホストする Runner

### GH-ACTIONS-RUNNER-SOCKET-OBSERVED Docker ソケットを通じたホストへのアクセス

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Runtime — Docker Socket](../../research/github/docker-action-runtime.md#docker-socket)
- **Statement**：root で動く Docker Action のコンテナは、マウントされた Docker ソケットを通じて、ホストの `/` をマウントしたコンテナを起動し、ホストのファイルを読める。ソケットの所有グループは `docker` で、そのグループに属さない uid 65534 のユーザーは接続できず、Runner のユーザーはそのグループに属する
- **Condition**：`ubuntu-latest`（Ubuntu 26.04）と Runner 2.338.2

Runner のバージョンやイメージが変わったときのソケットの所有グループは、参照した資料から確定できません（GH-ACTIONS-RUNNER-SOCKET-GROUP）。

### GH-ACTIONS-FILE-COMMANDS-OBSERVED ステップの後に残るファイルコマンドのファイル

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Runtime — File Commands Across Steps](../../research/github/docker-action-runtime.md#file-commands-across-steps)
- **Statement**：Runner はステップごとのファイルコマンドのファイルをステップの後も消さず、後続のステップは前のステップの Output と `GITHUB_STATE` の値を読める
- **Condition**：`ubuntu-latest`（Ubuntu 26.04）と Runner 2.338.2

ファイルを残すことは、参照した資料から確定できません（GH-ACTIONS-FILE-COMMANDS-RETAINED）。

### GH-ACTIONS-BACKGROUND-PROCESS-OBSERVED ステップをまたぐバックグラウンドのプロセス

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Runtime — Runner Boundary](../../research/github/docker-action-runtime.md#runner-boundary)
- **Statement**：前のステップが起動したバックグラウンドのプロセスは、ジョブの終わりまで動き続ける
- **Condition**：`ubuntu-latest`（Ubuntu 26.04）と Runner 2.338.2

### GH-ACTIONS-RUNNER-TOKENS-OBSERVED `run` のステップとコンテナのトークン

- **Evidence**：Observed
- **Source**：[GitHub Docker Action Runtime — Request Token in Run Steps](../../research/github/docker-action-runtime.md#request-token-in-run-steps)
- **Statement**：`run` のステップには `ACTIONS_ID_TOKEN_REQUEST_URL` と `ACTIONS_ID_TOKEN_REQUEST_TOKEN` が渡り、`ACTIONS_RUNTIME_TOKEN` は渡らない。Docker Action のコンテナの中の `ACTIONS_RUNTIME_TOKEN` と `ACTIONS_ID_TOKEN_REQUEST_TOKEN` は同じ値で、`run` のステップの要求用トークンも同じ値である
- **Condition**：`ubuntu-latest`（Ubuntu 26.04）と Runner 2.338.2 の、`id-token: write` のジョブ

同じ値であることは、参照した資料から確定できません（GH-ACTIONS-RUNTIME-TOKEN-EQUAL）。

### GH-ACTIONS-RUNNER-SOCKET-GROUP Docker ソケットの所有グループ

- **Evidence**：Unconfirmed
- **Source**：[GitHub-hosted runners reference](https://docs.github.com/en/actions/reference/runners/github-hosted-runners)
- **Statement**：参照した公式資料は、Docker Action のコンテナにマウントする Docker ソケットの所有グループと、Runner のユーザーがそのグループに属することを定めていない
- **Confirmation**：公式資料に記述があるかを確かめる。Runner のバージョンかイメージが変わったときに、ソケットの所有グループを記録する

記録した値は GH-ACTIONS-RUNNER-SOCKET-OBSERVED にあります。

### GH-ACTIONS-FILE-COMMANDS-RETAINED ファイルコマンドのファイルを残すこと

- **Evidence**：Unconfirmed
- **Source**：[Workflow commands](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands)
- **Statement**：参照した公式資料は、Runner がステップごとのファイルコマンドのファイルをステップの後に残すかを定めていない
- **Confirmation**：公式資料に記述があるかを確かめる

記録した値は GH-ACTIONS-FILE-COMMANDS-OBSERVED にあります。

### GH-ACTIONS-RUNTIME-TOKEN-EQUAL ランタイムのトークンと要求用トークン

- **Evidence**：Unconfirmed
- **Source**：[OIDC reference — Methods for requesting the OIDC token](https://docs.github.com/en/actions/reference/security/oidc#methods-for-requesting-the-oidc-token)
- **Statement**：参照した公式資料は、`ACTIONS_RUNTIME_TOKEN` と `ACTIONS_ID_TOKEN_REQUEST_TOKEN` が同じ値であるかを定めていない
- **Confirmation**：公式資料に記述があるかを確かめる。Runner のバージョンを変えて、二つの値が同じかを記録する

記録した値は GH-ACTIONS-RUNNER-TOKENS-OBSERVED にあります。
