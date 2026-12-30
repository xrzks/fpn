// Package cli defines the fpn command-line interface.
package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/xrzks/fpn/internal/normalize"
)

// New builds the fpn command. version is reported by --version.
func New(version string) *cli.Command {
	return &cli.Command{
		Name:      "fpn",
		Usage:     "normalize file and directory names",
		Version:   version,
		ArgsUsage: "<path>",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "dry-run",
				Aliases: []string{"n"},
				Usage:   "show what would happen without making changes",
			},
			&cli.BoolFlag{
				Name:    "recursive",
				Aliases: []string{"r"},
				Usage:   "recursively rename files and symlinks, leaving all directories unchanged",
			},
		},
		// Adds the `completion` command; see completion.go.
		EnableShellCompletion:           true,
		ConfigureShellCompletionCommand: configureCompletionCommand,
		ShellComplete:                   completeRoot,
		// Having a command makes urfave add a help command, which exits the
		// process (status 3) for an unknown topic; --help covers it.
		HideHelpCommand: true,
		// Return usage errors instead of printing them with the full help; main
		// prints the returned error, so this keeps it to a single line.
		OnUsageError: func(_ context.Context, _ *cli.Command, err error, _ bool) error {
			return fmt.Errorf("%w (see fpn --help)", err)
		},
		Action: runRoot,
	}
}

func runRoot(_ context.Context, cmd *cli.Command) error {
	switch {
	case cmd.NArg() != 1:
		return fmt.Errorf("please specify exactly one directory or file (see fpn --help)")
	case cmd.Args().First() == "":
		return fmt.Errorf("path argument must not be empty (see fpn --help)")
	}
	return normalize.Run(cmd.Args().Slice(), normalize.Config{
		DryRun:    cmd.Bool("dry-run"),
		Recursive: cmd.Bool("recursive"),
		Writer:    cmd.Root().Writer,
		ErrWriter: cmd.Root().ErrWriter,
	})
}
