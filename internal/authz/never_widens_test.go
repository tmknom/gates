package authz_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/repositorypolicy"
	"github.com/tmknom/gates/internal/request"
	"github.com/tmknom/gates/internal/stringclaims"
)

// このファイルのテストは、Domain Strategy の「上限は主体ごとに重なり、どれも狭めるだけである」を小さな範囲の総当たりで確かめる。
// 各テストは、性質の前提を満たす入力が総当たりに一つもなければ失敗にする。性質を確かめないまま通らないようにするため。

// authorizationInput は、総当たりの一つの入力で、Caller を確定した JWT の文字列の Claim と発行要求の組である。
type authorizationInput struct {
	claims       map[string]string
	repositories []string
	permissions  map[string]string
	tokenRequest request.TokenRequest
}

// candidateAllowedCaller は、許可 Caller を作る前の Claim の条件と権限の上限である。Caller が当たるかを、テストが条件から判定するために持つ。
type candidateAllowedCaller struct {
	condition []allowedcaller.ClaimConditionPair
	limit     map[string]string
}

// candidatePolicy は、リポジトリポリシーの状態の候補と、失敗の表示に使う説明である。
type candidatePolicy struct {
	description string
	state       repositorypolicy.State
}

// enforcementCase は、リポジトリポリシーを適用するデプロイの総当たりの一つの入力で、要求、保護対象の一覧、要求の対象ごとのリポジトリポリシーの組である。
type enforcementCase struct {
	input     authorizationInput
	protected []protected.Repository
	policies  []candidatePolicy
}

// allIssuablePermissionNotations は、総当たりの要求のどの Permission Entry も含む発行上限である。発行上限のほかの上限を確かめるテストで、発行上限が判定を隠さないようにする。
var allIssuablePermissionNotations = []string{"contents:read", "contents:write", "issues:read", "issues:write"}

// enforcementIssuablePermissionNotations は、リポジトリポリシーを適用するデプロイのテストの発行上限である。
// issues:write を含めず、リポジトリポリシーが許しても発行上限が拒否する要求を作る。
var enforcementIssuablePermissionNotations = []string{"contents:read", "contents:write", "issues:read"}

// Claim の条件の組を一つ加えた許可 Caller を持つ保護対象の一覧が許す要求は、加える前の一覧も許す（RULE-017）。
// 許可 Caller の集合が 2 つの許可 Caller を持つ場合と、Claims Set にある名前とない名前の組を加える場合を含める。
//
//trace:checks AC-AUTHZ-018
func TestAuthorize_AddingAClaimConditionNeverWidens(t *testing.T) {
	added := []allowedcaller.ClaimConditionPair{
		{Name: "event_name", Value: "push"},
		{Name: "event_name", Value: "pull_request"},
		{Name: "job_workflow_ref", Value: callerRepository + "/.github/workflows/release.yml@refs/heads/main"},
	}
	inputs := authorizationInputs(t)
	allowed := 0
	for _, before := range candidateAllowedCallerLists() {
		for k := range before {
			for _, pair := range added {
				after := slices.Clone(before)
				after[k].condition = append(slices.Clone(after[k].condition), pair)
				afterSet, ok := newCandidateSet(t, after)
				if !ok {
					continue
				}
				beforeConfig := protectedConfig(t, allIssuablePermissionNotations, protectedRepository(t, 200, "app", mustNewCandidateSet(t, before)))
				afterConfig := protectedConfig(t, allIssuablePermissionNotations, protectedRepository(t, 200, "app", afterSet))
				for _, in := range inputs {
					if authorizes(t, in.authenticated(t), afterConfig) {
						allowed++
						if !authorizes(t, in.authenticated(t), beforeConfig) {
							t.Fatalf("adding %v to allowed caller %d of %v allows %s, but the allowed callers before do not", pair, k, before, in)
						}
					}
				}
			}
		}
	}
	if allowed == 0 {
		t.Fatal("no input was allowed after adding a claim condition, so the property was not exercised")
	}
}

