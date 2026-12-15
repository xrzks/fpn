# fpn

- `just check` must pass before every commit.
- Commands live in `internal/cli`, one file per subcommand; other logic goes in
  its own package under `internal/`.
- Return errors; only `main` prints them. Usage errors point to `--help`.
- Update the README with every flag or command change.
- Never overwrite: every rename goes through `renameNoReplaceOS` (one file per
  OS), and any collision aborts before the first rename.
- After touching platform files, run `go vet ./...` with `GOOS=linux` and
  `GOOS=windows`.
