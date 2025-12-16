/*
Copyright © 2022 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"

	"github.com/charmbracelet/fang"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/hawkrives/glab-dash/internal/config"
	"github.com/hawkrives/glab-dash/internal/gitlab"
	"github.com/hawkrives/glab-dash/internal/secrets"
)

var (
	Version = "dev"
	Commit  = ""
	Date    = ""
	BuiltBy = ""
)

var (
	cfgFlag string

	logo = ""

	rootCmd = &cobra.Command{
		Use: "glab-dash",
		Long: lipgloss.JoinVertical(lipgloss.Left,
			"A rich terminal UI for GitLab that doesn't break your flow.",
			"Visit https://github.com/hawkrives/glab-dash for the docs."),
		Short:   "A rich terminal UI for GitLab that doesn't break your flow.",
		Version: "",
		Example: `
# Running without arguments will either:
#   - Use the global configuration file
#   - Use a local .glab-dash.yml file if in a git repo
glab-dash

# Run with a specific configuration file
glab-dash --config /path/to/configuration/file.yml

# Run with debug logging to debug.log
glab-dash --debug

# Print version
glab-dash -v
	`,
		Args: cobra.MaximumNArgs(1),
	}
)

func Execute() {
	if err := fang.Execute(context.Background(), rootCmd, fang.WithVersion(rootCmd.Version),
		fang.WithoutCompletions(), fang.WithoutManpage()); err != nil {
		os.Exit(1)
	}
}

func buildVersion(version, commit, date, builtBy string) string {
	result := version
	if commit != "" {
		result = fmt.Sprintf("%s\ncommit: %s", result, commit)
	}
	if date != "" {
		result = fmt.Sprintf("%s\nbuilt at: %s", result, date)
	}
	if builtBy != "" {
		result = fmt.Sprintf("%s\nbuilt by: %s", result, builtBy)
	}
	result = fmt.Sprintf("%s\ngoos: %s\ngoarch: %s", result, runtime.GOOS, runtime.GOARCH)
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Sum != "" {
		result = fmt.Sprintf("%s\nmodule version: %s, checksum: %s", result, info.Main.Version, info.Main.Sum)
	}

	return result
}

func init() {
	rootCmd.PersistentFlags().StringVarP(
		&cfgFlag,
		"config",
		"c",
		"",
		`use this configuration file
(default lookup:
  1. a .glab-dash.yml file if inside a git repo
  2. $GLAB_DASH_CONFIG env var
  3. $XDG_CONFIG_HOME/glab-dash/config.yml
)`,
	)
	err := rootCmd.MarkPersistentFlagFilename("config", "yaml", "yml")
	if err != nil {
		log.Fatal("Cannot mark config flag as filename", err)
	}

	rootCmd.Version = buildVersion(Version, Commit, Date, BuiltBy)
	rootCmd.SetVersionTemplate(`glab-dash {{printf "version %s\n" .Version}}`)

	rootCmd.Flags().Bool(
		"debug",
		false,
		"passing this flag will allow writing debug output to debug.log",
	)

	rootCmd.Flags().String(
		"cpuprofile",
		"",
		"write cpu profile to file",
	)

	rootCmd.Flags().BoolP(
		"help",
		"h",
		false,
		"help for glab-dash",
	)

	rootCmd.Run = func(_ *cobra.Command, args []string) {
		cfg, err := config.ParseConfig(config.Location{ConfigFlag: cfgFlag})
		if err != nil {
			log.Fatal("Failed to parse config", "err", err)
		}

		secretRegistry := secrets.NewDefaultRegistry()
		token, err := secretRegistry.Get(context.Background(), cfg.Auth.Secret)
		if err != nil {
			log.Fatal("Failed to get secret", "err", err)
		}

		client, err := gitlab.NewClient(gitlab.ClientConfig{
			Instance: cfg.Instance,
			Token:    token,
		})
		if err != nil {
			log.Fatal("Failed to create GitLab client", "err", err)
		}

		_, username := client.CurrentUser()
		fmt.Printf("Connected to GitLab as %s\n", username)
	}
}
