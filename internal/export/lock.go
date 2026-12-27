package export

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/s1ks1/bwenv/v3/internal/activation"
	"github.com/s1ks1/bwenv/v3/internal/session"
	"github.com/s1ks1/bwenv/v3/internal/shell"
)

// LockAndUnset pauses this shell and restores its environment without calling
// a provider. Logout also applies this cleanup if provider-wide locking fails.
func LockAndUnset(_ context.Context, shellName string) ([]string, error) {
	if err := validateShell(shellName); err != nil {
		return nil, err
	}
	var names []string
	var cleanupErr error
	state, hasState := os.LookupEnv(stateVariable)
	if hasState {
		names, cleanupErr = restoreState(state, shellName)
	}
	if !hasState || cleanupErr != nil {
		rootErr := enterProjectRoot()
		cleanupErr = errors.Join(cleanupErr, rootErr)
		if rootErr == nil {
			names = loadCachedVarNames()
			if !hasState {
				if backend, err := activation.ForProject(); err == nil {
					if emitter, ok := backend.(activation.Emitter); ok && emitter.EmitsExports() {
						// An inactive native project has already restored originals.
						names = nil
					}
				}
			}
			for _, name := range names {
				fmt.Print(unassignment(name, shellName))
			}
		}
	}
	// Setting a runtime guard also covers providers without session tokens.
	fmt.Print(assignment(lockedVariable, "1", shellName))
	for _, name := range []string{stateVariable, "BW_SESSION", "OP_SESSION", "OP_SERVICE_ACCOUNT_TOKEN", "_BWENV_LOGIN_REQUIRED", manifestVariable, "_bwenv_active_root", "_bwenv_attempted_root", "_bwenv_attempted_session"} {
		fmt.Print(unassignment(name, shellName))
	}
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(environmentKey(name), "OP_SESSION_") && shell.SanitizeKey(name) == name {
			fmt.Print(unassignment(name, shellName))
		}
	}
	return names, cleanupErr
}

// LogoutProviders retains the legacy provider-wide operation.
func LogoutProviders(ctx context.Context) error { return session.LockAll(ctx) }

func LogoutAndUnset(ctx context.Context, shellName string) ([]string, error) {
	if err := validateShell(shellName); err != nil {
		return nil, err
	}
	names, err := LockAndUnset(ctx, shellName)
	return names, errors.Join(err, LogoutProviders(ctx))
}
