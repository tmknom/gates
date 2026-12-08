package allowedcaller

import (
	"reflect"
	"testing"
)

func TestNewClaimCondition(t *testing.T) {
	tests := []struct {
		name  string
		pairs []ClaimConditionPair
		want  ClaimCondition
	}{
		{name: "required claims only", pairs: pairs("repository", "a/b", "repository_id", "100"), want: ClaimCondition{repositoryID: "100", repository: "a/b", constructed: true}},
		{name: "other claims are kept in written order", pairs: pairs("ref", "refs/heads/main", "repository_id", "100", "environment", "", "repository", "a/b"), want: ClaimCondition{repositoryID: "100", repository: "a/b", others: pairs("ref", "refs/heads/main", "environment", ""), constructed: true}},
		{name: "names and values of any characters, length, or form", pairs: pairs("repository_id", "0100", "repository", "", "Ref/Ä-é", "Ünïcode/値 *!"), want: ClaimCondition{repositoryID: "0100", repository: "", others: pairs("Ref/Ä-é", "Ünïcode/値 *!"), constructed: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, invalid := NewClaimCondition(tt.pairs)
			if invalid != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewClaimCondition = %+v, %+v, want %+v", got, invalid, tt.want)
			}
		})
	}
}

//trace:checks AC-AUTHZ-013
func TestNewClaimCondition_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		pairs []ClaimConditionPair
		want  InvalidClaimCondition
	}{
		{name: "no pairs is empty", pairs: nil, want: InvalidClaimCondition{Empty: true}},
		{name: "duplicate name returns the later index", pairs: pairs("repository_id", "100", "ref", "main", "repository", "a/b", "ref", "dev"), want: InvalidClaimCondition{DuplicateNameIndexes: []int{3}}},
		{name: "every duplicate name returns its index", pairs: pairs("repository_id", "100", "repository", "a/b", "repository_id", "100", "repository_id", "200"), want: InvalidClaimCondition{DuplicateNameIndexes: []int{2, 3}}},
		{name: "duplicate name hides a missing name", pairs: pairs("repository_id", "100", "repository_id", "100"), want: InvalidClaimCondition{DuplicateNameIndexes: []int{1}}},
		{name: "missing repository_id", pairs: pairs("repository", "a/b", "ref", "main"), want: InvalidClaimCondition{MissingNames: []string{"repository_id"}}},
		{name: "missing repository", pairs: pairs("repository_id", "100"), want: InvalidClaimCondition{MissingNames: []string{"repository"}}},
		{name: "missing both required names", pairs: pairs("ref", "main"), want: InvalidClaimCondition{MissingNames: []string{"repository_id", "repository"}}},
		{name: "name differing only in case is not a required name", pairs: pairs("Repository_ID", "100", "Repository", "a/b"), want: InvalidClaimCondition{MissingNames: []string{"repository_id", "repository"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, invalid := NewClaimCondition(tt.pairs)
			if invalid == nil || !reflect.DeepEqual(*invalid, tt.want) || !reflect.DeepEqual(got, ClaimCondition{}) {
				t.Errorf("NewClaimCondition = %+v, %+v, want the zero value and %+v", got, invalid, tt.want)
			}
		})
	}
}
