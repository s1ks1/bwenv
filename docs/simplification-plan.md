# Simplification and presentation plan

The everyday workflow is `init` → activate the shell integration once → `login`
→ work → `list` / `refresh` → `lock`. `allow` is explicit project approval;
`login` must never silently re-enable a disabled project.

## 1. Predictable commands and runtime state

- Separate shell-local `lock` from deprecated provider-wide `logout`.
- Make `deactivate` restore runtime state without disabling a project.
- Separate non-interactive `allow` from interactive `login`; respect disabled
  projects and shell locks during refresh and automatic activation.
- Add `list`: sorted unique active variable names, no values, no provider calls.
  Track a shell-local project manifest; disk metadata alone is not active state.
- Pass command help through shell wrappers without evaluating it.

## 2. Explicit choices and local approval

- Empty selection and listing/picker errors must never mean “load everything”.
- Offer an explicit whole-folder choice, including future items, separately from
  selecting all currently visible items.
- Store native/mise approval outside the repository; bind it to project path and
  source/selection. Retain direnv's own file trust and honor legacy disabled flags.
- Report setup and shell integration failures accurately; reuse existing choices
  when re-running init.

## 3. Output detail and themes

- Independent `quiet`, `normal`, `detailed` (default) preferences.
- Consistent `unicode` / `emoji` / `nerd` (Codicons) / `none` icon styles. Detailed help
  restores themed sections and workflow; quiet reports and help stay plain.
- Keep focused interactive pickers, borders, keyboard hints and a live preview.
- Provide `hacker`, `bauhaus`, `simple`, `swiss`, `nordic` (default), `dracula`.
- Normal automatic success is silent. Explicit actions have a short result;
  detailed mode adds useful context. Errors and required next actions stay visible.
- Shell code and lists go to stdout; diagnostics go to stderr. Never print values.
- Consolidate overlapping summary switches while reading existing preferences.

## 4. Navigation and diagnostics

- Main help: `init`, `login`, `list`, `refresh`, `status`, `lock`, `doctor`.
- `help --all` exposes project management, automation and integration commands.
- Preserve existing aliases for compatibility, but omit them from primary help.
- Contextual `COMMAND --help`; compact status for the nearest project; doctor
  diagnoses the selected provider/backend and distinguishes installed from active.

## 5. Verification and documentation

- Check each slice with relevant tests, then the full suite, race checks, vet and
  build. Use fake providers and temporary homes; never contact a personal vault.
- Cover Bash/Zsh/Fish cleanup, help passthrough, failure atomicity, locks, local
  approval and theme/settings compatibility.
- Retain the one-fetch warm path and unchanged-metadata optimization. Measure
  fake-provider subprocess counts; do not describe them as real-vault timings.
- Update command/configuration/workflow docs and note integration upgrade steps.

## Progress

- Baseline: `go test ./...` passes with a sandbox-local Go build cache.
- Phases 1–4 implemented: command separation, active-name listing, explicit
  selection/local approval, output preferences, six themes and focused help and
  diagnostics.
- Phase 5 verified with `go test -race ./...`, `go vet ./...`, a binary build and
  `git diff --check`. Shell integration tests cover Bash, Zsh and Fish with fake
  providers and temporary homes.
- A real pseudo-terminal settings check saves Hacker/detailed preferences and
  confirms that cancelling the next preview preserves the saved settings.
- The wrapper/list/help lifecycle loads two projects with exactly two provider
  item reads; repeated `list` and contextual help add no provider calls. Native
  prompt checks within an unchanged project do not fetch again.
- Command, configuration, setup, activation, automation, troubleshooting and
  security documentation is updated. The workflow animation is regenerated
  using fake data. No real-vault latency claim is made.

## Resulting everyday workflow

1. Run `bwenv init`, choose the source and explicitly select items or the whole
   folder. Source the RC path printed by setup or open a new terminal.
2. Run `bwenv login` when authentication is requested. For a new checkout or a
   changed source, review it and run `bwenv allow` first.
3. Work normally. Use `bwenv list` to inspect names and `bwenv refresh` when the
   provider data needs an explicit refresh.
4. Run `bwenv lock` to clear managed values and credentials from this shell and
   pause automatic loading. Run `bwenv login` to resume.
5. Use `bwenv status` for the next action, `bwenv doctor` for setup diagnostics,
   and `bwenv config` for theme and output preferences.
