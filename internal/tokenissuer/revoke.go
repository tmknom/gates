package tokenissuer

import (
	"context"
	"time"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/revocation"
)

// responseReserve は、関数の残り時間のうち、応答を書くために失効に使わない時間である。値の理由は Lambda Design の「Call Time Budget」に記述する。
const responseReserve = time.Second

// revokeAfterVerificationFailure は、照合を通らなかった発行結果にトークン文字列があれば失効を試み、照合失敗に失効の結果を添える。
// 失効を試みて失敗した場合は、照合失敗の拒否の理由の後ろに、失効の失敗の理由を足す。
func (i *TokenIssuer) revokeAfterVerificationFailure(ctx context.Context, result github.IssuanceResult, reason failure.Reason) error {
	verification := failure.VerificationFailure(reason)
	token, ok := result.Token()
	if !ok {
		return &VerificationFailure{verification: verification, outcome: revocation.NotAttempted}
	}
	ctx, cancel := revocationContext(ctx)
	defer cancel()
	if revocationReason, failed := i.client.Revoke(ctx, token); failed {
		return &VerificationFailure{verification: verification.WithRevocationFailure(revocationReason), outcome: revocation.Failed}
	}
	return &VerificationFailure{verification: verification, outcome: revocation.Succeeded}
}

// revokePolicyReadToken は、ポリシー読み取りトークンの失効を試み、その結果と、段階の error を返す。
// 失効を試みて失敗し、段階が失敗で終わる場合は、その失敗の値の後ろに失効の失敗の理由を足す。失効の失敗は失敗の種別ではないため、種別は段階の失敗のままである。
func (i *TokenIssuer) revokePolicyReadToken(ctx context.Context, token github.PolicyReadToken, stageErr error) (revocation.Outcome, error) {
	ctx, cancel := revocationContext(ctx)
	defer cancel()
	revocationReason, failed := i.client.RevokePolicyReadToken(ctx, token)
	if !failed {
		return revocation.Succeeded, stageErr
	}
	if stageErr != nil {
		stageErr = stageFailure(stageErr).WithRevocationFailure(revocationReason)
	}
	return revocation.Failed, stageErr
}

// revocationContext は、要求の ctx の中断と期限を引き継がず、要求の ctx の期限から responseReserve を除いた時刻で打ち切る ctx を作る。
// 要求の ctx の期限は関数の期限であり、失効のタイムアウトは GitHub Client が足す。
func revocationContext(ctx context.Context) (context.Context, context.CancelFunc) {
	// context.WithoutCancel は期限も外すため、先に読む
	deadline, hasDeadline := ctx.Deadline()
	revocationCtx := context.WithoutCancel(ctx)
	if !hasDeadline {
		return revocationCtx, func() {}
	}
	return context.WithDeadline(revocationCtx, deadline.Add(-responseReserve))
}
