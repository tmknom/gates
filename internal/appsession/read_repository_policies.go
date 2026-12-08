package appsession

import (
	"context"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/policydocument"
	"github.com/tmknom/gates/internal/repositorypolicy"
	"github.com/tmknom/gates/internal/revocation"
)

// repositoryPolicyFetchBudget は、リポジトリポリシーの取得の合計の予算で、最初の取得から数える。値の理由は Lambda Design の「Call Time Budget」に記述する。
const repositoryPolicyFetchBudget = 15 * time.Second

// 段階の名前と、取得の失敗の対象の位置である。段階の名前を前置する理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	conditionIssuePolicyReadToken  = failure.NewCondition("issue policy read token")
	conditionFetchRepositoryPolicy = failure.NewCondition("fetch repository policy: repositories[%d]")
)

// fetchedRepositoryPolicy は、リポジトリポリシーを読む対象と、その取得の結果の組である。
type fetchedRepositoryPolicy struct {
	target      issuance.PolicyReadTarget
	fetchResult repositorypolicy.FetchResult
}

// ReadRepositoryPolicies は、ポリシー読み取り許可でポリシー読み取りトークンを発行させて照合し、各対象のリポジトリポリシーを取得し、失効を試み、
// ポリシー読み取り許可の対象の順に、各対象のリポジトリポリシーの読み取り結果を返す。
// 取得の結果の文書は、失効を試みた後に読む。ポリシー読み取りトークンが GitHub 側に残る時間を、文書の解析で延ばさないためである。
// outcome はポリシー読み取りトークンの失効の結果で、error を返すときも返す。トークン文字列を読めなかった場合は試みなかったことを返す。
// 照合失敗は、発行と照合の操作と同じく *VerificationFailure で、利用者に返すトークンの失効を試みなかったことを持つ。
func (s *Session) ReadRepositoryPolicies(ctx context.Context, grant authz.PolicyReadGrant) ([]authz.RepositoryPolicyReading, revocation.Outcome, error) {
	nonzero.Require(s)
	fetched, outcome, err := s.fetchWithPolicyReadToken(ctx, grant)
	if err != nil {
		if f := stageFailure(err); f.Kind() == failure.KindVerificationFailure {
			return nil, outcome, &VerificationFailure{verification: f, outcome: revocation.NotAttempted}
		}
		return nil, outcome, err
	}
	readings := make([]authz.RepositoryPolicyReading, len(fetched))
	for j, f := range fetched {
		readings[j] = authz.NewRepositoryPolicyReading(f.target.FullName(), f.target.RepositoryID(), policydocument.ReadRepositoryPolicy(f.fetchResult))
	}
	return readings, outcome, nil
}

// fetchWithPolicyReadToken は、ポリシー読み取りトークンの発行、照合、各対象のリポジトリポリシーの取得、失効を行い、
// ポリシー読み取り許可の対象の順に、各対象の取得の結果と照合済みの Repository ID を返す。
// ポリシー読み取りトークンは戻り値にもエラーにも出さない。
func (s *Session) fetchWithPolicyReadToken(ctx context.Context, grant authz.PolicyReadGrant) (fetched []fetchedRepositoryPolicy, outcome revocation.Outcome, err error) {
	result, err := s.client.IssuePolicyReadToken(ctx, s.appJWT, grant)
	if err != nil {
		// 発行 API の失敗は発行結果を持たず、トークン文字列がないため失効を試みない
		return nil, revocation.NotAttempted, stageFailure(err).Prefixed(conditionIssuePolicyReadToken)
	}
	outcome = revocation.NotAttempted
	if token, ok := result.PolicyReadToken(); ok {
		// 照合、取得、panic のどれで抜けても失効を試みるよう、トークン文字列を読んだ直後に置く（Lambda Design の「GitHub App JWT」）
		defer func() { outcome, err = s.revokePolicyReadToken(ctx, token, err) }()
	}
	verified, reason, denied := issuance.VerifyPolicyReadToken(result, grant, s.allowedOwner, s.protectedRepositories, s.now())
	if denied {
		return nil, outcome, failure.VerificationFailure(reason).Prefixed(conditionIssuePolicyReadToken)
	}
	fetched, err = s.fetchRepositoryPolicies(ctx, verified)
	return fetched, outcome, err
}

// fetchRepositoryPolicies は、照合済みのポリシー読み取りトークンの対象を順に取得し、取得の失敗があれば残りを取得せずに返す。
// リポジトリポリシーがない、ファイルでない、大きすぎるという結果は失敗ではなく、残りの取得を続ける。理由は Lambda Design の「Processing Flow」に記述する。
func (s *Session) fetchRepositoryPolicies(ctx context.Context, verified issuance.VerifiedPolicyReadToken) ([]fetchedRepositoryPolicy, error) {
	// 各取得のタイムアウトは GitHub Client が足し、この期限との短いほうになる
	ctx, cancel := context.WithTimeout(ctx, repositoryPolicyFetchBudget)
	defer cancel()

	fetched := make([]fetchedRepositoryPolicy, 0, len(verified.Targets()))
	for j, target := range verified.Targets() {
		fetchResult, err := s.client.FetchRepositoryPolicy(ctx, verified.Token(), target.FullName())
		if err != nil {
			return nil, stageFailure(err).Prefixed(conditionFetchRepositoryPolicy, failure.Position(j))
		}
		fetched = append(fetched, fetchedRepositoryPolicy{target: target, fetchResult: fetchResult})
	}
	return fetched, nil
}
