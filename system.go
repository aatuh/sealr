package sealr

import (
	"fmt"
	"strings"

	"github.com/aatuh/sealr/infra/clock"
	"github.com/aatuh/sealr/infra/encryption"
	executil "github.com/aatuh/sealr/infra/exec"
	"github.com/aatuh/sealr/infra/fs"
	"github.com/aatuh/sealr/infra/git"
	"github.com/aatuh/sealr/ports"
	"github.com/aatuh/sealr/services"
)

// Dependencies configures the external adapters used by the core services.
type Dependencies struct {
	FS        ports.FileSystem
	Encrypter ports.Encrypter
	Git       ports.Git
	Clock     ports.Clock
}

// System bundles the core services and store wiring.
type System struct {
	Store          services.VaultStore
	InitService    services.InitService
	DoctorService  services.DoctorService
	SecretService  services.SecretService
	FileService    services.FileService
	KeysService    services.KeysService
	ListingService services.ListingService
	SyncService    services.SyncService
}

// DefaultDependencies returns OS-backed adapters for running on a local machine.
func DefaultDependencies() Dependencies {
	filesystem := fs.OSFileSystem{}
	runner := executil.ExecRunner{}
	return Dependencies{
		FS:        filesystem,
		Encrypter: encryption.NewSops(runner),
		Git:       git.Client{Runner: runner},
		Clock:     clock.SystemClock{},
	}
}

// NewSystem wires services with the supplied dependencies.
func NewSystem(deps Dependencies) (System, error) {
	missing := missingDependencies(deps)
	if len(missing) > 0 {
		return System{}, fmt.Errorf("missing dependencies: %s", strings.Join(missing, ", "))
	}
	return buildSystem(deps), nil
}

// NewDefaultSystem wires the core with default OS-backed adapters.
func NewDefaultSystem() System {
	return buildSystem(DefaultDependencies())
}

func buildSystem(deps Dependencies) System {
	store := services.VaultStore{FS: deps.FS}
	return System{
		Store:          store,
		InitService:    services.InitService{Store: store, Git: deps.Git, Clock: deps.Clock},
		DoctorService:  services.DoctorService{Store: store, Encrypter: deps.Encrypter, FS: deps.FS},
		SecretService:  services.SecretService{Store: store, Encrypter: deps.Encrypter, Clock: deps.Clock},
		FileService:    services.FileService{Store: store, Encrypter: deps.Encrypter, Clock: deps.Clock},
		KeysService:    services.KeysService{Store: store, Encrypter: deps.Encrypter},
		ListingService: services.ListingService{Store: store},
		SyncService:    services.SyncService{Git: deps.Git},
	}
}

func missingDependencies(deps Dependencies) []string {
	missing := []string{}
	if deps.FS == nil {
		missing = append(missing, "filesystem")
	}
	if deps.Encrypter == nil {
		missing = append(missing, "encrypter")
	}
	if deps.Git == nil {
		missing = append(missing, "git")
	}
	if deps.Clock == nil {
		missing = append(missing, "clock")
	}
	return missing
}
