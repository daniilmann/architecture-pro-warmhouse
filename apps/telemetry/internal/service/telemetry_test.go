package service

import "testing"

func TestMatches(t *testing.T) {
	tests := []struct {
		name string
		kind string
		got  float32
		want float32
		ok   bool
	}{
		{name: "greater", kind: "gt", got: 30, want: 25, ok: true},
		{name: "greater false", kind: "gt", got: 20, want: 25, ok: false},
		{name: "less", kind: "lt", got: 20, want: 25, ok: true},
		{name: "equal", kind: "eq", got: 25, want: 25, ok: true},
		{name: "default threshold", kind: "temperature", got: 26, want: 25, ok: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matches(tt.kind, tt.got, tt.want); got != tt.ok {
				t.Fatalf("matches(%q, %v, %v) = %v, want %v", tt.kind, tt.got, tt.want, got, tt.ok)
			}
		})
	}
}
