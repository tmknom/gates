package github_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/tmknom/gates/internal/github"
)

// GitHub App JWT の値を取り出せるのは GitHub Client だけで、package の外から値を読む公開メソッドを持たないことを確かめる。
func TestAppJWT_HasNoPublicMethodToExposeValue(t *testing.T) {
	var got []string
	for method := range reflect.TypeFor[github.AppJWT]().Methods() {
		got = append(got, method.Name)
	}
	if want := []string{"Format", "IsZero", "LogValue", "MarkAppJWT", "MarshalJSON"}; !slices.Equal(got, want) {
		t.Errorf("methods of AppJWT = %q, want %q", got, want)
	}
}
