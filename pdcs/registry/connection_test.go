package registry

import "testing"

func TestConnectionURI(t *testing.T) {
	lookup := func(host, key string) string {
		if host != "app" || key != "User" {
			t.Fatalf("unexpected SSH lookup %q %q", host, key)
		}
		return "podman"
	}

	for _, tc := range []struct{ dest, passphrase, want string }{
		{"ssh://app:22/run/podman.sock", "__empty__", "ssh://podman:__empty__@app:22/run/podman.sock"},
		{"ssh://app/run/podman.sock", "a@b", "ssh://podman:a%40b@app/run/podman.sock"},
		{"ssh://me%40work@app/run/podman.sock", "key", "ssh://me%40work:key@app/run/podman.sock"},
		{"ssh://app/run/podman.sock", "", "ssh://app/run/podman.sock"},
		{"unix:///run/podman.sock", "key", "unix:///run/podman.sock"},
	} {
		got, err := connectionURI(tc.dest, tc.passphrase, lookup)
		if err != nil || got != tc.want {
			t.Errorf("%s got %q, %v, want %q", tc.dest, got, err, tc.want)
		}
	}
}
