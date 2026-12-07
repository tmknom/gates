package repository

import (
	"errors"
	"fmt"
)

// エラー文言に入力の値を含めない。形式検証を通らなかった要求対象は、ログに残さないため。
var (
	ErrInvalidFullName  = errors.New("invalid full name")
	ErrInvalidOwnerName = errors.New("invalid owner name")
)

// 満たさなかった文字種と長さの条件である。形式検証が、どの条件で拒否したかを拒否の理由の条件に写すために分ける。
var (
	ErrEmptyOwnerName          = errors.New("must not be empty")
	ErrOwnerNameCharacter      = errors.New("must consist of ASCII letters, digits, or '-'")
	ErrRepositoryNameCharacter = errors.New("must consist of ASCII letters, digits, '-', '_', or '.'")
	ErrRepositoryNameLength    = fmt.Errorf("must be 1 to %d characters", maxRepositoryNameLength)
)
