# Testing Environment Setup

GATES の動作を検証するには、トークンの発行元となる GitHub App と、デプロイした GATES が必要です。
検証環境の構築は、運用者向けの [Deployment](../user-guide/ja/deployment.md) の手順に従います。
本ドキュメントには、検証環境に固有の値と手順の差分だけを書きます。

## 1. GitHub App

検証用の GitHub App は、開発者の個人アカウントに作り、そのアカウントを許可オーナーにします。
Deployment の §2.1 のうち、運用者が決める項目は次の値にします。
ほかの項目は Deployment のとおりです。

| 項目 | 設定値 |
|---|---|
| GitHub App name | `Testing GATES` |
| Description | `A GitHub App for testing GATES (GitHub App Token Exchange System), a system that issues GitHub App installation access tokens to GitHub Actions workflows.` |
| Homepage URL | `https://example.com` |

Deployment の Repository permissions は、[E2E Tests](e2e-tests.md) の事例が使う次の水準にします。

| 権限 | 水準 | 使う事例 |
|---|---|---|
| `Contents` | `Read and write` | `contents:read` の発行。書き込みは E2E テストでは使わず、Homebrew tap への Pull Request の作成の検証に使う |
| `Issues` | `Read and write` | 書き込みの水準の発行、複数の権限の発行、水準の包含 |
| `Commit statuses` | `Read-only` | GitHub App に付与されていて、発行上限に含まれない `statuses:read` の要求の拒否 |
| `Pull requests` | `Read and write` | Claim の条件の事例の `pull_requests:read` と `pull_requests:write` の発行と拒否。Homebrew tap への Pull Request の作成の検証にも使う |
| `Checks` | 付与しない | 発行上限に含まれて、付与されていない `checks:read` の要求の拒否 |
| `Single file` | `Read-only`、パスは `gates.yaml` だけ | リポジトリポリシーの読み取り。`single_file:read` の要求がリポジトリポリシーだけで拒否されること |

`Single file` のパスを `gates.yaml` のほかに加えると、`single_file:read` のトークンで読めるファイルが増えるため、加えません。

ほかの Repository permissions、Organization permissions、Account permissions は付与しません。
書き込みは `Issues`、`Contents`、`Pull requests` だけにし、`Workflows`、`Administration`、`Secrets`、`Actions` の書き込みは付与しません。
書き込みはコードやワークフロー、リポジトリの設定に作用するため、付与するものを検証に要るものだけに絞ります。
検証環境はリポジトリポリシーを適用する設定に固定するので（§3）、書き込みを要求できるのは、インストール先のリポジトリポリシーが書き込みを許した Caller だけです。
E2E テストの対象のリポジトリポリシーは、どれも `Contents` の書き込みを許しません。
`Pull requests` の書き込みは、2 つ目の対象のリポジトリポリシーが、2 つ目の対象の Reusable Workflow の `job_workflow_ref` を条件にした許可 Caller にだけ許します。
`Issues` の書き込みは、Issue のイベントで動くワークフローを起動できるため、インストール先のリポジトリにそのワークフローを置きません。

## 2. Repositories to Install

Deployment のインストール対象には、[E2E Tests](e2e-tests.md) が使うリポジトリと、Homebrew tap への Pull Request の作成の検証に使う tap のリポジトリだけを加えます。
E2E テストは、インストール対象の 3 つの非公開リポジトリと、インストール対象に含めない許可オーナーの公開リポジトリを使います。
3 つ目のリポジトリは、リポジトリポリシーのない対象への要求の拒否だけに使います。
どのリポジトリをどの Variables に登録するかは、E2E Tests の Setup にあります。

E2E テストは tap のリポジトリを要求しないため、tap のリポジトリを加えても事例の結果は変わりません。

GATES を呼び出す試験用のリポジトリそのものは、インストール対象に含めません。
E2E テストは、試験用のリポジトリを要求に含めたときに発行が拒否されることも確かめるためです。

## 3. Deployment

Deployment の §1 から §7 に従って、AWS リソースを適用し、鍵素材をインポートし、接続情報を試験用のリポジトリに登録します。
`terraform.tfvars` の発行上限（`issuable_permissions`）と保護対象の一覧（`protected_repositories`）は、E2E テストのすべての事例が同じ値で動くよう、次の値に固定します。
E2E テストを動かすたびに値を変えて適用することはしません。

```hcl
issuable_permissions = [
  "contents:write",
  "metadata:read",
  "issues:write",
  "pull_requests:write",
  "checks:read",
  "single_file:read",
  "actions:read",
]
```

