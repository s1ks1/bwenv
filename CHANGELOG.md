# Changelog

## v3.1.0

- Prepare Go module installation and automate Homebrew/Scoop updates after public
  release verification, with scoped credentials, provenance checks and safe retries.

- Add native Windows PowerShell 5.1 / PowerShell 7 activation and a current-shell
  command wrapper, preserving custom prompts and profile encoding/line endings.
  Restore original variables when switching/leaving projects; handle Unicode,
  multiline values and failure cleanup. Reject empty values on PowerShell <7.5.
  Exercise both Windows editions with Bitwarden/1Password lifecycle tests in CI,
  and include PowerShell setup in installation and command documentation.

- Simplify primary help to seven everyday commands, with contextual help and
  `help --all` for project management, automation and integration commands.
- Add `list` for sorted active variable names without values or provider calls.
- Make `lock` shell-local; retain provider-wide `logout` as a deprecated command.
  Keep project approval, login and runtime deactivation separate.
- Store native/mise approval outside the repository, bound to the checkout and
  selected source. Changed selections and new checkouts require explicit approval.
- Require explicit item selection in init, including a distinct whole-folder
  choice that covers future items. Preserve existing selections when repeating init.
- Add six themes (nordic, hacker, bauhaus, simple, swiss, dracula), independent
  quiet/normal/detailed output, and live settings previews. Default to detailed
  with colored help, aligned icons and a workflow; keep quiet reports plain.
  Add unicode/emoji/nerd (Codicons)/none icon styles, preserving saved preferences.
  Mark theme and icon controls inactive in quiet mode; restore saved choices
  when returning to normal or detailed output.
  Keep settings aligned across icon styles, with the focus marker after the label.
  Remove repeated summaries and focus status/doctor on useful next steps.
- Preserve shell help passthrough, environment restoration, legacy preferences
  and aliases, with Bash/Zsh/Fish integration coverage and updated workflow docs.
- Fail whole-vault 1Password loading if any item cannot be fetched or decoded,
  preventing a successful activation with an incomplete set of variables.
- Strip terminal commands and bidirectional overrides from untrusted display
  text while preserving themes, icons and the original provider identifiers.
- Use one release packaging path with an exact archive allowlist and strict
  checksum/SBOM verification. Remove obsolete Homebrew/Scoop placeholder files,
  ignore local build/secret artifacts, and retain macOS quarantine protections.
  Include dependency notices for every supported platform in archives and Linux
  packages; reject stale notices before packaging.
- Update pinned release tools, make Go module dependencies consistent, and
  report unsupported native Windows arm64 installations clearly. Verify the
  newly installed binary and fail installation if it cannot run.
- Test verified release archives on Windows, Linux and macOS in CI, including
  the installed Ubuntu DEB, safe command behavior and all 72 appearance combinations.

## v3.0.2 - 2026-10-09

- Clear 1Password service-account credentials on logout without attempting `op signout`, which requires a user session.

## v3.0.1 - 2026-10-09

- Pass the selected vault ID when fetching 1Password items, fixing preview and export for service accounts with access to multiple vaults.
- Fix POSIX and PowerShell installer archive names so version tags resolve to the published downloads.

## v3.0.0 - 2026-10-08

- Publish the complete v3 user documentation, command reference, migration guide and accessible workflow demo.
- Retain v2.4.1 downloads and the v2 maintenance branch for possible compatibility patches.

- Harden CI and release preparation with pinned actions/tools, cross-platform checks, unpublished packaging rehearsals, SBOM/checksum verification and draft-only provenance configuration.
- Require exact checksums in both installers; fix Windows home-directory fixtures and validate Fish/mise Node workflows.
- Fix the Windows x/sys vulnerability; source builds now require Go 1.25+.

- Publish the threat model; isolate 1Password signin output, redact runner/decoder errors while preserving typed causes, and reject NUL values before shell output.

- Separate CLI syntax parsing, application workflows and UI rendering; release builds use a thin `cmd/bwenv` entry point while existing root installation paths remain supported.
- Reject unknown commands/options without shell-evaluated output; fix `--version` and `-v`.

- Persist native/mise project disablement until allow/login; directory exit remains temporary deactivation.
- Lock/logout restores or clears managed values and removes provider session variables from the invoking shell, including on provider failure. Automatic loads remain blocked until successful authentication; existing wrappers are upgraded in place.
- Keep mise variable metadata in the referenced project, normalize login-notice paths and upgrade generated scripts on refresh without touching custom scripts.

