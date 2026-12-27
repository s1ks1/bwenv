# Configuration

[Documentation home](../README.md) · [Activation](activation.md) · [Commands](commands.md)

bwenv has two configuration levels: user preferences select defaults and presentation;
project metadata selects the provider source and activation for one project.

## User preferences

```sh
bwenv config
```

Use Up/Down to select a setting. Enter/Space cycles choices or toggles a boolean;
**S** saves. Follow the picker footer for cancel controls. Preferences are stored
in `$XDG_CONFIG_HOME/bwenv/config.json`, or `~/.config/bwenv/config.json` when that
variable is unset.

| JSON key | Default | Meaning |
| --- | --- | --- |
| `activation_mode` | `"shell"` | Backend for newly initialized projects |
| `icon_style` | `"unicode"` | `unicode` text symbols, `emoji`, `nerd` (Codicons), or `none` |
| `show_emoji` | `true` | Legacy icon preference; `false` still disables icons |
| `show_direnv_output` | `false` | Show direnv's routine loading/unloading messages |
| `theme` | `"nordic"` | Visual palette and border style |
| `output_detail` | `"detailed"` | `quiet`, `normal`, or `detailed` |
| `show_export_summary` | `true` | Legacy compatibility setting; `false` still suppresses export summaries, hidden from the TUI |

Equivalent full preference file:

```json
{
  "activation_mode": "shell",
  "show_emoji": true,
  "show_direnv_output": false,
  "theme": "nordic",
  "output_detail": "detailed",
  "icon_style": "unicode",
  "show_export_summary": true
}
```

Theme and message volume are independent. Choose `hacker` (green), `bauhaus`
(primary colors, thick borders), `simple` (neutral), `swiss` (red accents),
`nordic` (cool blue), or `dracula` (purple/pink). The settings screen previews
changes live and restores the saved appearance on cancel.

`detailed` is the default: themed help, aligned icons, colored sections, a daily
workflow and useful context. `normal` shows short results with restrained styling.
`quiet` removes banners, icons, colors and routine success/progress from command
reports and help. Interactive choices, keyboard hints, errors and required next
steps remain visible at every level.

Icon style selects the symbols without changing the amount of information;
`none` keeps the chosen detail level and theme while removing icons. `unicode`
works with ordinary terminal fonts. `emoji` uses colorful pictograms throughout
help, messages and interactive pickers, including search and selection indicators.
`nerd` uses a single Codicons family and requires a configured
[Nerd Font](https://www.nerdfonts.com/cheat-sheet); `none` removes decorative icons.
Without icons, pickers show text for focus and selection states.
Quiet mode suppresses icons and theming regardless of the saved choices. In the
settings screen, **Icon style** and **Theme** are marked `inactive in quiet`;
Enter/Space cannot change them until **Output detail** is `normal` or `detailed`.
The saved choices stay visible and apply again when leaving quiet, including
after saving and reopening settings. Inactive options remain reachable to read
the explanation. The settings preview shows unsaved choices; selecting quiet
previews plain text.

Older preference files acquire Nordic/detailed defaults only for missing fields.
Saved `quiet`/`normal` choices and the legacy icon opt-out remain preserved.

Mise's automatic source stays quiet regardless of the detail preference. Direnv
silencing affects the shell's direnv messages, including other direnv projects;
review the RC changes produced by setup when that distinction matters.

## Project metadata

`bwenv init` generates `.bwenv.toml`. Example with placeholder IDs:

```toml
version = 1
provider = "bitwarden"

[project]
folder_id = "REPLACE_WITH_FOLDER_ID"
folder_name = "bwenv-demo"
items = ["REPLACE_WITH_ITEM_ID"]

[activation]
mode = "shell"
# disabled = true
```

Do not paste placeholder IDs into a working project. Use init to obtain actual IDs.
`version = 1` is the **metadata schema**, not the bwenv application version.

| Field | Meaning |
| --- | --- |
| `provider` | `bitwarden` or `1password` |
| `project.folder_name` | Folder name (Bitwarden) or vault name (1Password); required |
| `project.folder_id` | Stable provider ID; avoids a folder-name lookup |
| `project.items` | Explicit item IDs; omit or use `[]` to load all items |
| `activation.mode` | `shell`, `direnv` or `mise` |
| `activation.disabled` | Legacy disable flag, honored until explicit local approval; absence does not grant native/mise trust |

Keep IDs and names aligned if moving a selection. With a stored ID, renaming the
folder display name is not a way to select a different provider source. Re-run
init to browse and change the selection safely. Unknown fields and unsupported
schema versions are rejected rather than silently ignored.

### Precedence

1. `bwenv init --activation MODE` overrides the existing mode or user preference
   for that setup.
2. Without an override, an existing `.bwenv.toml` supplies the mode.
3. For a new project, init uses the user preference `activation_mode`; its default
   is `shell`.
4. Legacy generated `.envrc` is used only when canonical metadata is absent.
   Invalid `.bwenv.toml` is an error, not a reason to fall back to old metadata.

Direct exports can use `--project PATH`, or explicit provider/folder/item flags.
Those two forms cannot be combined. `--project .` reads the specified directory's
file; it does not search its parents. Normal project commands use the nearest
project root, so they work from nested directories.

## What to put in Git

| File | Contains | Guidance |
| --- | --- | --- |
| `.bwenv.toml` | Provider references, selection and activation mode | May be committed after reviewing IDs/names; each checkout needs local approval |
| `.envrc` | Direnv activation command, possibly your custom shell code | Keep local by default; review all code before sharing/trusting |
| `.bwenv.mise.sh` | Generated activation code, no decrypted exports | Regenerate locally or commit only after code review |
| `mise.toml` | Tool settings and activation reference | Review before sharing; teammates still need local trust/authentication |
| `.bwenv_vars` | Variable names for cleanup | Keep local; no values, but names can disclose project context |
| `.envrc.bwenv.bak` | Legacy migration backup | Keep local; review for old sensitive content |

Suggested project `.gitignore` entries:

```gitignore
.bwenv_vars
.envrc
.envrc.bwenv.bak
.bwenv.mise.sh
```

If your team deliberately versions reviewed activation code, adapt these entries.
A committed reference is not a credential, but folder names, IDs and variable
names can still reveal internal context. Never put tokens or decrypted exports
in `.bwenv.toml`, RC files, `.envrc`, mise scripts or Git.

## Local approval

`init` approves the chosen source. Native/mise projects created elsewhere or
upgraded without a local approval record require `bwenv allow`. Review the source
first; `login` authenticates but never grants approval. Direnv additionally keeps
its own allow/deny mechanism; legacy direnv projects retain that compatibility.

Approval records live in `$XDG_STATE_HOME/bwenv/approvals`, or
`~/.local/state/bwenv/approvals`, outside the repository. They bind the canonical
project path and provider/folder/item selection; copying a checkout or changing
the selection requires new approval. `disallow` updates local state without
changing tracked metadata. `lock` pauses only the current shell until login.