- **`issues:write`**：`issues` は `write` だけを含め、`issues:read` の要求が水準の包含で発行されることを確かめる
- **`contents:write`**：Homebrew tap への Pull Request の作成の検証に使う。E2E テストは `contents:read` の要求だけを使う
- **`pull_requests:write`**：Claim の条件の事例で `read` と `write` の両方を使う。Homebrew tap への Pull Request の作成の検証にも使う
- **`checks:read`**：GitHub App に付与しないが発行上限に含め、GATES の認可で止めずに GitHub に届け、GitHub App の権限による拒否を確かめる
- GitHub App に付与した `statuses:read` は発行上限に含めず、発行上限による拒否を確かめる
- **`single_file:read`**：保護対象の一覧は許し、1 つ目の対象のリポジトリポリシーは許さない権限として、リポジトリポリシーだけによる拒否を確かめる
- **`actions:read`**：GitHub App に付与しないが発行上限に含め、1 つ目の対象のリポジトリポリシーは許し、保護対象の一覧は `e2e/claim-conditions` のブランチの `ref` を条件にした許可 Caller だけが許す権限として、保護対象の一覧だけによる拒否と、その条件による認可の通過を確かめる。`actions` は `read` だけを含め、`actions:write` の要求が GitHub に届く前に拒否されることも確かめる

保護対象の一覧は、1 つ目の対象を保護対象にして試験用のリポジトリを許可 Caller にし、ほかは一覧にだけある実在しないリポジトリの名前にします。
`<試験用のリポジトリの完全名>` は、オーナー名を含み、大文字小文字も GitHub 上の表記のままにします。

```hcl
protected_repositories = <<-EOT
  repositories:
    - repository:
        id: "<1 つ目の対象の Repository ID>"
        name: <1 つ目の対象のリポジトリ名>
      policy:
        - claims:
            repository_id: "<試験用のリポジトリの Repository ID>"
            repository: <試験用のリポジトリの完全名>
          permissions:
            contents: read
            metadata: read
            issues: write
            checks: read
            single_file: read
        - claims:
            repository_id: "<試験用のリポジトリの Repository ID>"
            repository: <試験用のリポジトリの完全名>
            ref: refs/heads/e2e/claim-conditions
          permissions:
            actions: read
    - repository:
        id: "9000000001"
        name: gates-e2e-no-callers
      policy: []
    - repository:
        id: "9000000002"
        name: gates-e2e-other-caller
      policy:
        - claims:
            repository_id: "9000000003"
            repository: <オーナー名>/gates-e2e-other-caller-source
          permissions:
            contents: read
    - repository:
        id: "9000000004"
        name: gates-e2e-caller-name-mismatch
      policy:
        - claims:
            repository_id: "<試験用のリポジトリの Repository ID>"
            repository: <試験用のリポジトリの完全名>-renamed
          permissions:
            contents: read
    - repository:
        id: "9000000005"
        name: gates-e2e-caller-id-mismatch
      policy:
        - claims:
            repository_id: "9000000006"
            repository: <試験用のリポジトリの完全名>
          permissions:
            contents: read
    - repository:
        id: "9000000007"
        name: gates-e2e-read-only
      policy:
        - claims:
            repository_id: "<試験用のリポジトリの Repository ID>"
            repository: <試験用のリポジトリの完全名>
          permissions:
            contents: read
            issues: read
    - repository:
        id: "9000000008"
        name: gates-e2e-caller-case-mismatch
      policy:
        - claims:
            repository_id: "<試験用のリポジトリの Repository ID>"
            repository: <試験用のリポジトリの完全名の、大文字小文字を 1 文字以上変えたもの>
          permissions:
            contents: read
    - repository:
        id: "9000000009"
        name: gates-e2e-claim-mismatch
      policy:
        - claims:
            repository_id: "<試験用のリポジトリの Repository ID>"
            repository: <試験用のリポジトリの完全名>
            ref: refs/heads/gates-e2e-nonexistent
          permissions:
            contents: read
    - repository:
        id: "9000000010"
        name: gates-e2e-claim-missing
      policy:
        - claims:
            repository_id: "<試験用のリポジトリの Repository ID>"
            repository: <試験用のリポジトリの完全名>
            gates_e2e_missing: gates-e2e
          permissions:
            contents: read
EOT
```

Repository ID と完全名は `gh api repos/<オーナー>/<リポジトリ> --jq '[.id, .full_name] | @tsv'` で調べ、Repository ID は引用符で囲みます。
`gates-e2e-` で始まる名前のリポジトリは、許可オーナーに作りません。
実在しない名前の保護対象への要求は、発行の前の認可で拒否され、GitHub 側にリポジトリが要らないためです。
`9000000001` から `9000000010` の ID は、インストール先の 3 つのリポジトリと試験用のリポジトリの ID でなければ、どの値でも構いません。
`gates_e2e_missing` は、OIDC JWT にない Claim の名前として置きます。

