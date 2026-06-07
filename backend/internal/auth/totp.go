package auth

import (
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// GenerateTOTP creates a new TOTP secret for a user and returns the secret
// (base32) plus the otpauth:// provisioning URI for QR rendering.
func GenerateTOTP(issuer, account string) (secret string, uri string, err error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: account,
	})
	if err != nil {
		return "", "", err
	}
	return key.Secret(), key.URL(), nil
}

// ValidateTOTP reports whether code is currently valid for secret.
func ValidateTOTP(secret, code string) bool {
	return totp.Validate(code, secret)
}

// OTPAuthURI rebuilds the provisioning URI from a stored secret.
func OTPAuthURI(issuer, account, secret string) (string, error) {
	key, err := otp.NewKeyFromURL(
		"otpauth://totp/" + issuer + ":" + account + "?secret=" + secret + "&issuer=" + issuer,
	)
	if err != nil {
		return "", err
	}
	return key.URL(), nil
}
