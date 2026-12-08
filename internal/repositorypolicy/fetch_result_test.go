package repositorypolicy

import "testing"

func TestFetchResult_Read(t *testing.T) {
	invalidIfRead := func(string) State { return PolicyInvalid() }
	tests := []struct {
		name   string
		result FetchResult
		want   State
	}{
		{name: "missing file is not found", result: NotFound(), want: State{kind: stateNotFound}},
		{name: "path that is not a file is not a file", result: NotFile(), want: State{kind: stateNotFile}},
		{name: "file over the size limit is too large", result: TooLarge(), want: State{kind: stateTooLarge}},
		{name: "zero value is the zero state", result: FetchResult{}, want: State{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.result.Read(invalidIfRead); got.kind != tt.want.kind {
				t.Errorf("Read() kind = %v, want %v", got.kind, tt.want.kind)
			}
		})
	}
}

func TestFetchResult_Read_Document(t *testing.T) {
	var read string
	got := Document("version: v1alpha1\n").Read(func(document string) State {
		read = document
		return PolicyInvalid()
	})
	if read != "version: v1alpha1\n" {
		t.Errorf("read document = %q, want %q", read, "version: v1alpha1\n")
	}
	if got.kind != stateInvalid {
		t.Errorf("Read() kind = %v, want the state returned by the reader", got.kind)
	}
}
