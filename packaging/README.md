# Release packaging

`.goreleaser.yml` is the single source for binary archives, Linux packages,
checksums and dependency inventories. `scripts/package-manifests.py` generates
Homebrew/Scoop manifests from the verified public assets after publication.
Run `make release` for an unpublished rehearsal; `make checksums` verifies the
existing artifacts without rewriting the manifest.

Official archives contain only `bwenv` (or `bwenv.exe`), `LICENSE`, `README.md`
and `THIRD_PARTY_NOTICES.txt`. Linux packages also install the two license files
under `/usr/share/licenses/bwenv/`. After dependency changes, regenerate notices
with `python3 scripts/third-party-notices.py`; packaging rejects stale notices.
Development notes, source fixtures, local configuration and build intermediates
are excluded from those archives by this explicit file list. Generated files
stay in the ignored `dist/` directory.

Homebrew/Scoop use the Installation channels workflow after a maintainer publishes
and marks the verified draft latest. It validates release-workflow attestations,
then generates manifests with actual URLs and SHA256 hashes. Only that workflow
receives the repository-scoped channel tokens from the protected `release`
environment. Missing credentials can be supplied later and the workflow retried;
no assets are rebuilt. See [the release procedure](../docs/release-readiness.md).

`windows/bwenv.cmd` is the convenience launcher used by `make install` on Windows.
