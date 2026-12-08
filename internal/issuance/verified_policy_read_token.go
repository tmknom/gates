package issuance

import (
	"slices"

	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/repository"
)

// VerifiedPolicyReadToken は、ポリシー読み取り許可との照合（INV-019）を通った、照合済みのポリシー読み取りトークンである。
// 返却可能な発行結果と別の型にし、利用者に返す経路に渡せないようにする。フィールドを非公開にし、ゼロ値以外は VerifyPolicyReadToken でしか作れないようにする。
type VerifiedPolicyReadToken struct {
	token PolicyReadToken
	// targets は、ポリシー読み取り許可の対象の順に並べた、リポジトリポリシーを読む対象である
	targets []PolicyReadTarget
}

// PolicyReadTarget は、リポジトリポリシーを読む対象の完全名と、その対象に対応する照合済みの実効対象の Repository ID の組である。
// 取得の応答は読んだリポジトリを Repository ID で示さないため、ID は照合済みのポリシー読み取りトークンの実効対象から得る。
type PolicyReadTarget struct {
	fullName     repository.FullName
	repositoryID githubid.RepositoryID
}

// Token は、ポリシー読み取りトークンを返す。
func (v VerifiedPolicyReadToken) Token() PolicyReadToken {
	return v.token
}

// Targets は、リポジトリポリシーを読む対象を、ポリシー読み取り許可の対象の順に返す。
// 呼び出し元が書き換えても、照合を通った値が変わらないように写す。
func (v VerifiedPolicyReadToken) Targets() []PolicyReadTarget {
	return slices.Clone(v.targets)
}

// FullName は、ポリシー読み取り許可の表記の完全名を返す。
func (t PolicyReadTarget) FullName() repository.FullName {
	return t.fullName
}

// RepositoryID は、対象に対応する照合済みの実効対象の Repository ID を返す。
func (t PolicyReadTarget) RepositoryID() githubid.RepositoryID {
	return t.repositoryID
}
