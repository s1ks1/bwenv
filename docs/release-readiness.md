# Release verification and publication

The release workflow validates a version tag, builds a draft and attests its
artifacts. Publish the verified draft as latest only after all jobs pass and
provenance verification succeeds. Existing releases must never be replaced.
V3 is the official release line; V2 downloads remain available and possible
patches use the `v2` maintenance branch without changing the latest V3 release.

## Reproduce the checks

Use Go 1.25+ for source compatibility. Release/quality jobs pin Go 1.27.5 and the
analysis tools (Staticcheck v0.8.2, govulncheck v1.8.0, actionlint v1.7.12); action references are pinned to verified commits. The minimum Go
version increased when fixing the Windows `x/sys` vulnerability.

```sh
go mod verify
go test -v -count=1 -race ./...
go vet ./...
staticcheck ./...
govulncheck -show verbose ./...
actionlint
python3 -m unittest discover -s scripts -p 'test_*.py'
make release
python3 scripts/smoke-release.py dist
```

The release rehearsal requires Syft v1.54.0 on PATH; CI installs that pinned
version, alongside GoReleaser v2.20.7. `make release` uses the same configuration
as CI and does not publish; `make checksums` verifies existing artifacts without
replacing their manifest. It produces five platform archives, four Linux packages, five CycloneDX
SBOMs and SHA256 checksums. The verifier requires an exact 14-artifact manifest
and consistent versions; every archive must contain exactly the binary, LICENSE,
README.md and THIRD_PARTY_NOTICES.txt. Dependency notices cover all five targets,
are checked before packaging and are also installed by the Linux packages.
Regenerate them with `python3 scripts/third-party-notices.py` after dependency changes.
Extra entries, links, special files, duplicate names, missing
inventories and checksum mismatches fail verification without executing binaries.
Development builds and snapshots use `3.1.0-dev` until the official v3.1.0 tag is built. The official release version is
injected from its tag; an untagged rehearsal must not claim to be that release.

CI executes minimum-version builds/tests/vet on Ubuntu, macOS and Windows.
Linux additionally installs Bash/Zsh/Fish, direnv, mise and Node, and runs race,
static, vulnerability and workflow checks. It packages only after those jobs
pass. A manual Release workflow dispatch calls the same verification workflow
and uploads unpublished artifacts; it cannot create/push a tag or publish.

After packaging, CI downloads those same artifacts onto Ubuntu, macOS and
Windows, rechecks the complete manifest, and runs the native archive binary.
Ubuntu also installs the DEB package and repeats the smoke test against
`/usr/bin/bwenv`. Version, help, safe unconfigured-project behavior, error exit
codes and all 72 theme/detail/icon combinations are checked. Windows also runs
the packaged hook in Windows PowerShell 5.1 and PowerShell 7, checking help,
custom prompt preservation and local credential cleanup. When PowerShell is
installed on macOS/Linux, that package check runs there too. Tests use a fresh
home/configuration and an empty PATH (only the binary directory for the
PowerShell wrapper), with no authenticated vault. These are
snapshot package checks; the final tagged draft still needs its provenance and
download checks before publication. RPM installation and arm64 execution are
not covered by this runner matrix.

The tag-only release job requires the protected `release` environment, refuses
an existing release and writes a draft without updating installation channels.
The maintainer reviews that environment deployment before building. Artifact
provenance uses GitHub attestations with job-scoped OIDC/attestation permissions.
Attestation issuance must still be exercised in an authorized release; a local
snapshot is not signed provenance. Verify released assets with
`gh attestation verify <archive> --repo s1ks1/bwenv` before distribution.

Both installers now require an exact, unique valid checksum and fail if it cannot
be fetched or verified. This detects tampering against that checksum file; it is
not independent authentication of a compromised repository. GitHub provenance
adds build identity; it does not certify that the source itself is harmless.

## Publish a verified release

1. Merge the release source and documentation to `main` after CI passes.
2. Create an annotated `v3.x.y` tag on that merged commit and push it.
3. Review the protected environment deployment; wait for validation, packaging
   and provenance attestation to succeed.
4. Download the draft assets, run `python3 scripts/verify-release.py DIRECTORY`,
   and verify archive/package provenance with `gh attestation verify`.
5. Publish the draft and mark it latest. Approve the Installation channels
   deployment in the protected `release` environment. It verifies public assets
   and their release-workflow attestations before updating Homebrew and Scoop.
6. Check a downloaded binary's version and help output and confirm the previous
   V2 release still has its assets. Preserve release tags and downloads.

macOS binaries are not notarized, and the Homebrew cask does not remove
quarantine attributes. Windows arm64 packages are not produced.

