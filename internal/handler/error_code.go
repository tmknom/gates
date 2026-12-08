package handler

import (
	"github.com/tmknom/gates/internal/errorcode"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/nonzero"
)

// classification は、部品が返した失敗の分類の結果である。
type classification struct {
	code errorcode.Code
	// failures は、失敗が持つ失敗の値である。監査記録の拒否の理由は、これだけから作る
	failures []failure.Failure
}

// classify は、部品が返した失敗を、失敗の値の種別と依存先で分類し、エラーコードを決める。
// 失敗の値を持たない失敗と、複数の失敗の値を持つ失敗は、ちょうど一つの種別に当たらない失敗として internal_error に写す。理由は Lambda Design の「Failure Handling」に記述する。
// panic にしないのは、回復した panic の監査記録の拒否の理由が固定の文言になり、衝突した種別を調べる手がかりが消えるためである。
func classify(err error) classification {
	failures := failuresIn(err)
	for _, f := range failures {
		nonzero.Require(f)
	}
	if len(failures) != 1 {
		return classification{code: errorcode.InternalError, failures: failures}
	}
	return classification{code: errorCodeOfFailure(failures[0]), failures: failures}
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
