package repositorypolicy

import "testing"

func TestState_IsZero(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  bool
	}{
		{name: "zero value is zero", state: State{}, want: true},
		{name: "invalid state is not zero", state: PolicyInvalid(), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.state.IsZero(); got != tt.want {
				t.Errorf("IsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}