1 つ目の対象の必須の Claim だけの許可 Caller の上限には、E2E テストの事例が 1 つ目の対象に要求する権限のうち、`actions:read` 以外をすべて含めます。
上限から外れた権限を要求する事例は、保護対象の条件で拒否されて結果が変わるためです。
`actions:read` は、`e2e/claim-conditions` のブランチの `ref` を条件にした許可 Caller だけが許し、Claim の条件による認可の通過と、ほかのブランチからの拒否を作ります。
2 つ目の対象は保護対象にせず、保護対象でない対象への要求と、保護対象と混ぜた要求を確かめます。
事例と一覧の対応は [E2E Tests](e2e-tests.md) の Success Cases、Protected Repositories Cases、Claim Conditions Cases にあります。

リポジトリポリシーは適用する設定に固定します。

```hcl
repository_policy_enforcement = true
```

1 つ目と 2 つ目の対象の既定ブランチには、試験用のリポジトリを許可 Caller にしたリポジトリポリシーを、リポジトリ直下の `gates.yaml` に置きます。
3 つ目の対象には置きません。
1 つ目の対象の権限の上限は、保護対象の一覧の許可 Caller の上限と違う組にし、片方だけが許す権限を作ります。

```yaml
# 1 つ目の対象
version: v1alpha1
policy:
  - claims:
      repository_id: "<試験用のリポジトリの Repository ID>"
      repository: <試験用のリポジトリの完全名>
    permissions:
      contents: read
      metadata: read
      issues: write
      checks: read
      actions: read
```

```yaml
# 2 つ目の対象
version: v1alpha1
policy:
  - claims:
      repository_id: "<試験用のリポジトリの Repository ID>"
      repository: <試験用のリポジトリの完全名>
    permissions:
      contents: read
      metadata: read
      issues: read
  - claims:
      repository_id: "<試験用のリポジトリの Repository ID>"
      repository: <試験用のリポジトリの完全名>
      ref: refs/heads/e2e/claim-conditions
    permissions:
      pull_requests: read
  - claims:
      repository_id: "<試験用のリポジトリの Repository ID>"
      repository: <試験用のリポジトリの完全名>
      job_workflow_ref: <2 つ目の対象の完全名>/.github/workflows/_e2e-reusable-issue-token.yml@refs/heads/main
    permissions:
      pull_requests: write
  - claims:
      repository_id: "<試験用のリポジトリの Repository ID>"
      repository: <試験用のリポジトリの完全名>
      gates_e2e_missing: gates-e2e
    permissions:
      checks: read
```

1 つ目の対象のリポジトリポリシーは、E2E テストの事例が 1 つ目の対象に要求する権限のうち、`single_file:read` 以外をすべて含めます。
`checks:read` は、Payload の拒否の事例を GitHub の `422` まで届けるために要ります。
2 つ目の対象の `issues` を `read` にするのは、`issues:write` の要求をリポジトリポリシーの権限の上限で拒否させるためです。
2 つ目の対象の `pull_requests` と `checks` は、必須の Claim のほかに Claim の条件を持つ許可 Caller だけが許し、許可 Caller に当たったかを発行の結果で区別します。
事例とリポジトリポリシーの対応は [E2E Tests](e2e-tests.md) の Repository Policy Cases と Claim Conditions Cases にあります。

2 つ目の対象の既定ブランチには、`.github/workflows/_e2e-reusable-issue-token.yml` を、本リポジトリの同じ名前のファイルから写して置きます。
リポジトリポリシーの `job_workflow_ref` の条件が、このファイルを指します。
Contents API で置くには、GitHub CLI の OAuth の認証に `workflow` のスコープが要り、ない場合は 2 つ目の対象を clone して push します。

2 つ目の対象の Settings → Actions → General の Access を、`Accessible from repositories owned by '<ユーザー名>' user` にします。
非公開のリポジトリの Reusable Workflow を、同じユーザーの非公開のリポジトリである試験用のリポジトリから呼ぶためです（[GitHub — Managing GitHub Actions settings for a repository](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository#allowing-access-to-components-in-a-private-repository)）。
REST API では次のコマンドで設定します。

```bash
gh api -X PUT repos/<2 つ目の対象の完全名>/actions/permissions/access -f access_level=user
```

接続情報のほかに E2E テストが使う Variables は、E2E Tests の Setup にあります。

Deployment の最初の発行の確認には、E2E テストの `_e2e-success.yml` を使えます。

## 4. Key Rotation

[Key Rotation](../user-guide/ja/rotate-key.md) の手順の中で発行を確かめるときは、E2E テストの `_e2e-success.yml` を使います。
