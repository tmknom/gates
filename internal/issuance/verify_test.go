package issuance_test

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/permission"
)

func TestVerify_ReturnsReturnableResult(t *testing.T) {
	result := issuance.NewResult(recordedItems(t))

	got, reason, denied := verifyResult(t, result, contentsRead)
	if denied {
		t.Fatalf("Verify denied: %s", reason)
	}
	if token, _ := result.Token(); got.Token() != token {
		t.Errorf("Token() is not the token of the issuance result")
	}
	if !got.ExpiresAt().Equal(expiresAt) {
		t.Errorf("ExpiresAt() = %v, want %v", got.ExpiresAt(), expiresAt)
	}
	if want := mustNewPermissions(t, map[string]string{"contents": "read", "metadata": "read"}); !got.EffectivePermissions().Equal(want) {
		t.Errorf("EffectivePermissions() is not equal to {contents:read, metadata:read}")
	}
	// 成功応答の repositories は GitHub 応答の full_name で示すため、要求の表記ではなく発行結果の表記と順序のまま持つ
	wantNames := []string{allowedOwnerName + "/example-repo", allowedOwnerName + "/repo-b"}
	if names := fullNames(got.EffectiveRepositories()); !reflect.DeepEqual(names, wantNames) {
		t.Errorf("EffectiveRepositories() full names = %v, want %v", names, wantNames)
	}
	if ids := []int64{got.EffectiveRepositories()[0].RepositoryID(), got.EffectiveRepositories()[1].RepositoryID()}; !reflect.DeepEqual(ids, []int64{repositoryIDA, repositoryIDB}) {
		t.Errorf("EffectiveRepositories() ids = %v, want %v", ids, []int64{repositoryIDA, repositoryIDB})
	}
}

func TestVerify_Accepts(t *testing.T) {
	tests := []struct {
		name   string
		modify func(t *testing.T, items *issuance.Items)
	}{
		{name: "allowed permissions without implied permissions are accepted", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectivePermissions = permissionsItem(t, map[string]string{"contents": "read"})
		}},
		{name: "token of 520 characters is accepted", modify: func(_ *testing.T, items *issuance.Items) {
			items.Token = issuance.NewItem(issuance.NewInstallationAccessToken("ghs_"+strings.Repeat("a", 516)), true)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := recordedItems(t)
			tt.modify(t, &items)
			if _, reason, denied := verifyResult(t, issuance.NewResult(items), contentsRead); denied {
				t.Errorf("Verify denied: %s", reason)
			}
		})
	}
}

// grantedPermissions は、複数の権限と読み取り以外の水準を含む発行許可の Permissions である。
var grantedPermissions = map[string]string{"contents": "write", "issues": "read"}

//trace:checks AC-ISSUANCE-010
func TestVerify_AcceptsGrantedPermissionsWithImpliedPermissions(t *testing.T) {
	items := recordedItems(t)
	items.EffectivePermissions = permissionsItem(t, map[string]string{"contents": "write", "issues": "read", "metadata": "read"})

	got, reason, denied := verifyResult(t, issuance.NewResult(items), grantedPermissions)
	if denied {
		t.Fatalf("Verify denied: %s", reason)
	}
	if want := mustNewPermissions(t, map[string]string{"contents": "write", "issues": "read", "metadata": "read"}); !got.EffectivePermissions().Equal(want) {
		t.Errorf("EffectivePermissions() is not equal to the permissions of the issuance result")
	}
}

// GitHub App に付与されていない権限を GitHub が除くか水準を下げて発行しても、トークンを返さないことを確かめる。
//
//trace:checks AC-AUTHZ-008
func TestVerify_RejectsPermissionsDifferentFromTokenGrant(t *testing.T) {
	tests := []struct {
		name        string
		permissions map[string]string
	}{
		{name: "issuance result without a granted permission is denied", permissions: map[string]string{"contents": "write", "metadata": "read"}},
		{name: "issuance result with a lowered level is denied", permissions: map[string]string{"contents": "read", "issues": "read", "metadata": "read"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := recordedItems(t)
			items.EffectivePermissions = permissionsItem(t, tt.permissions)
			_, reason, denied := verifyResult(t, issuance.NewResult(items), grantedPermissions)
			if !denied {
				t.Fatalf("Verify did not deny")
			}
			if want := "permissions do not equal token grant permissions except implied permissions, " + labeledRequestID; reason.String() != want {
				t.Errorf("reason = %q, want %q", reason, want)
			}
		})
	}
}

