package tokenissuer

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/policydocument"
	"github.com/tmknom/gates/internal/repositorypolicy"
	"github.com/tmknom/gates/internal/revocation"
)

// repositoryPolicyGrantRecorder は、リポジトリポリシーを適用するデプロイで Lambda Handler が渡す Authorization の代わりに、受け取った値を記録して authz の確定関数を通す。
// 適用するデプロイでは使わない Grant が呼ばれたら、テストを失敗させる。
type repositoryPolicyGrantRecorder struct {
	t             *testing.T
	policyReadErr error
	grantErr      error
	// policyReadInstallations は、GrantPolicyRead が受け取った Installation を受け取った順に持つ
	policyReadInstallations []authz.Installation
	// grantInstallations と readings は、GrantWithRepositoryPolicies が受け取った値を受け取った順に持つ
	grantInstallations []authz.Installation
	readings           [][]authz.RepositoryPolicyReading
}

// ポリシー読み取りトークンで読んだリポジトリポリシーで発行許可を確定し、利用者に返すトークンを返す。
// GitHub App JWT は 1 回だけ作り、ポリシー読み取りトークンは利用者に返すトークンの発行より前に失効させる。
//
//trace:checks AC-ISSUANCE-011 AC-AUTHZ-014
func TestTokenIssuer_IssueInstallationAccessToken_WithRepositoryPolicies_ReturnsTokenIssuedAfterReadingRepositoryPolicies(t *testing.T) {
	signer := &signerStub{}
	stub := newGitHubStub(t, enforcedRoutes(t))

	got, outcome, err := newEnforcedTestTokenIssuer(t, signer, stub).IssueInstallationAccessToken(t.Context(), &repositoryPolicyGrantRecorder{t: t})

	if err != nil {
		t.Fatalf("IssueInstallationAccessToken returned error: %v", err)
	}
	// トークン文字列は Lambda Handler だけが取り出せるため、ポリシー読み取りトークンと異なる実効権限で見分ける
	if got, want := maps.Collect(got.EffectivePermissions().Entries()), map[string]string{"contents": "read", "metadata": "read"}; !maps.Equal(got, want) {
		t.Errorf("effective permissions = %v, want %v of the token issued with the token grant", got, want)
	}
	if outcome != revocation.Succeeded {
		t.Errorf("policy read revocation outcome = %v, want %v", outcome, revocation.Succeeded)
	}
	if signer.calls != 1 {
		t.Errorf("Sign calls = %d, want 1", signer.calls)
	}
	want := []string{
		installationPath + " Bearer " + appJWTMarker,
		issuancePath + " Bearer " + appJWTMarker,
		repositoryPolicyPath + " Bearer " + policyReadTokenMarker,
		repositoryPolicyPath + " Bearer " + policyReadTokenMarker,
		revocationPath + " Bearer " + policyReadTokenMarker,
		issuancePath + " Bearer " + appJWTMarker,
	}
	if got := stub.receivedInOrder(); !reflect.DeepEqual(got, want) {
		t.Errorf("GitHub API received %q, want %q", got, want)
	}
}

// Authorization の 2 つの確定に、解決した Installation と、要求の対象の順に並べたリポジトリポリシーの読み取り結果を渡す。
//
//trace:checks AC-AUTHZ-014
func TestTokenIssuer_IssueInstallationAccessToken_WithRepositoryPolicies_PassesInstallationAndReadingsToAuthorization(t *testing.T) {
	recorder := &repositoryPolicyGrantRecorder{t: t}

	if _, _, err := newEnforcedTestTokenIssuer(t, &signerStub{}, newGitHubStub(t, enforcedRoutes(t))).IssueInstallationAccessToken(t.Context(), recorder); err != nil {
		t.Fatalf("IssueInstallationAccessToken returned error: %v", err)
	}

	installation := resolvedInstallation(t)
	if want := []authz.Installation{installation}; !reflect.DeepEqual(recorder.policyReadInstallations, want) {
		t.Errorf("GrantPolicyRead received %+v, want %+v", recorder.policyReadInstallations, want)
	}
	if want := []authz.Installation{installation}; !reflect.DeepEqual(recorder.grantInstallations, want) {
		t.Errorf("GrantWithRepositoryPolicies received installations %+v, want %+v", recorder.grantInstallations, want)
	}
	want := [][]authz.RepositoryPolicyReading{{
		authz.NewRepositoryPolicyReading(mustParseFullName(t, allowedOwnerName+"/repo-b"), mustRepositoryID(t, repositoryIDB), policydocument.ReadRepositoryPolicy(repositorypolicy.Document(allowingDocumentOf("repo-b")))),
		authz.NewRepositoryPolicyReading(mustParseFullName(t, allowedOwnerName+"/Example-Repo"), mustRepositoryID(t, repositoryIDA), policydocument.ReadRepositoryPolicy(repositorypolicy.Document(allowingDocumentOf("Example-Repo")))),
	}}
	if !reflect.DeepEqual(recorder.readings, want) {
		t.Errorf("GrantWithRepositoryPolicies received readings %+v, want %+v", recorder.readings, want)
	}
}

