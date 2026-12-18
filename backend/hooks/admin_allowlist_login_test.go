package hooks

import (
	"net/http"
	"testing"
)

func TestRefusedSignInsAnswer400WhenAnAllowlistIsSet(t *testing.T) {
	t.Setenv("ADMIN_EMAILS", "owner@example.com")
	f := newSecurityFixture(t)
	RegisterAdminAuth(f.pb)
	f.createAdmin(t, "owner@example.com", "owner-password-1", nil)
	f.createAdmin(t, "other@example.com", "other-password-1", nil)
	h := f.serve(t)

	if got := signIn(t, h, "owner@example.com", "owner-password-1"); got != http.StatusOK {
		t.Fatalf("allowed address: got %d", got)
	}
	if got := signIn(t, h, "nobody@example.com", "whatever-1"); got != http.StatusBadRequest {
		t.Fatalf("unknown address: got %d, want 400", got)
	}
	if got := signIn(t, h, "other@example.com", "other-password-1"); got != http.StatusBadRequest {
		t.Fatalf("address outside the allowlist: got %d, want 400", got)
	}
}