//trace:checks AC-AUTHZ-003 AC-ISSUANCE-003 AC-ISSUANCE-004
func TestVerify_Rejects(t *testing.T) {
	tests := []struct {
		name   string
		modify func(t *testing.T, items *issuance.Items)
		// condition は、満たさなかった条件として文言に書かれる語である。ほかの条件で拒否されていないことを確かめる
		condition string
	}{
		{name: "unread token is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.Token = issuance.Item[issuance.InstallationAccessToken]{}
		}, condition: "token is unreadable"},
		{name: "unread expires_at is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.ExpiresAt = issuance.Item[time.Time]{}
		}, condition: "expires_at is unreadable"},
		{name: "expires_at equal to now is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.ExpiresAt = issuance.NewItem(now, true)
		}, condition: "expires_at is not after now"},
		{name: "expires_at before now is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.ExpiresAt = issuance.NewItem(now.Add(-time.Second), true)
		}, condition: "expires_at is not after now"},
		{name: "unread repositories are denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = issuance.Item[[]issuance.EffectiveRepository]{}
		}, condition: "repositories are unreadable"},
		{name: "missing repository is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(effectiveRepository(t, repositoryIDB, allowedOwnerID, allowedOwnerName+"/repo-b"))
		}, condition: "repositories count does not match token grant"},
		{name: "additional repository is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(append(recordedEffectiveRepositories(t), effectiveRepository(t, 1234567892, allowedOwnerID, allowedOwnerName+"/repo-c"))...)
		}, condition: "repositories count does not match token grant"},
		{name: "repository outside token grant is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(effectiveRepository(t, repositoryIDA, allowedOwnerID, allowedOwnerName+"/example-repo"), effectiveRepository(t, repositoryIDB, allowedOwnerID, allowedOwnerName+"/repo-c"))
		}, condition: "repositories[1] full_name does not match token grant"},
		{name: "duplicate full_name is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(effectiveRepository(t, repositoryIDB, allowedOwnerID, allowedOwnerName+"/repo-b"), effectiveRepository(t, repositoryIDA, allowedOwnerID, allowedOwnerName+"/Repo-B"))
		}, condition: "repositories[1] full_name does not match token grant"},
		{name: "duplicate repository id is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(effectiveRepository(t, repositoryIDA, allowedOwnerID, allowedOwnerName+"/example-repo"), effectiveRepository(t, repositoryIDA, allowedOwnerID, allowedOwnerName+"/repo-b"))
		}, condition: "repositories[1] id is a duplicate"},
		{name: "repository id of 0 is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(effectiveRepository(t, repositoryIDA, allowedOwnerID, allowedOwnerName+"/example-repo"), effectiveRepository(t, 0, allowedOwnerID, allowedOwnerName+"/repo-b"))
		}, condition: "repositories[1] id is not a positive integer"},
		{name: "owner id other than allowed owner id is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(effectiveRepository(t, repositoryIDA, allowedOwnerID, allowedOwnerName+"/example-repo"), effectiveRepository(t, repositoryIDB, otherOwnerID, allowedOwnerName+"/repo-b"))
		}, condition: "repositories[1] owner.id does not match allowed owner id"},
		{name: "unread permissions are denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.EffectivePermissions = issuance.Item[permission.Permissions]{}
		}, condition: "permissions are unreadable"},
		{name: "contents write is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectivePermissions = permissionsItem(t, map[string]string{"contents": "write", "metadata": "read"})
		}, condition: "permissions do not equal token grant permissions except implied permissions"},
		{name: "missing contents is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectivePermissions = permissionsItem(t, map[string]string{"metadata": "read"})
		}, condition: "permissions do not equal token grant permissions except implied permissions"},
		{name: "metadata write is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectivePermissions = permissionsItem(t, map[string]string{"contents": "read", "metadata": "write"})
		}, condition: "permissions do not equal token grant permissions except implied permissions"},
		{name: "additional permission entry is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectivePermissions = permissionsItem(t, map[string]string{"contents": "read", "metadata": "read", "issues": "read"})
		}, condition: "permissions do not equal token grant permissions except implied permissions"},
		{name: "unread repository_selection is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.RepositorySelection = issuance.Item[issuance.RepositorySelection]{}
		}, condition: "repository_selection is unreadable"},
		{name: "repository_selection all is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.RepositorySelection = issuance.NewItem(issuance.RepositorySelection("all"), true)
		}, condition: "repository_selection is not selected"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := recordedItems(t)
			tt.modify(t, &items)

			got, reason, denied := verifyResult(t, issuance.NewResult(items), contentsRead)
			if !denied {
				t.Fatalf("Verify did not deny")
			}
			if !reflect.ValueOf(got).IsZero() {
				t.Errorf("Verify returned non-zero ReturnableResult when denied")
			}
			message := reason.String()
			if want := tt.condition + ", " + labeledRequestID; message != want {
				t.Errorf("reason = %q, want %q", message, want)
			}
			hidden := []string{tokenMarker, allowedOwnerName, "repo-b", "repo-c", "example-repo", strconv.Itoa(repositoryIDA), strconv.Itoa(repositoryIDB), strconv.Itoa(allowedOwnerID), strconv.Itoa(otherOwnerID)}
			for _, value := range hidden {
				if strings.Contains(strings.ToLower(message), value) {
					t.Errorf("reason %q contains %q", message, value)
				}
			}
		})
	}
}

