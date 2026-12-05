# GitHub OIDC Discovery

本ドキュメントでは、GitHub OIDC の Discovery エンドポイントのレスポンスを実際に取得し、その結果を記述します。

- 調査日: **2026/11/01**
- 対象URL: https://token.actions.githubusercontent.com/.well-known/openid-configuration

## 取得コマンド

```bash
curl --silent --show-error --fail \
  https://token.actions.githubusercontent.com/.well-known/openid-configuration | jq .
```

## Response

```json
{
  "issuer": "https://token.actions.githubusercontent.com",
  "jwks_uri": "https://token.actions.githubusercontent.com/.well-known/jwks",
  "subject_types_supported": [
    "public",
    "pairwise"
  ],
  "response_types_supported": [
    "id_token"
  ],
  "claims_supported": [
    "sub",
    "aud",
    "exp",
    "iat",
    "iss",
    "jti",
    "nbf",
    "ref",
    "sha",
    "repository",
    "repository_id",
    "repository_owner",
    "repository_owner_id",
    "enterprise",
    "enterprise_id",
    "run_id",
    "run_number",
    "run_attempt",
    "actor",
    "actor_id",
    "workflow",
    "workflow_ref",
    "workflow_sha",
    "head_ref",
    "base_ref",
    "event_name",
    "ref_type",
    "ref_protected",
    "environment",
    "environment_node_id",
    "job_workflow_ref",
    "job_workflow_sha",
    "repository_visibility",
    "runner_environment",
    "issuer_scope",
    "check_run_id"
  ],
  "id_token_signing_alg_values_supported": [
    "RS256"
  ],
  "scopes_supported": [
    "openid"
  ]
}
```

## TLS のバージョン

2026/12/05 に、TLS 1.3 だけを許した接続で取得できることを、次のコマンドで確かめました。

```bash
curl --silent --show-error --output /dev/null --write-out '%{http_code}\n' --verbose \
  --tlsv1.3 --tls-max 1.3 \
  https://token.actions.githubusercontent.com/.well-known/openid-configuration
```

出力のうち、TLS のバージョンと応答のステータスの行は次のとおりです。

```text
* SSL connection using TLSv1.3 / TLS_AES_128_GCM_SHA256 / x25519 / RSASSA-PSS
< HTTP/2 200
200
```
