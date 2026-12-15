# fpn

Normalizes file and directory names, on urfave/cli v3.

- `just check` (golangci-lint, rumdl, `go test -race`) must pass before every
  commit.
- `main.go` only runs `internal/cli`. Commands live in `internal/cli`, one file
  per subcommand; logic beyond flag handling goes in its own package under
  `internal/`.
- Return errors instead of printing them: `main` prints one `error:` line. Usage
  errors end with a pointer to `--help`.
- Command tests go through the `run` helper in `internal/cli/root_test.go`.
- Update the README's Usage, Options and Commands with every flag or command
  change.

## Gotchas

- Never overwrite: every rename goes through `renameNoReplaceOS`, which has one
  file per OS (`rename_darwin.go`, `_linux`, `_windows`, `_other`), and any
  collision aborts before the first rename.
- Platform files must keep building elsewhere: run `GOOS=linux go vet ./...` and
  `GOOS=windows go vet ./...` after touching them.
