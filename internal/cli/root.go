// root.go defines the root Cobra command and registers all subcommands.
// When invoked with no subcommand, it launches the interactive TUI.
package cli

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/bluebear-io/angry-bear/internal/adapter"
	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/tui"
	"github.com/bluebear-io/angry-bear/internal/workspace"
)

// NewRootCommand builds and returns the root command with all subcommands.
func NewRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "angry-bear",
		Short: "Enforce skill-loading requirements for AI coding agents",
		RunE:  tuiRunE,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Auto-install hooks on every command except hook/completion
			// (hook would cause infinite recursion, completion is non-interactive)
			name := cmd.Name()
			if name == "hook" || name == "completion" || name == "version" || name == "enable" || name == "disable" || name == "doctor" || name == "run" {
				return nil
			}
			InitAgentOptions()
			result := EnsureHooksInstalled()
			PrintHookSetup(result)
			return nil
		},
	}

	rootCmd.PersistentFlags().String("config", "", "Override config file path")
	rootCmd.PersistentFlags().Bool("verbose", false, "Enable debug logging to stderr")

	rootCmd.AddCommand(NewHookCommand())
	rootCmd.AddCommand(NewStatusCommand())
	rootCmd.AddCommand(NewCleanCommand())
	rootCmd.AddCommand(NewDoctorCommand())
	rootCmd.AddCommand(NewVersionCommand())
	rootCmd.AddCommand(NewAddCommand())
	rootCmd.AddCommand(NewRulesCommand())
	rootCmd.AddCommand(NewRmCommand())
	rootCmd.AddCommand(NewEnableCommand())
	rootCmd.AddCommand(NewDisableCommand())
	rootCmd.AddCommand(NewJudgeCommand())
	rootCmd.AddCommand(NewConsoleCommand())

	return rootCmd
}

// tuiRunE launches the interactive TUI when angry-bear is run with no subcommand.
// First shows a project picker, then loads the selected project's config and skills.
func tuiRunE(cmd *cobra.Command, args []string) error {
	for {
		switchRequested, err := tuiRunOnce(cmd, args)
		if err != nil {
			return err
		}
		if !switchRequested {
			return nil
		}
	}
}

func tuiRunOnce(cmd *cobra.Command, args []string) (bool, error) {
	logger := slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), &slog.HandlerOptions{Level: slog.LevelWarn}))

	// 1. Discover projects on the machine that have skills.
	projects, err := workspace.Projects()
	if err != nil {
		return false, err
	}

	// Show logo
	printLogo()

	var projectRoot string
	var selectedProject *adapter.MergedProject

	if len(projects) == 0 {
		// No projects found -- fall back to cwd
		cwd, err := os.Getwd()
		if err != nil {
			return false, fmt.Errorf("getting working directory: %w", err)
		}
		projectRoot = engine.ResolveProjectRoot(cwd)
	} else {
		var opts []huh.Option[string]
		for _, p := range projects {
			skillCount := workspace.CountSkills(p.Path)
			agents := strings.Join(p.Agents, ", ")
			copies := ""
			if len(p.LocalPaths) > 1 {
				copies = fmt.Sprintf(", %d copies", len(p.LocalPaths))
			}
			label := fmt.Sprintf("%s  (%s%s) [%d skills]", p.Name, agents, copies, skillCount)
			opts = append(opts, huh.NewOption(label, p.Path))
		}
		if len(opts) == 0 {
			cwd, cwdErr := os.Getwd()
			if cwdErr != nil {
				return false, fmt.Errorf("getting working directory: %w", cwdErr)
			}
			projectRoot = engine.ResolveProjectRoot(cwd)
			// Skip the picker — go straight to TUI with cwd project
			goto loadConfig
		}

		var selectedPath string
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("Select a project").
					Description("Showing all projects with Claude Code or Cursor sessions").
					Options(opts...).
					Value(&selectedPath),
			),
		).WithTheme(huh.ThemeDracula())

		err = form.Run()
		if err != nil {
			return false, err
		}

		// Find the matching MergedProject for available paths.
		for i := range projects {
			if projects[i].Path == selectedPath {
				selectedProject = &projects[i]
				break
			}
		}

		// For multi-checkout repos without a preferred path, let user pick.
		projectRoot, err = resolveCheckoutPath(selectedPath, selectedProject, logger)
		if err != nil {
			return false, err
		}
	}

loadConfig:
	proj, err := workspace.Load(projectRoot)
	if err != nil {
		return false, err
	}
	if configPath, _ := cmd.Flags().GetString("config"); configPath != "" {
		proj.ConfigPath = configPath
	}
	if selectedProject != nil {
		proj.Paths = selectedProject.LocalPaths
	}

	// 2. Create TUI model and load event log.
	model := tui.NewApp(proj.Config, proj.RuleSources, proj.ConfigPath, proj.Root, proj.Skills, proj.Loaded, proj.Global, proj.RepoConfigDir, proj.Paths)
	model.SetHookHealthFn(CheckHookHealth)
	model.LoadEvents(proj.Root)
	p := tea.NewProgram(model, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return false, err
	}
	if app, ok := finalModel.(tui.App); ok {
		return app.SwitchRequested(), nil
	}
	return false, nil
}

// resolveCheckoutPath handles multi-checkout repos. If a preferred path is already
// set and valid, it is used. Otherwise, for repos with multiple checkouts, a
// sub-menu lets the user pick which path to use, then saves the preference.
func resolveCheckoutPath(selectedPath string, project *adapter.MergedProject, logger *slog.Logger) (string, error) {
	if project == nil || len(project.LocalPaths) <= 1 {
		return selectedPath, nil
	}

	// Check for existing preferred path.
	home, err := os.UserHomeDir()
	if err != nil {
		return selectedPath, nil
	}

	repo := engine.ResolveRepoIdentity(selectedPath)
	if repo == nil {
		return selectedPath, nil
	}

	repoConfigDir := engine.RepoConfigDir(home, repo)
	prefs, err := engine.LoadRepoPreferences(repoConfigDir)
	if err != nil {
		logger.Warn("failed to load repo preferences", "error", err)
		return selectedPath, nil
	}

	// If a preferred path exists and is among the discovered paths, use it.
	if prefs.PreferredPath != "" {
		for _, lp := range project.LocalPaths {
			if lp == prefs.PreferredPath {
				return prefs.PreferredPath, nil
			}
		}
	}

	// No valid preference -- show sub-menu for path selection.
	pathOpts := make([]huh.Option[string], len(project.LocalPaths))
	for i, lp := range project.LocalPaths {
		pathOpts[i] = huh.NewOption(lp, lp)
	}

	var chosenPath string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(fmt.Sprintf("Multiple checkouts for %s", project.Name)).
				Description("Select which local copy to use (will be saved as default)").
				Options(pathOpts...).
				Value(&chosenPath),
		),
	).WithTheme(huh.ThemeDracula())

	err = form.Run()
	if err != nil {
		return selectedPath, nil
	}

	// Save the chosen path as preferred.
	prefs.PreferredPath = chosenPath
	err = engine.SaveRepoPreferences(repoConfigDir, prefs)
	if err != nil {
		logger.Warn("failed to save repo preferences", "error", err)
	}

	return chosenPath, nil
}

// Execute runs the root command.
func Execute() error {
	return NewRootCommand().Execute()
}
