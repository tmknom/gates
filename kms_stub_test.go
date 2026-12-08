package main

import (
	"io"
	"net/http"
)

// kmsRequestID は、KMS の代わりのサーバーがすべての応答に付ける KMS の request ID である。
const kmsRequestID = "0f1e2d3c-4b5a-6978-8796-a5b4c3d2e1f0"

// kmsSignature は、KMS の代わりのサーバーが返す署名である。バイト列 01 02 03 は、応答の Base64 でも GitHub App JWT の Base64URL でも同じ表記になる。
const kmsSignature = "AQID"

// respondKMSSignature は、KMS の Sign の成功の応答を返す。GitHub API の代わりのサーバーは、GitHub App JWT がこの署名で終わることだけを確かめ、署名を検証しない。
func respondKMSSignature(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/x-amz-json-1.1")
	w.Header().Set("X-Amzn-Requestid", kmsRequestID)
	_, _ = io.WriteString(w, `{"KeyId":"arn:aws:kms:ap-northeast-1:123456789012:key/11111111-2222-3333-4444-555555555555","Signature":"`+kmsSignature+`","SigningAlgorithm":"RSASSA_PKCS1_V1_5_SHA_256"}`)
}

// respondKMSError は、KMS のエラーの応答を返す。
func respondKMSError(status int, code string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/x-amz-json-1.1")
		w.Header().Set("X-Amzn-Requestid", kmsRequestID)
		w.Header().Set("X-Amzn-Errortype", code)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"__type":"`+code+`","message":"`+responseBodyMarker+`"}`)
	}
}
