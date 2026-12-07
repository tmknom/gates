package failure

import "net/url"

// Value は、拒否の理由の可変の部分に入れてよい値である。
// 非公開のメソッドを持たせ、この package の型だけが満たすようにする。入れてよい値の種類は Domain Model の「Failure Kinds」に記述する。
// 文字列を持つ値は、非公開のフィールドの struct にし、値を取得する package だけが構築関数を呼べるよう静的な検査で限る。公開の名前付きの string 型にすると、どの package も型の変換で任意の文字列を入れられるため。
type Value interface {
	reasonValue()
}

// Position は、一覧の何番目かを表す位置である。要求の対象、保護対象の一覧の要素、許可 Caller、発行応答の実効対象の位置に使う。
type Position int

// Status は、依存先（GitHub API、Issuer、KMS）の応答のステータスである。
type Status int

// GitHubRequestID は、GitHub API の応答の X-GitHub-Request-Id である。
type GitHubRequestID struct {
	value string
}

// KMSRequestID は、KMS の応答の request ID である。GitHub の request ID とは別の値である。
type KMSRequestID struct {
	value string
}

// KMSErrorCode は、KMS の応答が示すエラーの種類の名前である。
type KMSErrorCode struct {
	value string
}

// RevocationRequestFailure は、GitHub Client の失効の要求の、Go の HTTP クライアントの通信の失敗である。
// 文言はライブラリが作り型で範囲を限れないため、HTTP クライアントが返す *url.Error からだけ作る。
type RevocationRequestFailure struct {
	err *url.Error
}

// NewGitHubRequestID は、GitHub API の応答のヘッダーの値から GitHub の request ID を作る。
func NewGitHubRequestID(header string) GitHubRequestID {
	return GitHubRequestID{value: header}
}

// NewKMSRequestID は、KMS の応答の request ID を作る。
func NewKMSRequestID(requestID string) KMSRequestID {
	return KMSRequestID{value: requestID}
}

// NewKMSErrorCode は、KMS の応答のエラーコードを作る。応答の本文を解釈できなければ空文字列を渡す。
func NewKMSErrorCode(code string) KMSErrorCode {
	return KMSErrorCode{value: code}
}

// NewRevocationRequestFailure は、失効の要求の通信の失敗を作る。
func NewRevocationRequestFailure(err *url.Error) RevocationRequestFailure {
	return RevocationRequestFailure{err: err}
}

// String は、ヘッダーの値を返す。
func (id GitHubRequestID) String() string {
	return id.value
}

// String は、request ID を返す。
func (id KMSRequestID) String() string {
	return id.value
}

// String は、エラーコードを返す。
func (c KMSErrorCode) String() string {
	return c.value
}

// String は、HTTP クライアントのエラーの文言を返す。
func (f RevocationRequestFailure) String() string {
	return f.err.Error()
}

func (Position) reasonValue()                 {}
func (Status) reasonValue()                   {}
func (GitHubRequestID) reasonValue()          {}
func (KMSRequestID) reasonValue()             {}
func (KMSErrorCode) reasonValue()             {}
func (RevocationRequestFailure) reasonValue() {}
