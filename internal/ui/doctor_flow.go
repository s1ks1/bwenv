package ui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/s1ks1/bwenv/v3/internal/activation"
	"github.com/s1ks1/bwenv/v3/internal/config"
	"github.com/s1ks1/bwenv/v3/internal/export"
	"github.com/s1ks1/bwenv/v3/internal/project"
	"github.com/s1ks1/bwenv/v3/internal/provider"
	runshell "github.com/s1ks1/bwenv/v3/internal/shell"
)

// RunDoctorFlow prints diagnostics suitable for sharing in an issue report.
func RunDoctorFlow(version string) error {
	ctx := context.Background()
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := project.FindRoot(cwd)
	if err != nil {
		return err
	}
	if root != "" {
		if err := os.Chdir(root); err != nil {
			return err
		}
		defer os.Chdir(cwd)
	}
	if !config.Quiet() {
		fmt.Println(Title.Render("bwenv " + version))
	}
	printStatusSection(Icon("doctor") + " Diagnostics")

	failures := 0
	check := func(ok bool, label, detail string) {
		if !ok || !config.Quiet() {
			PrintStatusLine(ok, label, detail)
		}
		if !ok {
			failures++
		}
	}

	if !config.Quiet() {
		PrintInfoLine("System", runtime.GOOS+"/"+runtime.GOARCH)
	}
	shell := runshell.CurrentName()
	if !config.Quiet() && shell != "." && shell != "" {
		PrintInfoLine("Shell", shell)
	}

	info := checkEnvrcStatus()
	if activator, err := activation.ForProject(); err != nil {
		check(false, "Activation", err.Error())
	} else if activator.Name() == "direnv" {
		_, direnvErr := exec.LookPath("direnv")
		check(direnvErr == nil, "direnv", statusDetail(direnvErr != nil, "installed", "install from https://direnv.net/"))
		_, hookFound := findDirenvHook()
		check(hookFound, "direnv hook", statusDetail(!hookFound, "configured in an RC file", "add the hook to your shell RC file"))
	} else {
		status := activator.Detect()
		check(status.Installed && status.Configured, activator.Name(), status.Detail)
	}
	projectFile := ".envrc"
	if info.canonical {
		projectFile = ".bwenv.toml"
	}
	check(info.state == envrcBwenv, projectFile, envrcDoctorDetail(info.state))

	if info.state == envrcBwenv {
		if names, err := export.ActiveNames(); err == nil {
			PrintInfoLine("Current shell", fmt.Sprintf("%d variables loaded", len(names)))
		} else {
			hint := "variables not loaded; source your RC file, then run bwenv login"
			if shell == "powershell" {
				hint = "variables not loaded; run . $PROFILE, then bwenv login"
			}
			PrintInfoLine("Current shell", hint)
		}
		if info.canonical {
			approvalErr := project.CheckEnabled(".")
			check(approvalErr == nil, "Local approval", statusDetail(approvalErr != nil, "approved", "run bwenv allow"))
		}
		if info.folderID == "" {
			PrintWarningLine("Folder lookup", "FolderID is missing; run 'bwenv init' to regenerate the fast-path configuration")
		} else {
			check(true, "Folder lookup", "FolderID fast path configured")
		}

		p, err := provider.Get(info.provider)
		if err != nil {
			check(false, "Provider", "provider configuration is invalid")
		} else {
			available := p.IsAvailable()
			check(available, p.Name(), providerDoctorDetail(available, p.CLICommand()))
			if available {
				auth, authErr := provider.AsAuthenticator(p)
				if authErr != nil {
					check(false, "Provider session", "provider does not support authentication")
				} else {
					authenticated := auth.IsAuthenticated(ctx)
					check(authenticated, "Provider session", statusDetail(!authenticated, "active", "run 'bwenv login' to authenticate"))
				}
			}
		}
	}

	if info.state != envrcMissing && runtime.GOOS != "windows" {
		private := fileHasPrivatePermissions(projectFile)
		check(private, projectFile+" permissions", statusDetail(!private, "private", "run chmod 600 "+projectFile))
	}

	fmt.Println()
	if failures > 0 {
		PrintStatusLine(false, "Result", fmt.Sprintf("%d check(s) need attention", failures))
		return fmt.Errorf("%d diagnostic check(s) failed", failures)
	}
	if config.Quiet() {
		fmt.Println("Required checks passed")
	} else {
		PrintSuccess("Required checks passed")
	}
	return nil
}

func statusDetail(failed bool, success, remedy string) string {
	if failed {
		return remedy
	}
	return success
}

func envrcDoctorDetail(state envrcState) string {
	switch state {
	case envrcBwenv:
		return "bwenv configuration found"
	case envrcPresent:
		return "not managed by bwenv; run 'bwenv init' to configure this project"
	default:
		return "not found; run 'bwenv init' to configure this project"
	}
}

func providerDoctorDetail(available bool, command string) string {
	if available {
		return "CLI installed"
	}
	return "CLI '" + command + "' not found; install the provider CLI"
}

func fileHasPrivatePermissions(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().Perm()&0077 == 0
}
