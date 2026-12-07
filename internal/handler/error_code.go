package handler

import (
	"errors"

	"github.com/tmknom/gates/internal/authn"
	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/errorcode"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/signer"
	"github.com/tmknom/gates/internal/tokenissuer"
)

// errorCodesByFailureKind は、失敗の種別を sentinel error で返す部品の、その sentinel error を、エラーコードに対応づける。
// 一時的な障害だけが依存先ごとに行を分ける理由は、Lambda Design の「Failure Handling」に記述する。
// 内部障害の行は、どの種別にも当たらない失敗と同じエラーコードになるが、部品が定めた種別を表と照合できるよう明示する。
var errorCodesByFailureKind = []struct {
	kind error
	code errorcode.Code
}{
	{kind: authn.ErrAuthenticationFailure, code: errorcode.InvalidIDToken},
	{kind: authn.ErrTransientFailure, code: errorcode.IdentityVerificationUnavailable},
	{kind: authn.ErrInternalFailure, code: errorcode.InternalError},
	{kind: authz.ErrAuthorizationDenied, code: errorcode.AuthorizationDenied},
	{kind: authz.ErrInstallationUnavailable, code: errorcode.InstallationUnavailable},
	{kind: signer.ErrTransientFailure, code: errorcode.SigningUnavailable},
	{kind: signer.ErrInternalFailure, code: errorcode.InternalError},
	{kind: github.ErrTransientFailure, code: errorcode.GitHubAPIUnavailable},
	{kind: github.ErrIssuanceRejected, code: errorcode.GitHubIssuanceRejected},
	{kind: github.ErrInternalFailure, code: errorcode.InternalError},
	{kind: tokenissuer.ErrVerificationFailure, code: errorcode.IssuanceVerificationFailed},
}

// classification は、部品が返した失敗の分類の結果である。
type classification struct {
	code errorcode.Code
	// failure は、失敗がちょうど一つの種別に当たり、その種別を失敗の値で表しているときだけ持つ。hasFailure が真になる
	failure    failure.Failure
	hasFailure bool
}

// classify は、部品が返した失敗を分類し、エラーコードを決める。失敗の値と、errorCodesByFailureKind の sentinel error の両方を受け付ける。
// どの種別にも当たらない失敗と、複数の種別に当たる失敗は internal_error に写す。失敗の値と sentinel error の両方に当たる失敗と、複数の失敗の値を持つ失敗も、複数の種別に当たる失敗とする。
// 監査記録の拒否の理由を失敗の値の表記にするかも、同じ判定で決める。理由はどちらも Lambda Design の「Failure Handling」に記述する。
// panic にしないのは、回復した panic の監査記録の拒否の理由が固定の文言になり、衝突した種別を調べる手がかりが消えるためである。
func classify(err error) classification {
	failures := failuresIn(err)
	var matched []errorcode.Code
	for _, f := range failures {
		nonzero.Require(f)
		matched = append(matched, errorCodeOfFailure(f))
	}
	for _, entry := range errorCodesByFailureKind {
		if errors.Is(err, entry.kind) {
			matched = append(matched, entry.code)
		}
	}
	if len(matched) != 1 {
		return classification{code: errorcode.InternalError}
	}
	if len(failures) == 1 {
		return classification{code: matched[0], failure: failures[0], hasFailure: true}
	}
	return classification{code: matched[0]}
}

// failuresIn は、err と、err が包むエラーのうち、失敗の値をすべて返す。
// errors.As は最初の一つしか返さないため、複数の失敗の値を持つ失敗を見分けられるよう、包んだエラーをたどる。
func failuresIn(err error) []failure.Failure {
	if f, ok := err.(failure.Failure); ok { //nolint:errorlint // err 自身が失敗の値かだけを見る。包んだエラーは下でたどる
		return []failure.Failure{f}
	}
	var wrapped []error
	switch e := err.(type) { //nolint:errorlint // 包んだエラーを一段ずつ取り出す。errors.Unwrap は複数を包むエラーを扱わない
	case interface{ Unwrap() error }:
		wrapped = []error{e.Unwrap()}
	case interface{ Unwrap() []error }:
		wrapped = e.Unwrap()
	}
	var failures []failure.Failure
	for _, w := range wrapped {
		failures = append(failures, failuresIn(w)...)
	}
	return failures
}

// errorCodeOfFailure は、失敗の値の種別と、一時的な障害の依存先からエラーコードを決める。
func errorCodeOfFailure(f failure.Failure) errorcode.Code {
	switch f.Kind() {
	case failure.KindInvalidRequest:
		return errorcode.InvalidRequest
	case failure.KindAuthenticationFailure:
		return errorcode.InvalidIDToken
	case failure.KindAuthorizationDenied:
		return errorcode.AuthorizationDenied
	case failure.KindInstallationUnavailable:
		return errorcode.InstallationUnavailable
	case failure.KindGitHubIssuanceRejected:
		return errorcode.GitHubIssuanceRejected
	case failure.KindVerificationFailure:
		return errorcode.IssuanceVerificationFailed
	case failure.KindTransientFailure:
		return transientErrorCodeOf(f.Dependency())
	case failure.KindInternalFailure:
	}
	return errorcode.InternalError
}

// transientErrorCodeOf は、一時的な障害のエラーコードを依存先から決める。依存先ごとに分ける理由は Lambda Design の「Failure Handling」に記述する。
func transientErrorCodeOf(d failure.Dependency) errorcode.Code {
	switch d {
	case failure.Issuer:
		return errorcode.IdentityVerificationUnavailable
	case failure.KMS:
		return errorcode.SigningUnavailable
	case failure.GitHubAPI:
	}
	return errorcode.GitHubAPIUnavailable
}