// 許可 Caller を一つ除いた保護対象の一覧が許す要求は、除く前の一覧も許す（RULE-015、RULE-017）。
// 許可 Caller を一つだけ持つ集合から除いた、許可 Caller のない保護対象を含める。
//
//trace:checks AC-AUTHZ-011 AC-AUTHZ-018
func TestAuthorize_RemovingAnAllowedCallerNeverWidens(t *testing.T) {
	inputs := authorizationInputs(t)
	allowed := 0
	for _, before := range candidateAllowedCallerLists() {
		for k := range before {
			after := slices.Delete(slices.Clone(before), k, k+1)
			beforeConfig := protectedConfig(t, allIssuablePermissionNotations, protectedRepository(t, 200, "app", mustNewCandidateSet(t, before)))
			afterConfig := protectedConfig(t, allIssuablePermissionNotations, protectedRepository(t, 200, "app", mustNewCandidateSet(t, after)))
			for _, in := range inputs {
				if authorizes(t, in.authenticated(t), afterConfig) {
					allowed++
					if !authorizes(t, in.authenticated(t), beforeConfig) {
						t.Fatalf("removing allowed caller %d from %v allows %s, but the allowed callers before do not", k, before, in)
					}
				}
			}
		}
	}
	if allowed == 0 {
		t.Fatal("no input was allowed after removing an allowed caller, so the property was not exercised")
	}
}

// Caller が当たらない許可 Caller を加えた保護対象の一覧が許す要求は、加える前の一覧も許す。
// 当たらない許可 Caller の権限の上限は、権限の上限の和に入らない（RULE-017）。
//
//trace:checks AC-AUTHZ-018
func TestAuthorize_AddingAnUnmatchedAllowedCallerNeverWidens(t *testing.T) {
	inputs := authorizationInputs(t)
	allowed := 0
	for _, before := range candidateAllowedCallerLists() {
		for _, added := range candidateAllowedCallers() {
			afterSet, ok := newCandidateSet(t, append(slices.Clone(before), added))
			if !ok {
				continue
			}
			beforeConfig := protectedConfig(t, allIssuablePermissionNotations, protectedRepository(t, 200, "app", mustNewCandidateSet(t, before)))
			afterConfig := protectedConfig(t, allIssuablePermissionNotations, protectedRepository(t, 200, "app", afterSet))
			for _, in := range inputs {
				if added.matchedBy(in.claims) {
					continue
				}
				if authorizes(t, in.authenticated(t), afterConfig) {
					allowed++
					if !authorizes(t, in.authenticated(t), beforeConfig) {
						t.Fatalf("adding unmatched allowed caller %v to %v allows %s, but the allowed callers before do not", added, before, in)
					}
				}
			}
		}
	}
	if allowed == 0 {
		t.Fatal("no input was allowed after adding an unmatched allowed caller, so the property was not exercised")
	}
}

// 保護対象を一つ加えた保護対象の一覧が許す要求は、加える前の一覧も許す（RULE-015）。
// 加える前の一覧は、保護対象のない一覧と、要求の対象の一つ（app か lib）を保護対象にした一覧で、もう一方を加える。
//
//trace:checks AC-AUTHZ-011
func TestAuthorize_AddingAProtectedRepositoryNeverWidens(t *testing.T) {
	type addition struct {
		before    []protected.Repository
		added     protected.Repository
		addedName string
	}
	lists := candidateAllowedCallerLists()
	var additions []addition
	for _, added := range lists {
		app := protectedRepository(t, 200, "app", mustNewCandidateSet(t, added))
		lib := protectedRepository(t, 201, "lib", mustNewCandidateSet(t, added))
		additions = append(additions, addition{added: app, addedName: "app"}, addition{added: lib, addedName: "lib"})
		for _, existing := range lists {
			additions = append(additions,
				addition{before: []protected.Repository{protectedRepository(t, 201, "lib", mustNewCandidateSet(t, existing))}, added: app, addedName: "app"},
				addition{before: []protected.Repository{protectedRepository(t, 200, "app", mustNewCandidateSet(t, existing))}, added: lib, addedName: "lib"},
			)
		}
	}
	inputs := authorizationInputs(t)
	allowed := 0
	for _, a := range additions {
		beforeConfig := protectedConfig(t, allIssuablePermissionNotations, a.before...)
		afterConfig := protectedConfig(t, allIssuablePermissionNotations, append(slices.Clone(a.before), a.added)...)
		for _, in := range inputs {
			if authorizes(t, in.authenticated(t), afterConfig) {
				allowed++
				if !authorizes(t, in.authenticated(t), beforeConfig) {
					t.Fatalf("adding protected repository %s to %d protected repositories allows %s, but the list before does not", a.addedName, len(a.before), in)
				}
			}
		}
	}
	if allowed == 0 {
		t.Fatal("no input was allowed after adding a protected repository, so the property was not exercised")
	}
}

