package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/s1ks1/bwenv/v3/internal/config"
)

func PrintVersion(version string) { fmt.Println("bwenv " + version) }

func PrintExamples(version string) {
	quiet := config.Quiet()
	if !quiet {
		fmt.Println(Title.Render("bwenv · daily workflow"))
	}
	for _, row := range [][2]string{
		{"bwenv init", "Choose provider, folder and items once"},
		{"bwenv login", "Authenticate and load the project"},
		{"bwenv list", "See loaded names without values"},
		{"bwenv refresh", "Sync and reload after vault changes"},
		{"bwenv lock", "Clear this shell and pause automatic loading"},
		{"bwenv allow", "Approve a new or changed project"},
		{"bwenv status", "See state and the next action"},
		{"bwenv doctor", "Diagnose an integration problem"},
		{"bwenv config", "Choose theme and output detail"},
	} {
		fmt.Printf("  %-16s %s\n", row[0], row[1])
	}
	for _, hint := range []string{
		"Native hooks load approved projects on directory changes. Run login after locking.",
		"Automation and maintenance: bwenv help --all",
	} {
		if quiet {
			fmt.Println(hint)
		} else {
			fmt.Println(Description.Render(hint))
		}
	}
}

// PrintUsage shows the everyday command surface.
func PrintUsage(version string) { PrintHelp(version, "", false) }

// PrintHelp keeps integration and maintenance commands out of the daily workflow.
func PrintHelp(version, command string, all bool) {
	commands := []struct{ name, usage, description string }{
		{"init", "init [--activation shell|direnv|mise]", "Choose a provider, folder and items"},
		{"login", "login", "Authenticate and load an approved project"},
		{"list", "list", "List active variable names, never values"},
		{"refresh", "refresh [--shell bash|zsh|fish|powershell]", "Refresh the active project"},
		{"status", "status", "Show project state and the next action"},
		{"lock", "lock [--shell bash|zsh|fish|powershell]", "Clear this shell's secrets and pause automatic loading"},
		{"doctor", "doctor", "Diagnose integration and provider problems"},
		{"allow", "allow", "Approve a project; use an existing session if available"},
		{"disallow", "disallow", "Disable a project and clear its variables"},
		{"remove", "remove", "Remove project configuration"},
		{"config", "config", "Choose theme, output detail and preferences"},
		{"export", "export --project PATH | --provider NAME --folder NAME [--folder-id ID] [--items IDS] [--quiet] [--shell SHELL]", "Emit shell code for automation"},
		{"benchmark", "benchmark [--provider NAME --folder NAME --folder-id ID --items IDS]", "Measure provider operations"},
		{"migrate", "migrate [--dry-run]", "Migrate legacy project configuration"},
		{"activate", "activate [--shell bash|zsh|fish|powershell]", "Integration: emit activation code"},
		{"deactivate", "deactivate [--shell bash|zsh|fish|powershell] [--quiet]", "Integration: restore environment without disabling"},
		{"hook", "hook bash|zsh|fish|powershell", "Emit the native shell hook"},
		{"root", "root [--shell-only] [--fingerprint]", "Integration: locate project"},
		{"login-hint", "login-hint", "Integration: display authentication hint"},
		{"logout", "logout [--shell bash|zsh|fish|powershell]", "Deprecated: lock provider sessions globally"},
		{"examples", "examples", "Show usage examples"},
		{"version", "version", "Show version"},
		{"help", "help [--all]", "Show commands; COMMAND --help for details"},
	}
	cfg, _ := config.Load()
	quiet := cfg.OutputDetail == "quiet"
	detailed := cfg.OutputDetail == "detailed"
	if command != "" && command != "help" {
		for _, c := range commands {
			if c.name == command {
				// Keep Usage intact for shell wrappers, documentation and copied examples.
				usage := "Usage: bwenv " + c.usage
				if quiet {
					fmt.Printf("%s\n\n%s\n", usage, c.description)
				} else {
					fmt.Println(Bold.Foreground(ColorPrimary).Render(usage))
					fmt.Println(Description.Render(c.description))
				}
				return
			}
		}
	}
	if detailed {
		PrintBanner(version)
	} else if !quiet {
		fmt.Println(Title.Render("bwenv " + version))
	}
	usage := "Usage: bwenv <command>"
	if quiet {
		fmt.Println(usage)
	} else {
		fmt.Println(Bold.Render(usage))
	}
	type helpGroup struct {
		title      string
		start, end int
	}
	groups := []helpGroup{{"Daily commands", 0, 7}}
	if all {
		groups = append(groups,
			helpGroup{"Project & preferences", 7, 11},
			helpGroup{"Automation & maintenance", 11, 14},
			helpGroup{"Shell integration", 14, 20},
			helpGroup{"Reference", 20, len(commands)})
	}
	for _, group := range groups {
		fmt.Println()
		if detailed {
			fmt.Println("  " + Subtitle.Bold(true).Render(group.title))
		}
		for _, c := range commands[group.start:group.end] {
			if quiet {
				fmt.Printf("%-12s %s\n", c.name, c.description)
				continue
			}
			slot := ""
			if cfg.Icons() != "none" {
				icon := cfg.Icon(c.name)
				slot = lipgloss.NewStyle().Foreground(ColorSecondary).Render(icon+strings.Repeat(" ", max(0, 2-lipgloss.Width(icon)))) + " "
			}
			name := Bold.Foreground(ColorPrimary).Render(fmt.Sprintf("%-12s", c.name))
			fmt.Println("  " + slot + name + " " + Description.Render(c.description))
		}
	}
	if detailed {
		fmt.Println("\n  " + Subtitle.Bold(true).Render("Daily workflow"))
		steps := []string{"init", "login", "work", "list / refresh", "lock"}
		for i, step := range steps {
			steps[i] = Bold.Foreground(ColorPrimary).Render(step)
		}
		separator := " / "
		if arrow := cfg.Icon("arrow"); arrow != "" {
			separator = " " + arrow + " "
		}
		fmt.Println("  " + strings.Join(steps, Description.Render(separator)))
	}
	if quiet {
		fmt.Println("\nbwenv config | bwenv help --all | bwenv COMMAND --help")
		return
	}
	fmt.Println("\n  " + Description.Render("bwenv config · appearance & detail   |   bwenv COMMAND --help · command help"))
	if !all {
		fmt.Println("  " + Description.Render("bwenv help --all · all commands"))
	}
}
