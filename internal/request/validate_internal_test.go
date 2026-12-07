package request

import (
	"fmt"
	"testing"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/repository"
)

// 条件の文言は定数の文字列で書くため、上限の定数と、permission と repository が返す誤りの文言との食い違いを、ここで確かめる。
func TestConditions_MatchLimitsAndValueErrors(t *testing.T) {
	_, fullNameForm := repository.ParseFullName("repo")
	_, emptyOwnerName := repository.ParseFullName("/repo")
	_, ownerNameCharacter := repository.ParseFullName("ex_ample/repo")
	_, repositoryNameCharacter := repository.ParseFullName("org/re/po")
	_, repositoryNameLength := repository.ParseFullName("org/")
	_, emptyPermissions := permission.NewPermissions(map[string]string{})
	_, malformedPermissionName := permission.NewPermissions(map[string]string{"Contents": "read"})
	_, malformedPermissionLevel := permission.NewPermissions(map[string]string{"contents": "Read"})
	tests := []struct {
		name      string
		condition failure.Condition
		want      string
	}{
		{name: "payload size", condition: conditionPayloadTooLarge, want: fmt.Sprintf("payload is too large: must be at most %d bytes", maxPayloadBytes)},
		{name: "repositories count", condition: conditionRepositoriesCount, want: fmt.Sprintf("must have 1 to %d items", maxRepositories)},
		{name: "full name form", condition: conditionFullNameForm, want: fullNameForm.Error()},
		{name: "empty owner name", condition: conditionEmptyOwnerName, want: emptyOwnerName.Error()},
		{name: "owner name character", condition: conditionOwnerNameCharacter, want: ownerNameCharacter.Error()},
		{name: "repository name character", condition: conditionRepositoryNameCharacter, want: repositoryNameCharacter.Error()},
		{name: "repository name length", condition: conditionRepositoryNameLength, want: repositoryNameLength.Error()},
		{name: "empty permissions", condition: conditionEmptyPermissions, want: emptyPermissions.Error()},
		{name: "malformed permission name", condition: conditionMalformedPermissionName, want: malformedPermissionName.Error()},
		{name: "malformed permission level", condition: conditionMalformedPermissionLevel, want: malformedPermissionLevel.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name+" condition matches", func(t *testing.T) {
			if got := failure.NewReason(tt.condition).String(); got != tt.want {
				t.Errorf("condition = %q, want %q", got, tt.want)
			}
		})
	}
}