//trace:checks AC-AUTHZ-012
func TestVerify_AcceptsProtectedRepositoryMatchingBothNameAndID(t *testing.T) {
	protectedRepositories := protectedRepositoryOf(t, repositoryIDB, "repo-b")
	if _, reason, denied := issuance.Verify(issuance.NewResult(recordedItems(t)), tokenGrant(t, contentsRead), allowedOwner(t), protectedRepositories, now); denied {
		t.Errorf("Verify denied: %s", reason)
	}
}

// 名前と ID の対応の区別と文言は protected が検証する。ここでは、各実効対象の ID と完全名を渡すことと、同じ実効対象の既存の照合の後に判定することを確かめる
//
//trace:checks AC-AUTHZ-012 AC-ISSUANCE-004
func TestVerify_RejectsProtectedRepositoryMismatch(t *testing.T) {
	// recreated は、repo-b を削除して作り直す前の Repository ID で保護した一覧である
	recreated := protectedRepositoryOf(t, 9990001, "repo-b")
	tests := []struct {
		name      string
		modify    func(t *testing.T, items *issuance.Items)
		condition string
	}{
		{
			name:      "effective repository mismatching a protected repository is denied",
			modify:    func(*testing.T, *issuance.Items) {},
			condition: "repositories[1]: protected repositories[0] matches the repository name but not the repository id",
		},
		{
			name: "effective repository failing the owner id and the protected repository returns the owner id condition",
			modify: func(t *testing.T, items *issuance.Items) {
				items.EffectiveRepositories = effectiveRepositories(effectiveRepository(t, repositoryIDA, allowedOwnerID, allowedOwnerName+"/example-repo"), effectiveRepository(t, repositoryIDB, otherOwnerID, allowedOwnerName+"/repo-b"))
			},
			condition: "repositories[1] owner.id does not match allowed owner id",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := recordedItems(t)
			tt.modify(t, &items)
			_, reason, denied := issuance.Verify(issuance.NewResult(items), tokenGrant(t, contentsRead), allowedOwner(t), recreated, now)
			if !denied {
				t.Fatalf("Verify did not deny")
			}
			if want := tt.condition + ", " + labeledRequestID; reason.String() != want {
				t.Errorf("reason = %q, want %q", reason, want)
			}
		})
	}
}