// Permission Entry を一つ除いた発行上限が許す要求は、除く前の発行上限も許す（RULE-010）。
// 発行上限は、総当たりの権限名と水準の組の、空でないすべての部分集合である。
//
//trace:checks AC-AUTHZ-009
func TestAuthorize_RemovingAnIssuablePermissionEntryNeverWidens(t *testing.T) {
	inputs := authorizationInputs(t)
	allowed := 0
	for _, before := range nonEmptySubsets(allIssuablePermissionNotations) {
		for k := range before {
			after := slices.Delete(slices.Clone(before), k, k+1)
			if len(after) == 0 {
				continue
			}
			beforeConfig := protectedConfig(t, before)
			afterConfig := protectedConfig(t, after)
			for _, in := range inputs {
				if authorizes(t, in.authenticated(t), afterConfig) {
					allowed++
					if !authorizes(t, in.authenticated(t), beforeConfig) {
						t.Fatalf("removing %s from issuable permissions %v allows %s, but the issuable permissions before do not", before[k], before, in)
					}
				}
			}
		}
	}
	if allowed == 0 {
		t.Fatal("no input was allowed after removing an issuable permission entry, so the property was not exercised")
	}
}

// リポジトリポリシーを適用するデプロイで発行許可を確定した要求は、同じ固定設定で適用しないデプロイでも、事前認可の認可条件を満たす（RULE-016）。
// 発行上限は issues:write を含まず、リポジトリポリシーが issues:write を許す入力を含める。
func TestGrantWithRepositoryPolicies_GrantedRequestIsAuthorizedWithoutEnforcement(t *testing.T) {
	granted := 0
	for _, c := range enforcementCases(t) {
		_, err := authz.GrantWithRepositoryPolicies(c.input.authenticated(t), c.config(t, authz.RepositoryPolicyEnforced), mustNewInstallation(t, allowedOwnerID, false), c.readings(t))
		if err != nil {
			if !hasKind(err, failure.KindAuthorizationDenied) {
				t.Fatalf("GrantWithRepositoryPolicies(%s) returned %v, want nil or authorization denied", c.input, err)
			}
			continue
		}
		granted++
		if !authorizes(t, c.input.authenticated(t), c.config(t, authz.RepositoryPolicyNotEnforced)) {
			t.Fatalf("%s is granted with repository policies %v, but is not authorized without enforcement", c.input, c.policies)
		}
	}
	if granted == 0 {
		t.Fatal("no request was granted with repository policies, so the property was not exercised")
	}
}

