package permission

import (
	"errors"
	"fmt"
)

// ErrMalformedPermissions の文言に権限名と水準を含めない。理由は Request and Response の「Validation」に記述する。
var ErrMalformedPermissions = errors.New("malformed permissions")

// ErrMalformedPermissionName と ErrMalformedPermissionLevel は、権限名と水準のどちらが文字種を満たさないかを表す。形式検証が、拒否の理由の条件に写すために分ける。
var (
	ErrMalformedPermissionName  = fmt.Errorf("permission name %w", errMalformedTerm)
	ErrMalformedPermissionLevel = fmt.Errorf("permission level %w", errMalformedTerm)
)

// ErrInvalidIssuablePermissions は、発行上限が INV-015 を満たさないか、組の表記の誤りか重複を含むことを表す。
var ErrInvalidIssuablePermissions = errors.New("invalid issuable permissions")

// ErrInvalidLimit は、権限の上限が INV-016 と INV-017 の条件を満たさないことを表す。
var ErrInvalidLimit = errors.New("invalid permission limit")
