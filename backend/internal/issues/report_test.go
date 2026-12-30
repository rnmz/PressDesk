package issues

import (
	"pressdesk/internal/admin"
	"testing"
)

func TestCostAccess(t *testing.T) {
	for _, test := range []struct {
		rights []string
		allow  bool
	}{
		{[]string{"payments.manage"}, false},
		{[]string{"issues.manage", "payments.manage"}, false},
		{[]string{"publications.read", "orders.read", "payments.read"}, false},
		{[]string{"publications.read", "orders.manage", "payments.manage"}, true},
		{[]string{"issues.manage", "orders.read", "payments.manage"}, true},
	} {
		if canWriteCosts(admin.Identity{Permissions: test.rights}) != test.allow {
			t.Fatal(test.rights)
		}
	}
}
