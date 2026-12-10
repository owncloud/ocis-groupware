package source

import "testing"

func TestParsePrincipal(t *testing.T) {
	tests := []struct {
		in   string
		want Principal
		ok   bool
	}{
		{"principals/users/alice", Principal{PrincipalUser, "alice"}, true},
		{"/principals/users/alice/", Principal{PrincipalUser, "alice"}, true},
		{"principals/groups/team", Principal{PrincipalGroup, "team"}, true},
		{"principals/system/system", Principal{PrincipalSystem, "system"}, true},
		{"principals/users/a b@example.org", Principal{PrincipalUser, "a b@example.org"}, true},
		{"principals/alice", Principal{}, false},
		{"principals/users/", Principal{}, false},
		{"principals/things/x", Principal{}, false},
		{"", Principal{}, false},
	}
	for _, tt := range tests {
		got, err := ParsePrincipal(tt.in)
		if (err == nil) != tt.ok || got != tt.want {
			t.Errorf("ParsePrincipal(%q) = %v, %v; want %v ok=%v", tt.in, got, err, tt.want, tt.ok)
		}
	}
}
