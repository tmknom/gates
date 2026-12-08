// Package repositorypolicy は、リポジトリポリシー、その取得の結果と状態、対象 1 件についての RULE-016 の判定である。
// 値は文書の書式によらずに作り、文書からの読み取りと INV-017 のうち文書に課す条件は、書式を読む側が持つ。
package repositorypolicy

import "github.com/tmknom/gates/internal/allowedcaller"

// Policy は、リポジトリポリシーである。許可 Caller の集合は空でもよい。
type Policy struct {
	allowedCallers allowedcaller.Set
}

// New は、許可 Caller の集合からリポジトリポリシーを作る。
func New(allowedCallers allowedcaller.Set) Policy {
	return Policy{allowedCallers: allowedCallers}
}
