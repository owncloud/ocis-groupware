package directory

import (
	"fmt"

	"github.com/go-ldap/ldap/v3"
)

// userFilter builds the LDAP filter that selects user entries. It follows
// the oCIS graph service: the configured user filter (already in
// parentheses) and the object class are ANDed. In multi-instance mode the
// result is also limited to users that belong to this instance.
func userFilter(s Settings) string {
	f := fmt.Sprintf("(&%s(objectClass=%s)", s.UserFilter, ldap.EscapeFilter(s.UserObjectClass))
	if s.MultiInstance {
		f += fmt.Sprintf("(%s=%s)", s.UserMemberAttribute, ldap.EscapeFilter(s.InstanceID))
	}
	return f + ")"
}