// 保護対象の一覧が拒否する要求を、リポジトリポリシーが許しても、発行許可は確定しない。逆も同じ（RULE-016）。
// 発行上限が許す入力のうちに、保護対象の一覧だけが拒否する入力と、リポジトリポリシーだけが拒否する入力が、どちらも現れることを確かめる。
// 発行上限が拒否する入力は、保護対象の一覧より先に発行上限で拒否され、二つの上限のどちらが勝つかを確かめないため数えない。
//
//trace:checks AC-AUTHZ-016
func TestGrantWithRepositoryPolicies_NeitherCeilingOverridesTheOther(t *testing.T) {
	onlyListDenies, onlyPolicyDenies := 0, 0
	for _, c := range enforcementCases(t) {
		cfg := c.config(t, authz.RepositoryPolicyEnforced)
		req := c.input.tokenRequest
		claims := stringclaims.New(c.input.claims)
		_, listDenies := cfg.ProtectedRepositories().Authorize(claims, req.Repositories(), req.Permissions())
		policyDenies := slices.ContainsFunc(c.policies, func(p candidatePolicy) bool {
			_, denied := p.state.Authorize(claims, req.Permissions())
			return denied
		})
		issuableAllows := cfg.IssuablePermissions().Contains(req.Permissions())
		switch {
		case !issuableAllows:
		case listDenies && !policyDenies:
			onlyListDenies++
		case policyDenies && !listDenies:
			onlyPolicyDenies++
		}
		_, err := authz.GrantWithRepositoryPolicies(c.input.authenticated(t), cfg, mustNewInstallation(t, allowedOwnerID, false), c.readings(t))
		if err == nil && (listDenies || policyDenies) {
			t.Fatalf("%s is granted with repository policies %v, but protected repositories deny it: %t, a repository policy denies it: %t", c.input, c.policies, listDenies, policyDenies)
		}
		if err != nil && !hasKind(err, failure.KindAuthorizationDenied) {
			t.Fatalf("GrantWithRepositoryPolicies(%s) returned %v, want authorization denied", c.input, err)
		}
	}
	if onlyListDenies == 0 || onlyPolicyDenies == 0 {
		t.Fatalf("inputs denied only by protected repositories: %d, only by a repository policy: %d, want both to be exercised", onlyListDenies, onlyPolicyDenies)
	}
}

// authorizationInputs は、総当たりの入力を作る。
// Claim は、repository_id が Caller のリポジトリかほかのリポジトリか、ref が main か dev かを変え、event_name を常に持つ。
// 要求は、許可オーナーの app、lib、その両方を対象に、contents と issues の権限名を read か write で要求する、空でないすべての組である。
func authorizationInputs(t *testing.T) []authorizationInput {
	t.Helper()
	var inputs []authorizationInput
	for _, repositoryID := range []string{strconv.Itoa(callerRepositoryID), "9999"} {
		for _, ref := range []string{"refs/heads/main", "refs/heads/dev"} {
			claims := map[string]string{"repository_id": repositoryID, "repository": callerRepository, "ref": ref, "event_name": "push"}
			for _, repositories := range [][]string{{"Example-Org/app"}, {"Example-Org/lib"}, {"Example-Org/app", "Example-Org/lib"}} {
				for _, permissions := range candidatePermissions() {
					inputs = append(inputs, authorizationInput{claims: claims, repositories: repositories, permissions: permissions, tokenRequest: mustTokenRequest(t, repositories, permissions)})
				}
			}
		}
	}
	return inputs
}

func (in authorizationInput) authenticated(t *testing.T) authz.AuthenticatedTokenRequest {
	t.Helper()
	return authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), stringclaims.New(in.claims), in.tokenRequest)
}

func (in authorizationInput) String() string {
	return fmt.Sprintf("claims %v requesting %v %v", in.claims, in.repositories, in.permissions)
}

// candidatePermissions は、contents と issues の権限名を、要求しないか read か write で要求する、空でないすべての Permissions を作る。
func candidatePermissions() []map[string]string {
	var result []map[string]string
	for _, contents := range []string{"", "read", "write"} {
		for _, issues := range []string{"", "read", "write"} {
			levels := map[string]string{}
			if contents != "" {
				levels["contents"] = contents
			}
			if issues != "" {
				levels["issues"] = issues
			}
			if len(levels) > 0 {
				result = append(result, levels)
			}
		}
	}
	return result
}

// candidateAllowedCallerLists は、許可 Caller の集合の候補で、空の集合と、Claim の条件の異なる許可 Caller を 2 つまで持つすべての集合である。
func candidateAllowedCallerLists() [][]candidateAllowedCaller {
	callers := candidateAllowedCallers()
	lists := [][]candidateAllowedCaller{nil}
	for i, first := range callers {
		lists = append(lists, []candidateAllowedCaller{first})
		for _, second := range callers[i+1:] {
			if !slices.Equal(first.condition, second.condition) {
				lists = append(lists, []candidateAllowedCaller{first, second})
			}
		}
	}
	return lists
}