// 実効対象は要求と逆の順で、一方は大文字小文字だけが異なる。照合済みの値は、ポリシー読み取り許可の対象の順と表記で、対応する Repository ID を持つ。
//
//trace:checks AC-ISSUANCE-011
func TestVerifyPolicyReadToken_ReturnsVerifiedPolicyReadToken(t *testing.T) {
	result := issuance.NewResult(recordedPolicyReadItems(t))

	got, reason, denied := issuance.VerifyPolicyReadToken(result, policyReadGrant(t), allowedOwner(t), noProtectedRepositories(t), now)
	if denied {
		t.Fatalf("VerifyPolicyReadToken denied: %s", reason)
	}
	if token, _ := result.PolicyReadToken(); got.Token() != token {
		t.Error("Token() is not the policy read token of the issuance result")
	}
	var targets []string
	for _, target := range got.Targets() {
		targets = append(targets, target.FullName().String()+" "+strconv.FormatInt(target.RepositoryID().Int64(), 10))
	}
	want := []string{allowedOwnerName + "/repo-b " + strconv.Itoa(repositoryIDB), allowedOwnerName + "/Example-Repo " + strconv.Itoa(repositoryIDA)}
	if !reflect.DeepEqual(targets, want) {
		t.Errorf("Targets() = %v, want %v", targets, want)
	}
}

func TestVerifyPolicyReadToken_AcceptsSingleFileReadWithoutImpliedPermissions(t *testing.T) {
	items := recordedPolicyReadItems(t)
	items.EffectivePermissions = permissionsItem(t, map[string]string{"single_file": "read"})

	if _, reason, denied := issuance.VerifyPolicyReadToken(issuance.NewResult(items), policyReadGrant(t), allowedOwner(t), noProtectedRepositories(t), now); denied {
		t.Errorf("VerifyPolicyReadToken denied: %s", reason)
	}
}

