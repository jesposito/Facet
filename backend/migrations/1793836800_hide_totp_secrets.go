package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// totpSecretFields never leave the server. Sign-in and auth-refresh return the
// user record, and a visible totp_session_nonce there is the value of the 2FA
// session cookie: a password-only caller could read it and skip the code.
var totpSecretFields = []string{
	"totp_secret",
	"totp_recovery_codes",
	"totp_session_nonce",
	"totp_session_expires",
}

func init() {
	m.Register(func(app core.App) error {
		return setTOTPSecretsHidden(app, true)
	}, func(app core.App) error {
		return setTOTPSecretsHidden(app, false)
	})
}

func setTOTPSecretsHidden(app core.App, hidden bool) error {
	collection, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return nil
	}
	for _, name := range totpSecretFields {
		if field := collection.Fields.GetByName(name); field != nil {
			field.SetHidden(hidden)
		}
	}
	return app.Save(collection)
}