- Reload native shell secrets when the project config changes in the same directory, restoring variables from the previous selection before loading the new note.
- Fail allow/login before shell output when project approval fails; bound direnv allow/deny/reload and surface actionable failures.
- Resolve explicit project commands from subdirectories, share the canonical activation resolver, and verify malicious disk-derived unset names through real Bash eval.
- Remove plaintext mise env caching and clean legacy caches on installation/reload; a secure memory-only cache remains future agent work.
- Add current architecture, provider, security, contribution and workflow-review documentation.

- Mise uses quiet exports during automatic evaluation, avoiding startup warnings and repeated summaries on every prompt; explicit login/export commands retain diagnostics.

- Unified compact command and hook messages; reloads after login no longer repeat unchanged load summaries. Interactive failures have one owner, direnv status chatter is filtered, and logout no longer repeats its results.

- Mise sources secrets after tool activation (`tools = true`), avoiding recursion through Node shims. Locked vaults leave tool activation available for login, and subprocess pipe waits are bounded after cancellation.

- Existing shell wrappers are upgraded to evaluate `bwenv login` automatically; activation failures are concise and are not retried on every prompt until the session or project changes.

- New projects default to native shell activation; `bwenv config` saves a default choice of shell, direnv, or mise. Existing project modes remain authoritative.
- Init prints the selected backend and required shell setup steps. Native and mise backends remain experimental.
- Fixed hook argument parsing, project switching, environment restoration, activation retries, and mise registration, canonical metadata, relative paths and config preservation.
- Validated cached unset names and runtime state, tightened project metadata to mode 0600, and surfaced approval failures.

## v2.4.1 - 2026-09-27

### Fixed

- `bwenv export --project .` (the command every generated `.envrc` runs) failed
  with `read .: is a directory` after `bwenv init`; directory project paths now
  resolve to `<dir>/.bwenv.toml`.

## v2.4.0 - 2026-09-27

### Added

- `bwenv doctor` reports actionable setup checks with output safe to share in
  issue reports, including FolderID fast-path and `.envrc` permission checks.
- `bwenv refresh` syncs Bitwarden on demand and triggers a direnv reload;
  1Password refreshes through its normal provider request without a sync step.
- Removed the obsolete Auto Sync preference; `bwenv export` remains sync-free.
- New projects with a stable folder ID store versioned, secret-free references in
  `.bwenv.toml`; generated `.envrc` files load them with `bwenv export --project`.
- Existing `.envrc` projects and direct provider/folder export flags remain
  supported. See `docs/migration.md` for the metadata format and compatibility.
- `bwenv migrate --dry-run` previews legacy project changes; `bwenv migrate`
  writes canonical metadata and keeps a permission-restricted `.envrc` backup.
- Migration preserves existing `BW_SESSION` behavior until v3 runtime session
  management is available, and refuses custom shell code it cannot preserve.

### Fixed

- Migrated the module path to `github.com/s1ks1/bwenv/v2` so
  `go install github.com/s1ks1/bwenv/v2@latest` works from the next tagged
  release.
- Plain `go build` / `go install` now reports a real version derived from build
  info (module version or VCS revision) instead of the hardcoded `v2.2.0-dev`.

## v2.3.0 - 2026-09-17

### Performance

- Generated `.envrc` files now persist `--folder-id` and use it as the primary
  lookup key while older files keep the folder-name fallback.
- Non-interactive export no longer performs authentication preflight checks or
  Bitwarden syncs before fetching secrets.
- Bitwarden selected-item export fetches the folder item list once and filters
  selected IDs locally instead of starting one CLI process per item.
- Provider CLI commands now have a five-second non-interactive timeout.
- `.bwenv_vars` is not rewritten when the exported variable names are
  unchanged.

### Notes

- On the reference macOS machine, a warm Bitwarden export improved from
  7182.4 ms with four provider processes to 3112.9 ms with one process.
- The measured improvement is approximately 56.7%; wall-clock timing remains
  a local observation and is not used as a CI gate.

## v2.2.0 - 2026-09-17

### Added

- Phase 0 diagnostics, benchmark reporting, fake provider CLI coverage and
  cross-platform CI guardrails.
- Performance baseline documentation in `docs/performance.md`.
- `bwenv benchmark` reports provider stages, total time, process count and
  variable count without printing secret values.
- A shared, injectable process runner for Bitwarden and 1Password commands.
- CI builds, tests and vets on Linux, macOS and Windows; Linux also checks
  formatting, race conditions, static analysis and known vulnerabilities.