// candidateAllowedCallers は、Claim の条件と権限の上限の組の候補である。
// Claim の条件は、必須の組だけのものと、ref を main か dev で加えたもので、権限の上限は、contents の read、contents の write、issues の write の一つである。
func candidateAllowedCallers() []candidateAllowedCaller {
	conditions := [][]allowedcaller.ClaimConditionPair{requiredCondition(), conditionWithRef("refs/heads/main"), conditionWithRef("refs/heads/dev")}
	limits := []map[string]string{{"contents": "read"}, {"contents": "write"}, {"issues": "write"}}
	var callers []candidateAllowedCaller
	for _, condition := range conditions {
		for _, limit := range limits {
			callers = append(callers, candidateAllowedCaller{condition: condition, limit: limit})
		}
	}
	return callers
}

// requiredCondition は、Caller のリポジトリを示す必須の組だけの Claim の条件である。
func requiredCondition() []allowedcaller.ClaimConditionPair {
	return []allowedcaller.ClaimConditionPair{{Name: "repository_id", Value: strconv.Itoa(callerRepositoryID)}, {Name: "repository", Value: callerRepository}}
}

// conditionWithRef は、必須の組に ref の組を加えた Claim の条件である。
func conditionWithRef(ref string) []allowedcaller.ClaimConditionPair {
	return append(requiredCondition(), allowedcaller.ClaimConditionPair{Name: "ref", Value: ref})
}

// matchedBy は、RULE-017 のとおり、Claim の条件のすべての組と同じ名前の Claim があり、値が等しいかを返す。
func (c candidateAllowedCaller) matchedBy(claims map[string]string) bool {
	for _, pair := range c.condition {
		if value, ok := claims[pair.Name]; !ok || value != pair.Value {
			return false
		}
	}
	return true
}

func (c candidateAllowedCaller) String() string {
	return fmt.Sprintf("{%v %v}", c.condition, c.limit)
}

// newCandidateSet は、候補から許可 Caller の集合を作る。Claim の条件がまったく同じ許可 Caller が重複して集合を作れなければ false を返す。
func newCandidateSet(t *testing.T, callers []candidateAllowedCaller) (allowedcaller.Set, bool) {
	t.Helper()
	allowedCallers := make([]allowedcaller.AllowedCaller, len(callers))
	for i, c := range callers {
		condition, invalid := allowedcaller.NewClaimCondition(c.condition)
		if invalid != nil {
			t.Fatalf("NewClaimCondition(%v) returned %+v", c.condition, invalid)
		}
		allowedCallers[i] = allowedcaller.NewAllowedCaller(condition, mustNewLimit(t, c.limit))
	}
	set, duplicate := allowedcaller.NewSet(allowedCallers)
	return set, duplicate == nil
}

func mustNewLimit(t *testing.T, levels map[string]string) permission.Limit {
	t.Helper()
	entries := make([]permission.LimitEntry, 0, len(levels))
	for name, level := range levels {
		entries = append(entries, permission.LimitEntry{Name: name, Level: level})
	}
	limit, err := permission.NewLimit(entries)
	if err != nil {
		t.Fatalf("NewLimit(%v) returned error: %v", levels, err)
	}
	return limit
}

func mustNewCandidateSet(t *testing.T, callers []candidateAllowedCaller) allowedcaller.Set {
	t.Helper()
	set, ok := newCandidateSet(t, callers)
	if !ok {
		t.Fatalf("NewSet(%v) returned duplicates", callers)
	}
	return set
}

func protectedRepository(t *testing.T, id int64, name string, allowedCallers allowedcaller.Set) protected.Repository {
	t.Helper()
	return protected.NewRepository(mustRepositoryID(t, id), name, allowedCallers)
}

// protectedConfig は、リポジトリポリシーを適用しないデプロイの、issuable の発行上限と、repositories の保護対象の一覧からなる認可の固定設定を作る。
func protectedConfig(t *testing.T, issuable []string, repositories ...protected.Repository) authz.Config {
	t.Helper()
	return authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuable...), mustNewProtectedRepositories(t, repositories...), authz.RepositoryPolicyNotEnforced)
}

// authorizes は、事前認可が成立するかを返す。認可拒否のほかの失敗（内部障害）は、テストの入力の作り誤りとして止める。拒否として数えると、性質を確かめないまま通るため。
func authorizes(t *testing.T, req authz.AuthenticatedTokenRequest, cfg authz.Config) bool {
	t.Helper()
	err := authz.Authorize(req, cfg)
	if err != nil && !hasKind(err, failure.KindAuthorizationDenied) {
		t.Fatalf("Authorize returned %v, want nil or authorization denied", err)
	}
	return err == nil
}