// ポリシー読み取り許可を確定できなければ、ポリシー読み取りトークンを発行しない。
//
//trace:checks AC-ISSUANCE-011
func TestTokenIssuer_IssueInstallationAccessToken_WithRepositoryPolicies_PolicyReadGrantFailureIssuesNoToken(t *testing.T) {
	reason := failure.NewReason(failure.NewCondition("condition"))
	for _, want := range []failure.Failure{failure.AuthorizationDenied(reason), failure.InstallationUnavailable(reason)} {
		t.Run(want.Error()+" is returned as is", func(t *testing.T) {
			stub := newGitHubStub(t, enforcedRoutes(t))
			recorder := &repositoryPolicyGrantRecorder{t: t, policyReadErr: want}

			got, outcome, err := newEnforcedTestTokenIssuer(t, &signerStub{}, stub).IssueInstallationAccessToken(t.Context(), recorder)

			if err != want { //nolint:errorlint // 包まずに返すことを確かめるため、包んだ失敗を等しいとしない
				t.Errorf("IssueInstallationAccessToken error = %v, want %v", err, want)
			}
			if !reflect.ValueOf(got).IsZero() {
				t.Error("IssueInstallationAccessToken returned non-zero ReturnableIssuanceResult with error")
			}
			// ポリシー読み取りトークンの発行 API を呼ばないため、その失効の結果を持たない
			if !outcome.IsZero() {
				t.Errorf("policy read revocation outcome = %v, want the zero value", outcome)
			}
			assertNoRequests(t, stub, issuancePath, repositoryPolicyPath, revocationPath)
			if len(recorder.grantInstallations) != 0 {
				t.Errorf("GrantWithRepositoryPolicies was called %d times, want 0", len(recorder.grantInstallations))
			}
		})
	}
}

// 取得の失敗は発行許可を確定せずに取得の失敗の種別で終わり、ポリシー読み取りトークンの失効の結果を返す。
//
//trace:checks AC-QUALITY-001 AC-ISSUANCE-011
func TestTokenIssuer_IssueInstallationAccessToken_WithRepositoryPolicies_FetchFailureIssuesNoTokenGrant(t *testing.T) {
	handlers := enforcedRoutes(t)
	handlers[repositoryPolicyPath] = respond(http.StatusInternalServerError, requestID, responseMarker)
	stub := newGitHubStub(t, handlers)
	recorder := &repositoryPolicyGrantRecorder{t: t}

	got, outcome, err := newEnforcedTestTokenIssuer(t, &signerStub{}, stub).IssueInstallationAccessToken(t.Context(), recorder)

	if !hasKind(err, failure.KindTransientFailure) {
		t.Fatalf("IssueInstallationAccessToken error = %v, want %v", err, "transient failure")
	}
	if !reflect.ValueOf(got).IsZero() {
		t.Error("IssueInstallationAccessToken returned non-zero ReturnableIssuanceResult with error")
	}
	if outcome != revocation.Succeeded {
		t.Errorf("policy read revocation outcome = %v, want %v", outcome, revocation.Succeeded)
	}
	if len(recorder.grantInstallations) != 0 {
		t.Errorf("GrantWithRepositoryPolicies was called %d times, want 0", len(recorder.grantInstallations))
	}
	// 発行はポリシー読み取りトークンの 1 回だけである
	if n := len(stub.received(issuancePath)); n != 1 {
		t.Errorf("issuance received %d requests, want 1", n)
	}
	assertHidesValues(t, err)
}

