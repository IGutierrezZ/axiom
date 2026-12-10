package workspace

import (
	"reflect"
	"testing"
)

func TestTechnicalContextConfigDeclaredPaths(t *testing.T) {
	tests := []struct {
		name string
		cfg  *TechnicalContextConfig
		want []string
	}{
		{name: "nil receiver", cfg: nil, want: nil},
		{
			name: "only maintained",
			cfg:  &TechnicalContextConfig{Maintained: &ContextMode{Entry: "ctx/index.md", Paths: []string{"ctx/a", "ctx/b"}}},
			want: []string{"ctx/a", "ctx/b", "ctx/index.md"},
		},
		{
			name: "maintained then reference",
			cfg: &TechnicalContextConfig{
				Maintained: &ContextMode{Entry: "m/entry.md", Paths: []string{"m/p"}},
				Reference:  &ContextMode{Entry: "r/entry.md", Paths: []string{"r/p"}},
			},
			want: []string{"m/p", "m/entry.md", "r/p", "r/entry.md"},
		},
		{
			name: "reference without entry",
			cfg:  &TechnicalContextConfig{Reference: &ContextMode{Paths: []string{"r/p"}}},
			want: []string{"r/p"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.DeclaredPaths(); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("DeclaredPaths() = %v, want %v", got, tt.want)
			}
		})
	}
}
