package config

import (
	"fmt"
	"net"
)

// envLocalSecret has no key in the configuration file: whoever starts lum in
// local mode draws a new secret each time, so one kept in a file would only
// outlive its use.
const envLocalSecret = "LUM_LOCAL_SECRET"

const minLocalSecretBytes = 32

// localSecret reads the secret that puts lum in local mode, empty when it
// serves as usual. Local mode asks for no password, so it only listens where
// no other computer reaches it.
func localSecret(getenv func(string) string, addr string) (string, error) {
	secret := getenv(envLocalSecret)
	if secret == "" {
		return "", nil
	}
	if len(secret) < minLocalSecretBytes {
		return "", fmt.Errorf("%s must have at least %d bytes", envLocalSecret, minLocalSecretBytes)
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("%s: %w", envAddr, err)
	}
	if !IsLoopback(host) {
		return "", fmt.Errorf("%s needs %s to be a loopback address, such as 127.0.0.1:8080, got %q", envLocalSecret, envAddr, addr)
	}
	return secret, nil
}

// IsLoopback says whether host, a name or an IP address, always means this
// computer (RFC 6761, section 6.3).
func IsLoopback(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}
