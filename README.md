![gh-tag logo](./assets/logo.png)

# gh-tag

## Installation

```bash
gh extension install givensuman/gh-tag
```

With Nix, use [nix-gh-extensions](https://github.com/givensuman/nix-gh-extensions).

## Usage

### `list`

```bash
gh tag list
gh tag list --limit 50
gh tag list --search v1.
gh tag list --json
```

### `create`

```bash
gh tag create v1.2.3
gh tag create v1.2.3 --commit abc1234
gh tag create v1.2.3 --message "Release v1.2.3"
```

### `delete`

```bash
gh tag delete v1.2.3
gh tag delete v1.2.3 --confirm
```

Pressing Enter at the prompt cancels.

### `view`

```bash
gh tag view v1.2.3
gh tag view v1.2.3 --json
```

### Flags

| Flag | Commands | Description |
| --- | --- | --- |
| `--repo <owner/repo>` | all | Use this repository instead of the one in the current directory |
| `-L`, `--limit <n>` | `list` | Maximum number of tags (default 30) |
| `-S`, `--search <text>` | `list` | Show only tags whose name contains the text |
| `-J`, `--json` | `list`, `view` | Output JSON |
| `-c`, `--commit <sha>` | `create` | Commit to tag (default: head of the default branch) |
| `-m`, `--message <text>` | `create` | Create an annotated tag with this message |
| `-y`, `--confirm` | `delete` | Skip the confirmation prompt |
| `--version` | `gh tag` | Show the version |

## Requirements

Just requires [GitHub CLI](https://cli.github.com/)! Sign in with `gh auth login`.

## License

[MIT](./LICENSE)
