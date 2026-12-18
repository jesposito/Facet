package hooks

import (
	"os"
	"testing"
)

func TestOwnerAccountUsesAdminPasswordWithoutACredentialsFile(t *testing.T) {
	f := newSecurityFixture(t)
	t.Setenv("ADMIN_EMAILS", "owner@example.com")
	t.Setenv("ADMIN_PASSWORD", "chosen-by-the-operator")

	if err := createOwnerAccount(f.pb); err != nil {
		t.Fatal(err)
	}
	user, err := f.app.FindAuthRecordByEmail("users", "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !user.ValidatePassword("chosen-by-the-operator") {
		t.Fatal("owner does not have the ADMIN_PASSWORD value as password")
	}
	if _, err := os.Lstat(AdminCredentialsPath(f.app.DataDir())); !os.IsNotExist(err) {
		t.Fatalf("credentials file should not exist, stat error: %v", err)
	}

	// A later start with a different value must not touch the account.
	t.Setenv("ADMIN_PASSWORD", "a-different-value")
	if err := createOwnerAccount(f.pb); err != nil {
		t.Fatal(err)
	}
	user, _ = f.app.FindAuthRecordByEmail("users", "owner@example.com")
	if !user.ValidatePassword("chosen-by-the-operator") {
		t.Fatal("ADMIN_PASSWORD changed an existing account")
	}
}

func TestOwnerAccountRefusesAShortAdminPassword(t *testing.T) {
	f := newSecurityFixture(t)
	t.Setenv("ADMIN_PASSWORD", "short")

	if err := createOwnerAccount(f.pb); err == nil {
		t.Fatal("a 5-character ADMIN_PASSWORD was accepted")
	}
	if n, _ := f.app.CountRecords("users"); n != 0 {
		t.Fatalf("users created: %d", n)
	}
}

func TestOwnerAccountWithoutAdminPasswordWritesTheCredentialsFile(t *testing.T) {
	f := newSecurityFixture(t)
	t.Setenv("ADMIN_PASSWORD", "")

	if err := createOwnerAccount(f.pb); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(AdminCredentialsPath(f.app.DataDir())); err != nil {
		t.Fatalf("credentials file missing: %v", err)
	}
}
