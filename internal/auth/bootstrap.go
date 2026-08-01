// SPDX-License-Identifier: GPL-3.0-or-later

package auth

import (
	"crypto/rand"
	"errors"
	"log"
	"math/big"

	"github.com/fjcrux/mieru-web-ui/internal/store"
)

const passwordAlphabet = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// Bootstrap ensures a panel admin account exists. On first run it uses
// envUser/envPass when provided, otherwise generates credentials and
// writes them to the log once (3x-ui style). Existing accounts are left
// untouched: silently overwriting the admin password from an env file on
// every boot would be a worse surprise, so later changes happen in the
// panel (a notice is logged when the env vars are set but ignored).
func Bootstrap(st store.Store, envUser, envPass string) error {
	_, _, err := st.Admin()
	if err == nil {
		if envUser != "" || envPass != "" {
			log.Print("PANEL_ADMIN_USER/PANEL_ADMIN_PASSWORD are ignored: an admin account already exists; change credentials in the panel Settings")
		}
		return nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return err
	}

	user := envUser
	if user == "" {
		user = "admin"
	}
	pass := envPass
	generated := false
	if pass == "" {
		pass, err = randomPassword(16)
		if err != nil {
			return err
		}
		generated = true
	}
	hash, err := HashPassword(pass)
	if err != nil {
		return err
	}
	if err := st.SetAdmin(user, hash); err != nil {
		return err
	}
	if generated {
		log.Printf("\n==============================================\n"+
			" Panel admin created\n"+
			"   username: %s\n"+
			"   password: %s\n"+
			" Change it in Settings after first login.\n"+
			"==============================================", user, pass)
	}
	return nil
}

func randomPassword(n int) (string, error) {
	out := make([]byte, n)
	max := big.NewInt(int64(len(passwordAlphabet)))
	for i := range out {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = passwordAlphabet[idx.Int64()]
	}
	return string(out), nil
}
