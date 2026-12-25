package httpapi

import (
	"errors"
	"pressdesk/internal/admin"
	"testing"
)

func checkPermissionBoundaries(t *testing.T, s admin.Service, owner admin.Request) {
	t.Helper()
	ctx := t.Context()
	active := true
	ownerIdentity, err := s.Me(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	save := func(id string, input any) string {
		t.Helper()
		result, err := s.Save(ctx, owner, id, input)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	userRole := save("", admin.Role{Name: "User operator", Permissions: []string{"users.manage"}})
	roleRole := save("", admin.Role{Name: "Permission operator", Permissions: []string{"roles.manage", "orders.read"}})
	userID := save("", admin.User{Name: "User operator", Email: "user-operator@example.org", Active: &active, Roles: []string{userRole}, Password: "testing-password"})
	save("", admin.User{Name: "Role operator", Email: "role-operator@example.org", Active: &active, Roles: []string{roleRole}, Password: "testing-password"})
	login := func(email string) admin.Request {
		t.Helper()
		token, err := s.Login(ctx, admin.Request{}, admin.Login{Email: email, Password: "testing-password"})
		if err != nil {
			t.Fatal(err)
		}
		return admin.Request{Token: token}
	}
	users := login("user-operator@example.org")
	roles := login("role-operator@example.org")
	deny := func(name string, q admin.Request, id string, input any) {
		t.Helper()
		if _, err := s.Save(ctx, q, id, input); !errors.Is(err, admin.Denied) {
			t.Errorf("%s: expected denial, got %v", name, err)
		}
	}
	deny("grant owner role", users, "", admin.User{Name: "Escalation", Email: "escalation@example.org", Active: &active, Roles: ownerIdentity.Roles, Password: "testing-password"})
	deny("change owner password", users, ownerIdentity.ID, admin.User{Name: "Owner", Active: &active, Roles: []string{userRole}, Password: "replacement-password", Version: ownerIdentity.Version})
	deny("grant elevated permission", roles, "", admin.Role{Name: "Escalation", Permissions: []string{"payments.manage"}})
	deny("edit owner role", roles, ownerIdentity.Roles[0], admin.Role{Name: "Owner", Permissions: []string{"orders.read"}, Version: 1})
	deny("users cannot edit roles", users, "", admin.Role{Name: "No", Permissions: []string{}})
	deny("roles cannot edit users", roles, userID, admin.User{Name: "No"})
	// Permissions are resolved from the current role on every request.
	save(roleRole, admin.Role{Name: "Permission operator", Permissions: []string{"orders.read"}, Version: 1})
	identity, err := s.Me(ctx, roles)
	if err != nil || identity.Can("roles.manage") || !identity.Can("orders.read") {
		t.Fatal("role change not reflected", identity, err)
	}
	deny("revoked role permission", roles, "", admin.Role{Name: "No", Permissions: []string{}})
	active = false
	save(userID, admin.User{Name: "User operator", Email: "user-operator@example.org", Active: &active, Roles: []string{userRole}, Version: 1})
	if _, err := s.Me(ctx, users); !errors.Is(err, admin.Unauthorized) {
		t.Errorf("disabled user session: %v", err)
	}
}
