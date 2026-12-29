package registry

import (
	"context"
	"errors"
	"net/url"
	"os"
	"os/user"

	"github.com/kevinburke/ssh_config"
	"go.podman.io/podman/v6/pkg/bindings"
)

// ErrConnectionNotSelected implements connection is not selected error.
var ErrConnectionNotSelected = errors.New("system connection not selected")

// GetConnection returns connection to podman socket.
func GetConnection() (context.Context, error) {
	if !ConnectionIsSet() {
		return nil, ErrConnectionNotSelected
	}

	if pdcsRegistry.connContext == nil {
		connURI, err := connectionURI(ConnectionURI(), os.Getenv("CONTAINER_PASSPHRASE"), ssh_config.Get)
		if err != nil {
			return nil, err
		}

		ctx := context.Background()
		ctx, cancel := context.WithCancel(ctx)

		conn, err := bindings.NewConnectionWithIdentity(ctx, connURI, ConnectionIdentity(), false)
		if err != nil {
			cancel()

			return nil, err
		}

		pdcsRegistry.connContext = &conn
		pdcsRegistry.connContextCancel = cancel

		return conn, nil
	}

	return *pdcsRegistry.connContext, nil
}

func connectionURI(dest, passphrase string, lookup func(string, string) string) (string, error) {
	u, err := url.Parse(dest)
	if err != nil {
		return "", err
	}

	if u.Scheme != "ssh" || passphrase == "" {
		return dest, nil
	}

	// Podman skips SSH user discovery once the URL contains a passphrase.
	username := u.User.Username()
	if username == "" {
		username = lookup(u.Hostname(), "User")
	}

	if username == "" {
		current, err := user.Current()
		if err != nil {
			return "", err
		}

		username = current.Username
	}

	u.User = url.UserPassword(username, passphrase)

	return u.String(), nil
}
