# fpn

`fpn` normalizes file and directory names: it lowercases names, replaces
whitespace and underscores with `-`, and skips `.git` and `.DS_Store`.

## Install

```sh
go install github.com/xrzks/fpn@latest
```

Requires Go 1.27 or newer.

For tab completion, install the completion script:

```sh
# fish
fpn completion fish > ~/.config/fish/completions/fpn.fish
# bash, in ~/.bashrc
source <(fpn completion bash)
# zsh, in ~/.zshrc, after compinit
source <(fpn completion zsh)
```

## Usage

```text
fpn [options] <path>
fpn completion <bash|zsh|fish>
```

Renames one file, symlink, or directory (not its contents). With `--recursive`,
renames every file and symlink below a directory instead, never the directories.
Any collision aborts before anything is renamed, and existing files are never
overwritten. A failure midway does not roll back earlier renames, and case-only
renames on case-insensitive filesystems are refused.

## Options

| Flag          | Alias | Description                                                              |
| ------------- | ----- | ------------------------------------------------------------------------ |
| `--dry-run`   | `-n`  | show what would happen without making changes                            |
| `--recursive` | `-r`  | recursively rename files and symlinks, leaving all directories unchanged |
| `--help`      | `-h`  | show help                                                                |
| `--version`   | `-v`  | print the version                                                        |

## Examples

```sh
# preview, then rename one file: My File.txt -> my-file.txt
fpn -n "My File.txt"
fpn "My File.txt"

# rename every file below the current directory
fpn -r .

# a name starting with a dash
fpn -- "-My File.txt"
```

## Commands

### `completion`

Prints the completion script for `bash`, `zsh` or `fish` (see Install). To
rename a path named `completion`, write `./completion`.

## Development

```sh
just check    # golangci-lint (with gofmt and go vet), go test -race
just build    # bin/fpn, stamped with git describe
```

## License

MIT. See [LICENSE](LICENSE).
