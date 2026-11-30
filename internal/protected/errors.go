package protected

import "errors"

// ErrInvalidRepositories は、保護対象の一覧が YAML Formats の書式か INV-016 を満たさないことを表す。
// 文言に含めない値は YAML Formats の「Protected Repositories」に記述する。
var ErrInvalidRepositories = errors.New("invalid protected repositories")
