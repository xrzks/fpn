package cli

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/urfave/cli/v3"
)

//go:embed completion.fish
var completionFish string

// configureCompletionCommand adjusts the `completion` command urfave adds for
// EnableShellCompletion: it is shown in help, offers bash, zsh and fish,
// rejects other shells with an error instead of exiting the process, and
// prints our own fish script, which calls the binary directly so shell
// functions named fpn don't get in the way.
//
// For dynamic values, give a command a ShellComplete that prints one
// `value:description` line per candidate to cmd.Root().Writer.
func configureCompletionCommand(cmd *cli.Command) {
	cmd.Hidden = false
	cmd.Usage = "print the shell completion script"
	cmd.ArgsUsage = "<bash|zsh|fish>"
	cmd.Description = "Fish: fpn completion fish > ~/.config/fish/completions/fpn.fish\n" +
		"Bash: add `source <(fpn completion bash)` to ~/.bashrc\n" +
		"Zsh:  add `source <(fpn completion zsh)` to ~/.zshrc, after compinit"
	cmd.Commands = slices.DeleteFunc(cmd.Commands, func(sub *cli.Command) bool {
		return sub.Name == "pwsh"
	})
	cmd.Action = func(_ context.Context, cmd *cli.Command) error {
		if cmd.NArg() == 0 {
			return cli.ShowSubcommandHelp(cmd)
		}
		return fmt.Errorf("unsupported shell %q: use bash, zsh, or fish (see %s --help)", cmd.Args().First(), cmd.FullName())
	}
	for _, sub := range cmd.Commands {
		sub.Usage = fmt.Sprintf("print the %s completion script", sub.Name)
		if sub.Name == "fish" {
			sub.Action = func(_ context.Context, cmd *cli.Command) error {
				_, err := fmt.Fprint(cmd.Root().Writer, completionFish)
				return err
			}
		}
	}
}

// completeRoot completes only flags: the shells offer files when nothing is
// printed, and the root takes a path. That is why it leaves out the
// `completion` command and stays silent after a whole flag such as -r, which
// urfave would otherwise expand to the long flags starting with that letter.
func completeRoot(ctx context.Context, cmd *cli.Command) {
	// urfave drops flags from cmd.Args, and the shell scripts put
	// --generate-shell-completion last.
	if len(os.Args) < 2 {
		return
	}
	last := os.Args[len(os.Args)-2]
	if !strings.HasPrefix(last, "-") {
		return
	}
	for _, flag := range cmd.Flags {
		if slices.Contains(flag.Names(), strings.TrimLeft(last, "-")) {
			return
		}
	}
	cli.DefaultCompleteWithFlags(ctx, cmd)
}