//trace:checks AC-AUTHZ-014
func TestTokenIssuer_IssueInstallationAccessToken_WithRepositoryPolicies_TokenGrantFailureIssuesNoToken(t *testing.T) {
	want := failure.AuthorizationDenied(failure.NewReason(failure.NewCondition("repositories[%d]: condition"), failure.Position(1)))
	stub := newGitHubStub(t, enforcedRoutes(t))

	got, outcome, err := newEnforcedTestTokenIssuer(t, &signerStub{}, stub).IssueInstallationAccessToken(t.Context(), &repositoryPolicyGrantRecorder{t: t, grantErr: want})

	if err != want { //nolint:errorlint // 包まずに返すことを確かめるため、包んだ失敗を等しいとしない
		t.Errorf("IssueInstallationAccessToken error = %v, want %v", err, want)
	}
	if !reflect.ValueOf(got).IsZero() {
		t.Error("IssueInstallationAccessToken returned non-zero ReturnableIssuanceResult with error")
	}
	if outcome != revocation.Succeeded {
		t.Errorf("policy read revocation outcome = %v, want %v", outcome, revocation.Succeeded)
	}
	// 発行はポリシー読み取りトークンの 1 回だけである
	if n := len(stub.received(issuancePath)); n != 1 {
		t.Errorf("issuance received %d requests, want 1", n)
	}
}

// 利用者に返すトークンの実効対象の Repository ID が、リポジトリポリシーを読んだリポジトリの Repository ID と違えば、トークンを返さずに失効を試みる。
//
//trace:checks AC-ISSUANCE-012
func TestTokenIssuer_IssueInstallationAccessToken_WithRepositoryPolicies_RevokesTokenWithRepositoryIDDifferentFromReadRepository(t *testing.T) {
	// recreated は、リポジトリポリシーを読んだ後に repo-b を削除して作り直した場合の発行応答である
	recreated := recordedIssuance()
	recreated["repositories"] = []any{
		effectiveRepository(repositoryIDA, allowedOwnerID, allowedOwnerName+"/example-repo"),
		effectiveRepository(1234567899, allowedOwnerID, allowedOwnerName+"/repo-b"),
	}
	handlers := enforcedRoutes(t)
	handlers[issuancePath] = issuanceByKind(respond(http.StatusCreated, requestID, marshal(t, policyReadIssuanceWithMarker())), respond(http.StatusCreated, requestID, marshal(t, recreated)))
	stub := newGitHubStub(t, handlers)

	got, outcome, err := newEnforcedTestTokenIssuer(t, &signerStub{}, stub).IssueInstallationAccessToken(t.Context(), &repositoryPolicyGrantRecorder{t: t})

	verification, ok := errors.AsType[*VerificationFailure](err)
	if !ok {
		t.Fatalf("IssueInstallationAccessToken error = %v, want *VerificationFailure", err)
	}
	if verification.RevocationOutcome() != revocation.Succeeded {
		t.Errorf("RevocationOutcome() = %v, want %v", verification.RevocationOutcome(), revocation.Succeeded)
	}
	if want := "verification failure: repositories[1] id does not match the repository whose repository policy was read, " + labeledRequestID; err.Error() != want {
		t.Errorf("error message = %q, want %q", err.Error(), want)
	}
	if !reflect.ValueOf(got).IsZero() {
		t.Error("IssueInstallationAccessToken returned non-zero ReturnableIssuanceResult with error")
	}
	if outcome != revocation.Succeeded {
		t.Errorf("policy read revocation outcome = %v, want %v", outcome, revocation.Succeeded)
	}
	want := []string{"Bearer " + policyReadTokenMarker, "Bearer " + tokenMarker}
	if got := stub.received(revocationPath); !reflect.DeepEqual(got, want) {
		t.Errorf("revocation received Authorization %q, want %q", got, want)
	}
	assertHidesValues(t, err)
}

// 要求の ctx は包まずに取得の段階へ渡すため、ポリシー読み取りトークンの失効も要求の期限の 1 秒前で打ち切る。
func TestTokenIssuer_IssueInstallationAccessToken_WithRepositoryPolicies_PolicyReadRevocationEndsOneSecondBeforeRequestDeadline(t *testing.T) {
	stub := newGitHubStub(t, enforcedRoutes(t))
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	requestDeadline, _ := ctx.Deadline()

	if _, _, err := newEnforcedTestTokenIssuer(t, &signerStub{}, stub).IssueInstallationAccessToken(ctx, &repositoryPolicyGrantRecorder{t: t}); err != nil {
		t.Fatalf("IssueInstallationAccessToken returned error: %v", err)
	}

	got, ok := stub.revocationContext(t).Deadline()
	if want := requestDeadline.Add(-time.Second); !ok || !got.Equal(want) {
		t.Errorf("policy read revocation request deadline = %v (set %v), want %v", got, ok, want)
	}
}

