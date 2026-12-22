package bluemonday

import "testing"

func TestAllowTablesScopeAndNowrapAnchored(t *testing.T) {
	p := NewPolicy()
	p.AllowTables()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{"valid scope row", `<table><tr><th scope="row">a</th></tr></table>`, `<table><tr><th scope="row">a</th></tr></table>`},
		{"valid scope colgroup", `<table><tr><th scope="colgroup">a</th></tr></table>`, `<table><tr><th scope="colgroup">a</th></tr></table>`},
		{"invalid scope containing row", `<table><tr><th scope="arrow">a</th></tr></table>`, `<table><tr><th>a</th></tr></table>`},
		{"invalid scope trailing text", `<table><tr><th scope="row evil">a</th></tr></table>`, `<table><tr><th>a</th></tr></table>`},
		{"valid nowrap empty", `<table><tr><td nowrap="">a</td></tr></table>`, `<table><tr><td nowrap="">a</td></tr></table>`},
		{"valid nowrap value", `<table><tr><td nowrap="nowrap">a</td></tr></table>`, `<table><tr><td nowrap="nowrap">a</td></tr></table>`},
		{"invalid nowrap value", `<table><tr><td nowrap="anything">a</td></tr></table>`, `<table><tr><td>a</td></tr></table>`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := p.Sanitize(tc.in); got != tc.want {
				t.Errorf("Sanitize(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
