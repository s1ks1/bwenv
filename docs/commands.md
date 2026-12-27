# Command reference

[Documentation home](../README.md) · [Getting started](getting-started.md) · [Automation](automation.md)

Syntax: `bwenv COMMAND [OPTIONS]`. Run `bwenv help` or `bwenv examples` for terminal
help. Flags go after the command; unexpected flags/arguments return an error.
`bwenv COMMAND --help` displays contextual help. `bwenv help --all` includes
maintenance and integration commands. Set output detail through `bwenv config`;
there is no global verbosity flag, persistent credential store or daemon.

## User commands

| Command | Behavior | Options |
| --- | --- | --- |
| `init` | Interactive provider/folder/item setup and hook installation | `--activation shell\|direnv\|mise` |
| `login` | Authenticate and load the nearest approved project; resume a shell lock | None |
| `list` | Print sorted, unique names loaded for this project in the current shell; no values or provider calls | None |
| `allow` | Approve locally; load only with existing authentication and an unlocked shell, otherwise show the login step | None |
| `disallow` | Disable the nearest project and restore/clear its managed variables | None |
| `remove` | Remove canonical config and backend's generated artifacts; restore/clear variables | None |
| `refresh` | Explicit provider sync/reload; preserves disabled projects | `--shell bash\|zsh\|fish\|powershell` for shell-code output |
| `lock` | Clear invoking-shell credentials/managed variables and pause automatic loading; no provider calls | `--shell bash\|zsh\|fish\|powershell` |
| `logout` | Deprecated provider-wide lock/signout plus local cleanup | `--shell bash\|zsh\|fish\|powershell` |
| `status` | Local project state and one next action; no provider calls | None |
| `doctor` | Safe setup checks with suggested fixes; non-zero when required checks fail | None |
| `config` | Edit and save user preferences | None |
| `migrate` | Convert a supported legacy generated `.envrc` to canonical metadata | `--dry-run` |
| `benchmark` | Report provider timings, subprocess counts and variable count, without values | Provider selection flags below |
| `examples` | Terminal examples | None |
| `version` | Application version | Also `--version` or `-v` |
| `help` | Everyday commands | `--all`; also `--help`, `-h`, or no command |

`remove` leaves shared shell RC integration installed. For mise it removes its
generated source script/block while preserving unrelated settings. None of these
commands deletes your password manager items. Deprecated `logout` applies cleanup
even if provider locking fails, preserving the failure exit status. `lock` affects
only the invoking shell; other terminals and running applications keep their copies.

`list` needs variables loaded through the current integration. It does not infer
active state from a disk cache. Re-run login after upgrading old shell integration.

## Export

Through the installed wrapper, `bwenv export` applies its output to the current
shell. The raw executable prints shell assignments containing secret values.
To obtain raw output intentionally, use `command bwenv export` or an absolute
binary path. This distinction matters for pipelines and scripts.

```sh
bwenv export --project .
bwenv export --provider bitwarden --folder bwenv-demo
bwenv export --provider bitwarden --folder bwenv-demo --folder-id REAL_FOLDER_ID --items REAL_ITEM_ID
```

Replace `REAL_*` placeholders with actual IDs. Export requires existing provider
authentication; it does not prompt or sync.

| Flag | Description |
| --- | --- |
| `--project PATH` | Load `.bwenv.toml` from this directory or file; exclusive with selection flags |
| `--provider SLUG` | `bitwarden` or `1password`; required for direct selection |
| `--folder NAME` | Folder/vault name; required for direct selection even with a folder ID |
| `--folder-id ID` | Avoid folder lookup using a known stable ID |
| `--items ID1,ID2` | Restrict to these item IDs; omitted means all items |
| `--quiet` | Suppress automatic export messages; used by generated hooks |
| `--shell bash\|zsh\|fish\|powershell` | Raw output dialect; default `bash`. `pwsh` aliases `powershell`; `auto` uses the current integration context |

Project exports require local approval. Disabled/unapproved project exports fail explicitly; quiet disabled exports succeed with no
assignments. Generated direnv/mise scripts retain Bash output. The PowerShell
wrapper automatically requests PowerShell output, applies only successful results
and restores previous values on cleanup. An explicit different `--shell` dialect
is returned as text. To intentionally obtain raw PowerShell code, bypass the function:

```powershell
& (Get-Command bwenv -CommandType Application | Select-Object -First 1).Source export --project . --shell powershell
```

This raw output contains secret values; do not include it in shared logs.

## Benchmark

Inside an enabled project:

```sh
bwenv benchmark
```

Or use explicit selection:

```sh
bwenv benchmark --provider bitwarden --folder bwenv-demo --folder-id REAL_FOLDER_ID
```

Benchmark supports `--provider`, `--folder`, `--folder-id`, `--items`. It does not
support `--project` or `--quiet`. For reproducible before/after runs, use the
[performance measurement protocol](performance.md). Fake-provider measurements
are not real-vault latency results.

## Integration commands

These are primarily used by shell integrations. Prefer `login`, `allow` and
`disallow` for daily use.

| Command | Contract |
| --- | --- |
| `hook [bash\|zsh\|fish\|powershell]` | Print native hook code; `pwsh` aliases `powershell`; auto-detect shell if omitted |
| `activate [--shell SHELL]` | Activate nearest approved project without granting approval; native emits assignments |
| `deactivate [--shell SHELL] [--quiet]` | Restore/clear runtime variables without revoking project approval; hooks use `--quiet` to omit routine confirmation |
| `root [--shell-only] [--fingerprint]` | Print nearest canonical root or configuration fingerprint; shell-only honors approval and shell locks |
| `login-hint` | Print a concise instruction to log in; parent-shell integration uses it |

## Aliases

| Alias | Canonical command |
| --- | --- |
| `auth` | `login` |
| `load` | `export` |
| `clean` | `remove` |
| `test` | `status` (not the Go test suite) |
| `deny` | `disallow` |
| `settings` | `config` |

## Output and exit status

Shell-changing commands reserve raw stdout for valid assignments/unsets;
human messages go to stderr. Help/version/status/benchmark have their own human
formats and must not be evaluated as shell code. `list` prints names only, one
per line, suitable for inspection or piping. Themes and output detail do not alter
shell assignments or list output. Errors and required next steps remain visible
in quiet mode; normal automatic success stays silent.

| Exit code | Meaning |
| --- | --- |
| `0` | Success; may produce no output for a quiet disabled project |
| `1` | Invalid syntax, setup/provider failure or another command error |
| `2` | `export --quiet` requires authentication; hooks use this to request a login hint |

Do not assume `eval "$(command bwenv export ...)"` propagates an export failure.
For automation, check the command status before evaluating output; see the
[checked script recipe](automation.md#bashzsh-scripts).
