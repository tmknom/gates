package signer

import "errors"

// 署名の固定設定の不変条件の違反で、Sign の失敗の種別ではない。
var (
	ErrInvalidClientID  = errors.New("invalid client id")
	ErrInvalidKMSKeyARN = errors.New("invalid kms key arn")
)
