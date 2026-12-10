package directory

import (
	"strings"
	"testing"
)

func TestUserFilter(t *testing.T) {
	base := Settings{UserObjectClass: "inetOrgPerson"}

	if got, want := userFilter(base), "(&(objectClass=inetOrgPerson))"; got != want {
		t.Fatalf("default: got %q, want %q", got, want)
	}

	withFilter := base
	withFilter.UserFilter = "(o=x)"
	if got, want := userFilter(withFilter), "(&(o=x)(objectClass=inetOrgPerson))"; got != want {
		t.Fatalf("with filter: got %q, want %q", got, want)
	}

	multi := base
	multi.MultiInstance = true
	multi.UserMemberAttribute = "ownCloudMemberOf"
	multi.InstanceID = "i(1)"
	if got, want := userFilter(multi), `(ownCloudMemberOf=i\281\29)`; !strings.Contains(got, want) {
		t.Fatalf("multi-instance: %q does not contain %q", got, want)
	}
}