// nonEmptySubsets は、notations の空でないすべての部分集合を、元の順のまま作る。
func nonEmptySubsets(notations []string) [][]string {
	var subsets [][]string
	for mask := 1; mask < 1<<len(notations); mask++ {
		var subset []string
		for i, notation := range notations {
			if mask&(1<<i) != 0 {
				subset = append(subset, notation)
			}
		}
		subsets = append(subsets, subset)
	}
	return subsets
}

// enforcementCases は、総当たりの入力ごとに、保護対象のない一覧か app を保護対象にした一覧と、要求の対象ごとのリポジトリポリシーの状態のすべての組を作る。
func enforcementCases(t *testing.T) []enforcementCase {
	t.Helper()
	protectedLists := [][]protected.Repository{nil}
	for _, callers := range candidateAllowedCallerLists() {
		protectedLists = append(protectedLists, []protected.Repository{protectedRepository(t, 200, "app", mustNewCandidateSet(t, callers))})
	}
	policies := candidatePolicies(t)
	var cases []enforcementCase
	for _, in := range authorizationInputs(t) {
		for _, list := range protectedLists {
			for _, perTarget := range policyCombinations(policies, len(in.repositories)) {
				cases = append(cases, enforcementCase{input: in, protected: list, policies: perTarget})
			}
		}
	}
	return cases
}

func (c enforcementCase) config(t *testing.T, enforcement authz.RepositoryPolicyEnforcement) authz.Config {
	t.Helper()
	return authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, enforcementIssuablePermissionNotations...), mustNewProtectedRepositories(t, c.protected...), enforcement)
}

func (c enforcementCase) readings(t *testing.T) []authz.RepositoryPolicyReading {
	t.Helper()
	states := make([]repositorypolicy.State, len(c.policies))
	for i, p := range c.policies {
		states[i] = p.state
	}
	return readingsOf(t, c.input.repositories, states)
}

// candidatePolicies は、対象 1 件のリポジトリポリシーの状態の候補で、ファイルがない状態、許可 Caller のない有効なリポジトリポリシー、許可 Caller を 1 つか 2 つ持つ有効なリポジトリポリシーである。
func candidatePolicies(t *testing.T) []candidatePolicy {
	t.Helper()
	requiredContentsRead := candidateAllowedCaller{condition: requiredCondition(), limit: map[string]string{"contents": "read"}}
	requiredContentsWrite := candidateAllowedCaller{condition: requiredCondition(), limit: map[string]string{"contents": "write"}}
	mainIssuesWrite := candidateAllowedCaller{condition: conditionWithRef("refs/heads/main"), limit: map[string]string{"issues": "write"}}
	devContentsWrite := candidateAllowedCaller{condition: conditionWithRef("refs/heads/dev"), limit: map[string]string{"contents": "write"}}
	policies := []candidatePolicy{
		{description: "not found", state: repositorypolicy.PolicyNotFound()},
		{description: "no allowed callers", state: repositorypolicy.ValidPolicy(repositorypolicy.New(mustNewCandidateSet(t, nil)))},
	}
	for _, callers := range [][]candidateAllowedCaller{{requiredContentsWrite}, {mainIssuesWrite}, {requiredContentsRead, devContentsWrite}} {
		policies = append(policies, candidatePolicy{description: fmt.Sprint(callers), state: repositorypolicy.ValidPolicy(repositorypolicy.New(mustNewCandidateSet(t, callers)))})
	}
	return policies
}

func (p candidatePolicy) String() string {
	return p.description
}

// policyCombinations は、n 件の対象のそれぞれに候補のどれかを当てる、すべての組を作る。
func policyCombinations(candidates []candidatePolicy, n int) [][]candidatePolicy {
	combinations := [][]candidatePolicy{nil}
	for range n {
		var next [][]candidatePolicy
		for _, prefix := range combinations {
			for _, c := range candidates {
				next = append(next, append(slices.Clone(prefix), c))
			}
		}
		combinations = next
	}
	return combinations
}