// ポリシー読み取りトークンの失効の失敗は、発行の結果を変えず、失効の結果だけが失敗になる。
//
//trace:checks AC-ISSUANCE-011
func TestTokenIssuer_IssueInstallationAccessToken_WithRepositoryPolicies_PolicyReadRevocationFailureReturnsToken(t *testing.T) {
	handlers := enforcedRoutes(t)
	handlers[revocationPath] = respond(http.StatusInternalServerError, revocationRequestID, responseMarker)

	got, outcome, err := newEnforcedTestTokenIssuer(t, &signerStub{}, newGitHubStub(t, handlers)).IssueInstallationAccessToken(t.Context(), &repositoryPolicyGrantRecorder{t: t})

	if err != nil {
		t.Fatalf("IssueInstallationAccessToken returned error: %v", err)
	}
	// トークン文字列は Lambda Handler だけが取り出せるため、ポリシー読み取りトークンと異なる実効権限で見分ける
	if got, want := maps.Collect(got.EffectivePermissions().Entries()), map[string]string{"contents": "read", "metadata": "read"}; !maps.Equal(got, want) {
		t.Errorf("effective permissions = %v, want %v of the token issued with the token grant", got, want)
	}
	if outcome != revocation.Failed {
		t.Errorf("policy read revocation outcome = %v, want %v", outcome, revocation.Failed)
	}
}

// 利用者に返すトークンの発行 API の失敗でも、すでに試みたポリシー読み取りトークンの失効の結果を返す。
//
//trace:checks AC-ISSUANCE-011
func TestTokenIssuer_IssueInstallationAccessToken_WithRepositoryPolicies_TokenIssuanceRejected(t *testing.T) {
	handlers := enforcedRoutes(t)
	handlers[issuancePath] = issuanceByKind(
		respond(http.StatusCreated, requestID, marshal(t, policyReadIssuanceWithMarker())),
		respond(http.StatusUnprocessableEntity, requestID, `{"token":"`+tokenMarker+`","message":"`+responseMarker+`"}`),
	)
	stub := newGitHubStub(t, handlers)

	_, outcome, err := newEnforcedTestTokenIssuer(t, &signerStub{}, stub).IssueInstallationAccessToken(t.Context(), &repositoryPolicyGrantRecorder{t: t})

	if !hasKind(err, failure.KindGitHubIssuanceRejected) {
		t.Fatalf("IssueInstallationAccessToken error = %v, want %v", err, "github issuance rejected")
	}
	if outcome != revocation.Succeeded {
		t.Errorf("policy read revocation outcome = %v, want %v", outcome, revocation.Succeeded)
	}
	// 失効はポリシー読み取りトークンの 1 回だけである
	if got := stub.received(revocationPath); !reflect.DeepEqual(got, []string{"Bearer " + policyReadTokenMarker}) {
		t.Errorf("revocation received Authorization %q, want [%q]", got, "Bearer "+policyReadTokenMarker)
	}
	assertHidesValues(t, err)
}

func (g *repositoryPolicyGrantRecorder) GrantPolicyRead(installation authz.Installation) (authz.PolicyReadGrant, error) {
	g.policyReadInstallations = append(g.policyReadInstallations, installation)
	if g.policyReadErr != nil {
		return authz.PolicyReadGrant{}, g.policyReadErr
	}
	inputs := newGrantInputs(g.t, contentsRead)
	return authz.GrantPolicyRead(inputs.request, authz.NewConfig(allowedOwner(g.t), inputs.issuablePermissions, noProtectedRepositories(g.t), authz.RepositoryPolicyEnforced), installation)
}

func (g *repositoryPolicyGrantRecorder) GrantWithRepositoryPolicies(installation authz.Installation, readings []authz.RepositoryPolicyReading) (authz.TokenGrant, error) {
	g.grantInstallations = append(g.grantInstallations, installation)
	g.readings = append(g.readings, readings)
	if g.grantErr != nil {
		return authz.TokenGrant{}, g.grantErr
	}
	inputs := newGrantInputs(g.t, contentsRead)
	return authz.GrantWithRepositoryPolicies(inputs.request, authz.NewConfig(allowedOwner(g.t), inputs.issuablePermissions, noProtectedRepositories(g.t), authz.RepositoryPolicyEnforced), installation, readings)
}

func (g *repositoryPolicyGrantRecorder) Grant(authz.Installation) (authz.TokenGrant, error) {
	g.t.Error("Grant was called under repository policy enforcement")
	return authz.TokenGrant{}, unexpectedGrantCall
}