// 照合の条件は利用者に返すトークンと同じコードで確かめるため、ここでは各条件を代表する一つずつと、ポリシー読み取りトークンだけの条件を確かめる。
//
//trace:checks AC-ISSUANCE-011
func TestVerifyPolicyReadToken_Rejects(t *testing.T) {
	tests := []struct {
		name      string
		modify    func(t *testing.T, items *issuance.Items)
		condition string
	}{
		{name: "unread policy read token is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.PolicyReadToken = issuance.Item[issuance.PolicyReadToken]{}
		}, condition: "token is unreadable"},
		{name: "expires_at equal to now is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.ExpiresAt = issuance.NewItem(now, true)
		}, condition: "expires_at is not after now"},
		{name: "missing repository is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(effectiveRepository(t, repositoryIDB, allowedOwnerID, allowedOwnerName+"/repo-b"))
		}, condition: "repositories count does not match policy read grant"},
		{name: "additional repository is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(append(recordedEffectiveRepositories(t), effectiveRepository(t, 1234567892, allowedOwnerID, allowedOwnerName+"/repo-c"))...)
		}, condition: "repositories count does not match policy read grant"},
		{name: "repository outside policy read grant is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(effectiveRepository(t, repositoryIDA, allowedOwnerID, allowedOwnerName+"/example-repo"), effectiveRepository(t, repositoryIDB, allowedOwnerID, allowedOwnerName+"/repo-c"))
		}, condition: "repositories[1] full_name does not match policy read grant"},
		{name: "owner id other than allowed owner id is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectiveRepositories = effectiveRepositories(effectiveRepository(t, repositoryIDA, allowedOwnerID, allowedOwnerName+"/example-repo"), effectiveRepository(t, repositoryIDB, otherOwnerID, allowedOwnerName+"/repo-b"))
		}, condition: "repositories[1] owner.id does not match allowed owner id"},
		{name: "additional contents read is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectivePermissions = permissionsItem(t, map[string]string{"single_file": "read", "contents": "read", "metadata": "read"})
		}, condition: "permissions do not equal policy read grant permissions except implied permissions"},
		{name: "single_file write is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectivePermissions = permissionsItem(t, map[string]string{"single_file": "write", "metadata": "read"})
		}, condition: "permissions do not equal policy read grant permissions except implied permissions"},
		{name: "missing single_file is denied", modify: func(t *testing.T, items *issuance.Items) {
			items.EffectivePermissions = permissionsItem(t, map[string]string{"metadata": "read"})
		}, condition: "permissions do not equal policy read grant permissions except implied permissions"},
		{name: "repository_selection all is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.RepositorySelection = issuance.NewItem(issuance.RepositorySelection("all"), true)
		}, condition: "repository_selection is not selected"},
		{name: "unread single_file_paths are denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.ReadableFilePaths = issuance.Item[[]string]{}
		}, condition: "single_file_paths are unreadable"},
		{name: "empty single_file_paths is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.ReadableFilePaths = issuance.NewItem([]string{}, true)
		}, condition: "single_file_paths are not only the repository policy path"},
		{name: "other path is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.ReadableFilePaths = issuance.NewItem([]string{"README.md"}, true)
		}, condition: "single_file_paths are not only the repository policy path"},
		{name: "path in other case is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.ReadableFilePaths = issuance.NewItem([]string{"GATES.yaml"}, true)
		}, condition: "single_file_paths are not only the repository policy path"},
		{name: "repository policy path with another path is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.ReadableFilePaths = issuance.NewItem([]string{"gates.yaml", "README.md"}, true)
		}, condition: "single_file_paths are not only the repository policy path"},
		{name: "duplicate repository policy path is denied", modify: func(_ *testing.T, items *issuance.Items) {
			items.ReadableFilePaths = issuance.NewItem([]string{"gates.yaml", "gates.yaml"}, true)
		}, condition: "single_file_paths are not only the repository policy path"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := recordedPolicyReadItems(t)
			tt.modify(t, &items)

			got, reason, denied := issuance.VerifyPolicyReadToken(issuance.NewResult(items), policyReadGrant(t), allowedOwner(t), noProtectedRepositories(t), now)

			if !denied {
				t.Fatalf("VerifyPolicyReadToken did not deny")
			}
			if !reflect.ValueOf(got).IsZero() {
				t.Error("VerifyPolicyReadToken returned non-zero VerifiedPolicyReadToken when denied")
			}
			message := reason.String()
			if want := tt.condition + ", " + labeledRequestID; message != want {
				t.Errorf("reason = %q, want %q", message, want)
			}
			hidden := []string{tokenMarker, allowedOwnerName, "repo-b", "repo-c", "example-repo", "gates.yaml", strconv.Itoa(repositoryIDA), strconv.Itoa(repositoryIDB), strconv.Itoa(allowedOwnerID), strconv.Itoa(otherOwnerID)}
			for _, value := range hidden {
				if strings.Contains(strings.ToLower(message), value) {
					t.Errorf("reason %q contains %q", message, value)
				}
			}
		})
	}
}

// ポリシー読み取りトークンの照合でも、すべての保護対象との組で名前と ID の対応を確かめる。
//
//trace:checks AC-AUTHZ-012 AC-ISSUANCE-011
func TestVerifyPolicyReadToken_RejectsProtectedRepositoryMismatch(t *testing.T) {
	recreated := protectedRepositoryOf(t, 9990001, "repo-b")

	_, reason, denied := issuance.VerifyPolicyReadToken(issuance.NewResult(recordedPolicyReadItems(t)), policyReadGrant(t), allowedOwner(t), recreated, now)

	if !denied {
		t.Fatalf("VerifyPolicyReadToken did not deny")
	}
	if want := "repositories[1]: protected repositories[0] matches the repository name but not the repository id, " + labeledRequestID; reason.String() != want {
		t.Errorf("reason = %q, want %q", reason, want)
	}
}

// 発行許可が読んだリポジトリの Repository ID を持つとき、実効対象は要求の対象と逆の順で、一方は大文字小文字だけが異なる。
// 完全名で対応する対象の Repository ID と比べ、一致すれば、持たない発行許可と同じ返却可能な発行結果を返す。
//
//trace:checks AC-ISSUANCE-012
func TestVerify_ReturnsReturnableResultMatchingReadRepositoryIDs(t *testing.T) {
	result := issuance.NewResult(recordedItems(t))

	got, reason, denied := issuance.Verify(result, enforcedTokenGrant(t, repositoryIDB, repositoryIDA), allowedOwner(t), noProtectedRepositories(t), now)
	if denied {
		t.Fatalf("Verify denied: %s", reason)
	}
	want, reason, denied := verifyResult(t, result, contentsRead)
	if denied {
		t.Fatalf("Verify denied: %s", reason)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Verify = %+v, want the result of the token grant without read repository ids %+v", got, want)
	}
}

