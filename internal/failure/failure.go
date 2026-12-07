// Package failure は、発行処理がトークンを返さずに終わる失敗と、その拒否の理由である（Domain Model の「Failure Kinds」）。
package failure

// Failure は、失敗の種別のちょうど一つと、拒否の理由の組である。
// フィールドを非公開にし、ゼロ値以外は種別ごとの構築関数でしか作れないようにする。
type Failure struct {
	kind       Kind
	dependency Dependency
	// context は、作った後に前置した段階の名前と位置で、種別の表記より前に書く
	context    string
	reason     Reason
	revocation string
}

// Kind は、失敗の種別である。
type Kind int

// 失敗の種別。ゼロ値は種別を表さない。
const (
	KindInvalidRequest Kind = iota + 1
	KindAuthenticationFailure
	KindAuthorizationDenied
	KindInstallationUnavailable
	KindGitHubIssuanceRejected
	KindVerificationFailure
	KindTransientFailure
	KindInternalFailure
)

// Dependency は、一時的な障害で失敗した依存先である。エラーコードが依存先ごとに分かれるため、種別に添える。
type Dependency int

// 一時的な障害の依存先。ゼロ値は依存先を表さない。
const (
	Issuer Dependency = iota + 1
	KMS
	GitHubAPI
)

// InvalidRequest は、入力不正の失敗を作る。
func InvalidRequest(reason Reason) Failure {
	return Failure{kind: KindInvalidRequest, reason: reason}
}

// AuthenticationFailure は、認証失敗の失敗を作る。
func AuthenticationFailure(reason Reason) Failure {
	return Failure{kind: KindAuthenticationFailure, reason: reason}
}

// AuthorizationDenied は、認可拒否の失敗を作る。
func AuthorizationDenied(reason Reason) Failure {
	return Failure{kind: KindAuthorizationDenied, reason: reason}
}

// InstallationUnavailable は、Installation 利用不可の失敗を作る。
func InstallationUnavailable(reason Reason) Failure {
	return Failure{kind: KindInstallationUnavailable, reason: reason}
}

// GitHubIssuanceRejected は、GitHub 発行拒否の失敗を作る。
func GitHubIssuanceRejected(reason Reason) Failure {
	return Failure{kind: KindGitHubIssuanceRejected, reason: reason}
}

// VerificationFailure は、照合失敗の失敗を作る。
func VerificationFailure(reason Reason) Failure {
	return Failure{kind: KindVerificationFailure, reason: reason}
}

// TransientFailure は、dependency の一時的な障害の失敗を作る。
func TransientFailure(dependency Dependency, reason Reason) Failure {
	return Failure{kind: KindTransientFailure, dependency: dependency, reason: reason}
}

// InternalFailure は、内部障害の失敗を作る。
func InternalFailure(reason Reason) Failure {
	return Failure{kind: KindInternalFailure, reason: reason}
}

// Kind は、失敗の種別を返す。
func (f Failure) Kind() Kind {
	return f.kind
}

// Dependency は、一時的な障害で失敗した依存先を返す。ほかの種別では依存先を持たないため、ゼロ値を返す。
func (f Failure) Dependency() Dependency {
	return f.dependency
}

// IsZero は、構築関数を経ていないか、構築関数に拒否の理由か依存先のゼロ値を渡した失敗かを返す。
func (f Failure) IsZero() bool {
	return f.kind == 0 || f.reason.IsZero() || (f.kind == KindTransientFailure && f.dependency == 0)
}

// Prefixed は、段階の名前か位置を、種別の表記より前に足した失敗を返す。
// 下位の部品が作った失敗を、上位の部品が包む代わりに使う。包むと、拒否の理由に型で限っていない文言が入り得るため。
func (f Failure) Prefixed(c Condition, values ...Value) Failure {
	f.context = c.render(values) + ": " + f.context
	return f
}

// WithRevocationFailure は、失効を試みて失敗した理由を後ろに足した失敗を返す。
func (f Failure) WithRevocationFailure(revocation Reason) Failure {
	f.revocation += "; " + revocation.text
	return f
}

// Error は、監査記録の reason に書く拒否の理由の表記を返す。
func (f Failure) Error() string {
	return f.context + f.kind.notation() + ": " + f.reason.text + f.revocation
}

// notation は、種別の表記を返す。
func (k Kind) notation() string {
	switch k {
	case KindInvalidRequest:
		return "invalid request"
	case KindAuthenticationFailure:
		return "authentication failure"
	case KindAuthorizationDenied:
		return "authorization denied"
	case KindInstallationUnavailable:
		return "installation unavailable"
	case KindGitHubIssuanceRejected:
		return "github issuance rejected"
	case KindVerificationFailure:
		return "verification failure"
	case KindTransientFailure:
		return "transient failure"
	case KindInternalFailure:
	}
	return "internal failure"
}
