package repositorypolicy

import (
	"errors"
	"testing"
)

//trace:checks AC-AUTHZ-014 AC-AUTHZ-018
func TestFetchResult_Authorize(t *testing.T) {
	tests := []struct {
		name        string
		document    string
		claims      map[string]string
		levels      map[string]string
		wantErr     error
		wantMessage string
	}{
		{name: "claims matching all claim conditions within the permission limit are allowed", levels: map[string]string{"contents": "read", "pull_requests": "write"}},
		{
			name: "repository policy without allowed callers is denied", document: "version: v1alpha1\npolicy: []\n", levels: map[string]string{"contents": "read"},
			wantErr: errNoAllowedCallers, wantMessage: "repository policy lists no allowed callers",
		},
		{
			name: "permissions outside the permission limit are denied", levels: map[string]string{"contents": "write"},
			wantErr: errExceedsPermissionLimit, wantMessage: "repository policy has allowed callers matching all claim conditions, but permissions are not within the union of their permission limits",
		},
		{
			name: "claims with a different ref are denied", claims: map[string]string{"ref": "refs/heads/feature"}, levels: map[string]string{"contents": "read"},
			wantErr: errOtherConditionsUnmet, wantMessage: "repository policy has an allowed caller matching the repository id and full name, but none matching all claim conditions",
		},
		{
			name: "claims matching only the repository id are denied", claims: map[string]string{"repository": "octo/renamed-tools"}, levels: map[string]string{"contents": "read"},
			wantErr: errRepositoryIDOnly, wantMessage: "repository policy has an allowed caller matching the repository id but not the repository full name",
		},
		{
			name: "claims matching only the repository full name are denied", claims: map[string]string{"repository_id": "999"}, levels: map[string]string{"contents": "read"},
			wantErr: errRepositoryOnly, wantMessage: "repository policy has an allowed caller matching the repository full name but not the repository id",
		},
		{
			name: "claims matching neither the repository id nor the full name are denied", claims: map[string]string{"repository_id": "999", "repository": "octo/other"}, levels: map[string]string{"contents": "read"},
			wantErr: errNeitherMatches, wantMessage: "repository policy has no allowed caller matching the repository id or the repository full name",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document := tt.document
			if document == "" {
				document = validDocument
			}
			err := Document(document).Authorize(matchingClaims(tt.claims), mustNewPermissions(t, tt.levels))
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("Authorize returned error: %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) || err.Error() != tt.wantMessage {
				t.Errorf("Authorize error = %v, want %q", err, tt.wantMessage)
			}
		})
	}
}

//trace:checks AC-AUTHZ-015
func TestFetchResult_Authorize_WithoutValidRepositoryPolicy(t *testing.T) {
	tests := []struct {
		name        string
		result      FetchResult
		wantErr     error
		wantMessage string
	}{
		{name: "missing file is denied", result: NotFound(), wantErr: errNotFound, wantMessage: "repository policy is not found"},
		{name: "path that is not a file is denied", result: NotFile(), wantErr: errNotFile, wantMessage: "repository policy is not a file"},
		{name: "file over the size limit is denied", result: TooLarge(), wantErr: errTooLarge, wantMessage: "repository policy is too large"},
		{name: "document of the previous format is denied", result: Document("callers: []\n"), wantErr: errInvalid, wantMessage: "repository policy is invalid"},
		{name: "zero value is denied", result: FetchResult{}, wantErr: errUninitialized, wantMessage: "repository policy fetch result is not initialized"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.result.Authorize(matchingClaims(nil), mustNewPermissions(t, map[string]string{"contents": "read"}))
			if !errors.Is(err, tt.wantErr) || err.Error() != tt.wantMessage {
				t.Errorf("Authorize error = %v, want %q", err, tt.wantMessage)
			}
		})
	}
}