//trace:checks AC-ISSUANCE-012
func TestVerify_RejectsRepositoryIDDifferentFromReadRepository(t *testing.T) {
	// recreatedID は、リポジトリポリシーを読んだ後に Example-Repo を削除して作り直した場合の、読んだリポジトリの Repository ID である
	const recreatedID = 1234567899
	tests := []struct {
		name   string
		modify func(items *issuance.Items)
		// condition は、満たさなかった条件として文言に書かれる語である。ほかの条件で拒否されていないことを確かめる
		condition string
	}{
		{
			name:      "repository id different from the read repository is denied at the position of the effective repository",
			modify:    func(*issuance.Items) {},
			condition: "repositories[0] id does not match the repository whose repository policy was read",
		},
		{
			name: "existing condition failure with a different repository id returns the existing condition",
			modify: func(items *issuance.Items) {
				items.RepositorySelection = issuance.NewItem(issuance.RepositorySelection("all"), true)
			},
			condition: "repository_selection is not selected",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := recordedItems(t)
			tt.modify(&items)

			got, reason, denied := issuance.Verify(issuance.NewResult(items), enforcedTokenGrant(t, repositoryIDB, recreatedID), allowedOwner(t), noProtectedRepositories(t), now)

			if !denied {
				t.Fatalf("Verify did not deny")
			}
			if !reflect.ValueOf(got).IsZero() {
				t.Error("Verify returned non-zero ReturnableResult when denied")
			}
			message := reason.String()
			if want := tt.condition + ", " + labeledRequestID; message != want {
				t.Errorf("reason = %q, want %q", message, want)
			}
			hidden := []string{tokenMarker, allowedOwnerName, "repo-b", "example-repo", strconv.Itoa(repositoryIDA), strconv.Itoa(repositoryIDB), strconv.Itoa(recreatedID)}
			for _, value := range hidden {
				if strings.Contains(strings.ToLower(message), value) {
					t.Errorf("reason %q contains %q", message, value)
				}
			}
		})
	}
}

func TestVerify_ZeroInputsPanic(t *testing.T) {
	tests := []struct {
		name   string
		verify func(t *testing.T)
	}{
		{name: "zero token grant panics", verify: func(t *testing.T) {
			_, _, _ = issuance.Verify(issuance.NewResult(recordedItems(t)), authz.TokenGrant{}, allowedOwner(t), noProtectedRepositories(t), now)
		}},
		{name: "zero allowed owner panics in Verify", verify: func(t *testing.T) {
			_, _, _ = issuance.Verify(issuance.NewResult(recordedItems(t)), tokenGrant(t, contentsRead), authz.AllowedOwner{}, noProtectedRepositories(t), now)
		}},
		{name: "zero policy read grant panics", verify: func(t *testing.T) {
			_, _, _ = issuance.VerifyPolicyReadToken(issuance.NewResult(recordedPolicyReadItems(t)), authz.PolicyReadGrant{}, allowedOwner(t), noProtectedRepositories(t), now)
		}},
		{name: "zero allowed owner panics in VerifyPolicyReadToken", verify: func(t *testing.T) {
			_, _, _ = issuance.VerifyPolicyReadToken(issuance.NewResult(recordedPolicyReadItems(t)), policyReadGrant(t), authz.AllowedOwner{}, noProtectedRepositories(t), now)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("verification did not panic for the zero value")
				}
			}()
			tt.verify(t)
		})
	}
}

func verifyResult(t *testing.T, result issuance.Result, granted map[string]string) (issuance.ReturnableResult, failure.Reason, bool) {
	t.Helper()
	return issuance.Verify(result, tokenGrant(t, granted), allowedOwner(t), noProtectedRepositories(t), now)
}

func fullNames(repositories []issuance.EffectiveRepository) []string {
	names := make([]string, 0, len(repositories))
	for _, r := range repositories {
		names = append(names, r.FullName().String())
	}
	return names
}
