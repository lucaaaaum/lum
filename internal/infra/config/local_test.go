package config

import (
	"strings"
	"testing"
)

func TestLocalModeNeedsALongSecretAndALoopbackAddress(t *testing.T) {
	const secret = "a secret drawn anew at every start"
	for name, test := range map[string]struct {
		secret, addr string
		want         string
		wantErr      string
	}{
		"off by default":        {addr: ":8080"},
		"IPv4 loopback":         {secret: secret, addr: "127.0.0.1:8080", want: secret},
		"IPv6 loopback":         {secret: secret, addr: "[::1]:8080", want: secret},
		"localhost":             {secret: secret, addr: "localhost:8080", want: secret},
		"every interface":       {secret: secret, addr: ":8080", wantErr: "loopback"},
		"an address of the LAN": {secret: secret, addr: "192.168.0.10:8080", wantErr: "loopback"},
		"no port":               {secret: secret, addr: "127.0.0.1", wantErr: "LUM_ADDR"},
		"short secret":          {secret: "short", addr: "127.0.0.1:8080", wantErr: "at least 32 bytes"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, err := Load(env(map[string]string{
				"LUM_JWT_SECRET":   testSecret,
				"LUM_LOCAL_SECRET": test.secret,
				"LUM_ADDR":         test.addr,
			}), files(nil))
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("Load = %v, want an error with %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.LocalSecret != test.want {
				t.Errorf("LocalSecret = %q, want %q", cfg.LocalSecret, test.want)
			}
		})
	}
}