Real-provider authentication and target-OS installation are separate from the
isolated CI fixtures; report that distinction when publishing.

## Compatibility evidence

The [v3.1 release rehearsal](https://github.com/s1ks1/bwenv/actions/runs/52126301197)
passed all eight CI jobs for commit `15f11c94eb9894fd4a99c455370dee6cbd3d0086`. This includes native Windows, Ubuntu and macOS
tests, Linux race/static/vulnerability checks, package verification and native
package smoke tests. Windows packaged hooks passed in PowerShell
`5.1.26100.34029` and `7.6.11`; Ubuntu also passed after installing the DEB.
The artifacts are unpublished snapshots. A merged or tagged commit must pass its
own CI before publication.

| Area | Verified evidence / remaining release check |
| --- | --- |
| Bash/Zsh/Fish | Native entry/exit, same-directory selection changes, literal quoting, wrapper upgrade and failed-lock cleanup run against real shells with fake providers. Fish activation preserves failed command status before evaluating output. |
| mise + Node | Actual mise evaluation uses an isolated installed Node runtime and shim, including a locked-vault case; no network install or real vault is needed. |
| direnv | Actual approval/login reload behavior is tested with fake providers. |
| Large Bitwarden folders | A 1000-item fixture and selected first/last items retain one provider call and secret-free measurements. |
| Windows | Native PowerShell hooks and current-terminal commands passed on Windows in both Windows PowerShell 5.1 and PowerShell 7. CI runs the complete environment lifecycle with fake Bitwarden/1Password CLIs, including Unicode paths, restoration, lock and failure cleanup. PowerShell 7.5 was also exercised locally on macOS. |
| Packages | Five archive/SBOM pairs and four DEB/RPM files passed manifest and checksum verification. CI passed native archives on Windows/Ubuntu/macOS and the installed Ubuntu DEB, including all 72 appearance combinations. RPM installation and arm64 execution require separate checks. |
| Real vault/version matrix | Requires an explicitly selected development project and authenticated session; fake fixtures do not prove all provider CLI versions. |

Run the safe measurement harness only against the selected development project:

```sh
python3 scripts/measure-performance.py /path/to/test-project \
  --binary /absolute/path/to/bwenv --runs 5 --output /tmp/bwenv-performance.json
```

It records OS/architecture, CLI version, selection count, first authenticated
request, warm runs/median and provider process counts. It does not export values,
record tokens, or dump provider payloads. “First” is not a freshly locked vault or
purged OS cache. Compare the same project/selection/provider version across
before/after binaries; timing is a local observation, not a CI threshold.

## Installation channel credentials

In [Settings → Environments → release](https://github.com/s1ks1/bwenv/settings/environments),
add these **environment secrets** before publishing:

| Secret | Fine-grained token access |
| --- | --- |
| `HOMEBREW_TAP_TOKEN` | `s1ks1/homebrew-bwenv`, Contents: read and write |
| `SCOOP_BUCKET_TOKEN` | `s1ks1/scoop-bwenv`, Contents: read and write |

Use separate tokens scoped to those repositories. The existing environment
reviewer remains required; tokens are supplied only to their channel update step.
The built-in GitHub token creates the draft and attestations; no extra release
token is needed. Go installation uses the public module tag and needs no token.

After manually publishing the verified draft as **latest**, the Installation
channels workflow downloads the public assets, validates every checksum and
checks each asset's provenance against the release workflow, tag and source
commit. It generates the macOS cask and Windows x64 Scoop manifest from those
assets, then updates the external repositories. It preserves macOS quarantine.
Linux uses the verified archives, install script, DEB/RPM packages or Go.

If a token is missing or expires, add/replace it and manually run **Installation
channels** on `main`, supplying `v3.1.0`. Retrying is safe: unchanged manifests
are skipped and older releases cannot downgrade the channels. A failure after
one channel updates may leave the other pending; rerun to complete it. Do not
rebuild or replace published assets to retry a channel update.

The publication trigger requires a maintainer to publish the draft through the
GitHub UI or an authenticated personal CLI session. Events created with the
workflow's built-in token do not start another workflow automatically.

After publication, verify the public module and package channels:

```sh
go install github.com/s1ks1/bwenv/v3@v3.1.0
bwenv --version
brew update && brew upgrade --cask bwenv
```

```powershell
scoop update
scoop update bwenv
bwenv --version
```

CI also installs both Go entry points through an isolated file module proxy,
checking the module's version metadata without publishing a test tag. Public Go
proxy indexing can take time after the tag is pushed; retry rather than changing
an already published tag.
