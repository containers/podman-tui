package images

import (
	"github.com/containers/podman-tui/pdcs/registry"
	"github.com/rs/zerolog/log"
	"go.podman.io/podman/v6/pkg/bindings/images"
	"go.podman.io/podman/v6/pkg/errorhandling"
)

// Remove removes the specified image ID.
func Remove(id string, force bool) ([]string, error) {
	log.Debug().Msgf("pdcs: podman image rm %s force=%v", id, force)

	var report []string

	ids := []string{id}

	conn, err := registry.GetConnection()
	if err != nil {
		return report, err
	}

	opts := new(images.RemoveOptions)
	opts.Force = &force

	response, errs := images.Remove(conn, ids, opts)
	if len(errs) > 0 {
		return report, errorhandling.JoinErrors(errs)
	}

	report = append(report, response.Deleted...)
	report = append(report, response.Untagged...)

	return report, nil
}
