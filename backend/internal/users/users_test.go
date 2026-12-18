package users_test

import (
	"context"
	"strings"
	"testing"

	"btn-ops/internal/app/apptest"
	"btn-ops/internal/auth"
	"btn-ops/internal/testutil"
)

func TestMain(m *testing.M) { testutil.Main(m) }

type listed struct {
	Items []struct {
		ID, Email, Name string
		IsActive        bool
	}
	Total int
}

func has(l listed, id string) bool {
	for _, u := range l.Items {
		if u.ID == id {
			return true
		}
	}
	return false
}

func scalar[T any](t *testing.T, e *apptest.Env, sql string, args ...any) T {
	t.Helper()
	var v T
	if err := e.Pool.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

// A user is removed with a reason, never deleted: it leaves the Users list, cannot sign in, can be restored, and the
// rules that protect super administrators and the signed-in administrator hold.
func TestRemoveAndRestoreUser(t *testing.T) {
	e := apptest.New(t)
	admin := e.User(auth.RoleSystemAdmin)
	other := e.User(auth.RoleSystemAdmin)
	sup := e.User(auth.RoleSupervisor)
	boss := e.User(auth.RoleSuperAdmin)
	viewer := e.User(auth.RoleManagingDirector) // users.view only (SRS §8: Top Management reads users)

	// a reason is mandatory
	if r := e.Do("DELETE", "/api/users/"+sup.ID, nil, admin); r.StatusCode != 400 {
		t.Fatalf("no reason: %d", r.StatusCode)
	}
	if r := e.Do("DELETE", "/api/users/"+sup.ID, map[string]any{"reason": "ab"}, admin); r.StatusCode != 400 {
		t.Fatalf("short reason: %d", r.StatusCode)
	}
	// only users.manage may remove
	if r := e.Do("DELETE", "/api/users/"+sup.ID, map[string]any{"reason": "left the company"}, viewer); r.StatusCode != 403 {
		t.Fatalf("viewer remove: %d", r.StatusCode)
	}
	if r := e.Do("DELETE", "/api/users/"+sup.ID, map[string]any{"reason": "left the company"}, nil); r.StatusCode != 401 {
		t.Fatalf("anonymous remove: %d", r.StatusCode)
	}
	// never yourself, never a super administrator unless you are one
	if r := e.Do("DELETE", "/api/users/"+admin.ID, map[string]any{"reason": "testing"}, admin); r.StatusCode != 400 {
		t.Fatalf("remove self: %d", r.StatusCode)
	}
	if r := e.Do("DELETE", "/api/users/"+boss.ID, map[string]any{"reason": "testing"}, admin); r.StatusCode != 403 {
		t.Fatalf("remove super as admin: %d", r.StatusCode)
	}
	// not even a super administrator removes their own account
	if r := e.Do("DELETE", "/api/users/"+boss.ID, map[string]any{"reason": "testing"}, boss); r.StatusCode != 400 {
		t.Fatalf("super removes self: %d", r.StatusCode)
	}

	// the supervisor has a live session; removing the account ends it
	if r := e.Do("GET", "/api/production/reports", nil, sup); r.StatusCode != 200 {
		t.Fatalf("session before: %d", r.StatusCode)
	}
	if r := e.Do("DELETE", "/api/users/"+sup.ID, map[string]any{"reason": "left the company"}, admin); r.StatusCode != 200 {
		t.Fatalf("remove: %d %s", r.StatusCode, e.Text(r))
	}
	if r := e.Do("GET", "/api/production/reports", nil, sup); r.StatusCode != 401 {
		t.Fatalf("removed user still has a session: %d", r.StatusCode)
	}
	if r := e.Do("DELETE", "/api/users/"+sup.ID, map[string]any{"reason": "again"}, admin); r.StatusCode != 409 {
		t.Fatalf("remove twice: %d", r.StatusCode)
	}

	// it is kept, stamped and audited, and no longer listed
	if scalar[bool](t, e, `SELECT "isActive" FROM "User" WHERE id=$1`, sup.ID) {
		t.Fatal("removed user is still active")
	}
	if got := scalar[string](t, e, `SELECT removed_reason FROM "User" WHERE id=$1 AND removed_by_id=$2 AND removed_at IS NOT NULL`, sup.ID, admin.ID); got != "left the company" {
		t.Fatalf("removal not stamped: %q", got)
	}
	if n := scalar[int](t, e, `SELECT count(*) FROM "AuditLog" WHERE action='users.remove' AND "entityId"=$1`, sup.ID); n != 1 {
		t.Fatalf("audit entries: %d", n)
	}
	var l listed
	e.Decode(e.Do("GET", "/api/users?q="+sup.Email, nil, admin), &l)
	if has(l, sup.ID) {
		t.Fatal("removed user is still listed")
	}
	var rm struct {
		Items []struct {
			ID, Name, Email, Reason, RemovedBy string
		}
	}
	e.Decode(e.Do("GET", "/api/users/removed", nil, admin), &rm)
	if len(rm.Items) != 1 || rm.Items[0].ID != sup.ID || rm.Items[0].Reason != "left the company" || rm.Items[0].Email != sup.Email || rm.Items[0].RemovedBy == "" {
		t.Fatalf("removed list: %+v", rm)
	}
	if r := e.Do("GET", "/api/users/removed", nil, viewer); r.StatusCode != 403 {
		t.Fatalf("viewer removed list: %d", r.StatusCode)
	}

	// nothing can be changed on a removed user until it is restored
	for _, c := range []struct{ m, p string }{{"PATCH", "/api/users/" + sup.ID}, {"POST", "/api/users/" + sup.ID + "/reset-password"}, {"POST", "/api/users/" + sup.ID + "/unlock"}} {
		if r := e.Do(c.m, c.p, map[string]any{"name": "Someone Else"}, admin); r.StatusCode != 409 {
			t.Fatalf("%s %s on removed: %d", c.m, c.p, r.StatusCode)
		}
	}
	// its email stays taken, so nobody else can be given it by accident
	if r := e.Do("PATCH", "/api/users/"+other.ID, map[string]any{"email": sup.Email}, admin); r.StatusCode != 400 {
		t.Fatalf("email of a removed user: %d", r.StatusCode)
	}
	// a plain DELETE in SQL is refused as well
	if _, err := e.Pool.Exec(context.Background(), `DELETE FROM "User" WHERE id=$1`, sup.ID); err == nil {
		t.Fatal("hard delete succeeded")
	}

	// restore: active again, listed again, a second restore is refused
	if r := e.Do("POST", "/api/users/"+sup.ID+"/restore", nil, viewer); r.StatusCode != 403 {
		t.Fatalf("viewer restore: %d", r.StatusCode)
	}
	if r := e.Do("POST", "/api/users/"+sup.ID+"/restore", nil, admin); r.StatusCode != 200 {
		t.Fatalf("restore: %d %s", r.StatusCode, e.Text(r))
	}
	if r := e.Do("POST", "/api/users/"+sup.ID+"/restore", nil, admin); r.StatusCode != 409 {
		t.Fatalf("restore twice: %d", r.StatusCode)
	}
	e.Decode(e.Do("GET", "/api/users?q="+sup.Email, nil, admin), &l)
	if !has(l, sup.ID) {
		t.Fatal("restored user is not listed")
	}
	if !scalar[bool](t, e, `SELECT "isActive" AND removed_at IS NULL AND removed_reason IS NULL FROM "User" WHERE id=$1`, sup.ID) {
		t.Fatal("restore left removal marks behind")
	}
	if n := scalar[int](t, e, `SELECT count(*) FROM "AuditLog" WHERE action='users.restore' AND "entityId"=$1`, sup.ID); n != 1 {
		t.Fatalf("restore audit entries: %d", n)
	}

	// a super administrator may remove another (and restore it); an administrator may do neither
	boss2 := e.User(auth.RoleSuperAdmin)
	if r := e.Do("DELETE", "/api/users/"+boss2.ID, map[string]any{"reason": "no longer needed"}, boss); r.StatusCode != 200 {
		t.Fatalf("super removes super: %d %s", r.StatusCode, e.Text(r))
	}
	if r := e.Do("POST", "/api/users/"+boss2.ID+"/restore", nil, admin); r.StatusCode != 403 {
		t.Fatalf("admin restores super: %d", r.StatusCode)
	}
	if r := e.Do("POST", "/api/users/"+boss2.ID+"/restore", nil, boss); r.StatusCode != 200 {
		t.Fatalf("super restores super: %d", r.StatusCode)
	}
}

// An administrator can change another user's email: it is validated, lower-cased, unique, audited, and it ends the
// user's sessions and any code already sent to the old address.
func TestChangeUserEmail(t *testing.T) {
	e := apptest.New(t)
	admin := e.User(auth.RoleSystemAdmin)
	a := e.User(auth.RoleSupervisor)
	b := e.User(auth.RoleSupervisor)
	viewer := e.User(auth.RoleManagingDirector)

	if r := e.Do("PATCH", "/api/users/"+a.ID, map[string]any{"email": "new.name@example.org"}, viewer); r.StatusCode != 403 {
		t.Fatalf("viewer changes email: %d", r.StatusCode)
	}
	if _, _, f := e.ErrorOf(e.Do("PATCH", "/api/users/"+a.ID, map[string]any{"email": "not-an-email"}, admin)); f["email"] == "" {
		t.Fatalf("invalid email accepted: %v", f)
	}
	if _, _, f := e.ErrorOf(e.Do("PATCH", "/api/users/"+a.ID, map[string]any{"email": strings.ToUpper(b.Email)}, admin)); f["email"] == "" {
		t.Fatalf("email of another user accepted: %v", f)
	}
	if r := e.Do("PATCH", "/api/users/"+admin.ID, map[string]any{"email": "me.again@example.org"}, admin); r.StatusCode != 400 {
		t.Fatalf("own email: %d", r.StatusCode)
	}

	// a code was sent to the old address and a session is open
	if _, err := e.Pool.Exec(context.Background(), `INSERT INTO "OtpChallenge" (id, "ticketHash", "userId", purpose, "codeHash", "expiresAt")
		VALUES ('otp-test-1', 'ticket-hash-1', $1, 'LOGIN', 'code-hash', now() + interval '10 minutes')`, a.ID); err != nil {
		t.Fatal(err)
	}
	if r := e.Do("GET", "/api/production/reports", nil, a); r.StatusCode != 200 {
		t.Fatalf("session before: %d", r.StatusCode)
	}

	var out struct{ User struct{ Email, Name string } }
	r := e.Do("PATCH", "/api/users/"+a.ID, map[string]any{"email": "  New.Name@Example.ORG "}, admin)
	e.Decode(r, &out)
	if r.StatusCode != 200 || out.User.Email != "new.name@example.org" {
		t.Fatalf("change email: %d %+v", r.StatusCode, out)
	}
	if got := scalar[string](t, e, `SELECT email FROM "User" WHERE id=$1`, a.ID); got != "new.name@example.org" {
		t.Fatalf("stored email: %q", got)
	}
	if r := e.Do("GET", "/api/production/reports", nil, a); r.StatusCode != 401 {
		t.Fatalf("session survived the email change: %d", r.StatusCode)
	}
	if scalar[bool](t, e, `SELECT "consumedAt" IS NULL FROM "OtpChallenge" WHERE id='otp-test-1'`) {
		t.Fatal("a code sent to the old address is still valid")
	}
	if n := scalar[int](t, e, `SELECT count(*) FROM "AuditLog" WHERE action='users.update' AND "entityId"=$1 AND summary='Changed sign-in email'`, a.ID); n != 1 {
		t.Fatalf("audit entries: %d", n)
	}

	// the same email again, or an update without an email, changes nothing and keeps the sessions
	c := e.Relogin(b)
	if r := e.Do("PATCH", "/api/users/"+b.ID, map[string]any{"email": b.Email, "name": "Renamed Person"}, admin); r.StatusCode != 200 {
		t.Fatalf("same email: %d %s", r.StatusCode, e.Text(r))
	}
	if r := e.Do("GET", "/api/production/reports", nil, c); r.StatusCode != 200 {
		t.Fatalf("session lost without an email change: %d", r.StatusCode)
	}
}
