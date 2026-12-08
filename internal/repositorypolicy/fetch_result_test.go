package repositorypolicy

import "testing"

func TestFetchResult_IsZero(t *testing.T) {
	tests := []struct {
		name   string
		result FetchResult
		want   bool
	}{
		{name: "zero value is zero", result: FetchResult{}, want: true},
		{name: "empty document is not zero", result: Document(""), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.result.IsZero(); got != tt.want {
				t.Errorf("IsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}
