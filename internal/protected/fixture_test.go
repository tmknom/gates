package protected

import (
	"testing"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/repository"
)

// validRepositories は、YAML Formats の書式の例と同じ内容の保護対象の一覧である。
func validRepositories(t *testing.T) Repositories {
	t.Helper()
	return mustNewRepositories(t,
		NewRepository(mustRepositoryID(t, 200), "platform-infra", mustNewSet(t,
			mustNewAllowedCaller(t, []string{"repository_id", "100", "repository", "tmknom/deploy-tools", "ref", "refs/heads/main"}, map[string]string{"contents": "write", "pull_requests": "read"}),
		)),
		NewRepository(mustRepositoryID(t, 201), "audit-records", mustNewSet(t)),
	)
}

func mustNewRepositories(t *testing.T, repositories ...Repository) Repositories {
	t.Helper()
	r, invalid := NewRepositories(repositories)
	if invalid != nil {
		t.Fatalf("NewRepositories returned %+v", invalid)
	}
	return r
}

func mustNewSet(t *testing.T, callers ...allowedcaller.AllowedCaller) allowedcaller.Set {
	t.Helper()
	set, duplicate := allowedcaller.NewSet(callers)
	if duplicate != nil {
		t.Fatalf("NewSet returned duplicates %v", duplicate.Indexes)
	}
	return set
}

// mustNewAllowedCaller は、名前と値を交互に並べた Claim の条件と、権限の上限の水準から、許可 Caller を作る。
func mustNewAllowedCaller(t *testing.T, nameValues []string, levels map[string]string) allowedcaller.AllowedCaller {
	t.Helper()
	pairs := make([]allowedcaller.ClaimConditionPair, 0, len(nameValues)/2)
	for i := 0; i+1 < len(nameValues); i += 2 {
		pairs = append(pairs, allowedcaller.ClaimConditionPair{Name: nameValues[i], Value: nameValues[i+1]})
	}
	condition, invalid := allowedcaller.NewClaimCondition(pairs)
	if invalid != nil {
		t.Fatalf("NewClaimCondition(%q) returned %+v", nameValues, invalid)
	}
	entries := make([]permission.LimitEntry, 0, len(levels))
	for name, level := range levels {
		entries = append(entries, permission.LimitEntry{Name: name, Level: level})
	}
	limit, err := permission.NewLimit(entries)
	if err != nil {
		t.Fatalf("NewLimit(%v) returned error: %v", levels, err)
	}
	return allowedcaller.NewAllowedCaller(condition, limit)
}

func mustRepositoryID(t *testing.T, value int64) githubid.RepositoryID {
	t.Helper()
	id, err := githubid.NewRepositoryID(value)
	if err != nil {
		t.Fatalf("NewRepositoryID(%d) returned error: %v", value, err)
	}
	return id
}

func mustParseFullName(t *testing.T, s string) repository.FullName {
	t.Helper()
	f, err := repository.ParseFullName(s)
	if err != nil {
		t.Fatalf("ParseFullName(%q) returned error: %v", s, err)
	}
	return f
}

func mustNewPermissions(t *testing.T, levels map[string]string) permission.Permissions {
	t.Helper()
	p, err := permission.NewPermissions(levels)
	if err != nil {
		t.Fatalf("NewPermissions(%v) returned error: %v", levels, err)
	}
	return p
}
