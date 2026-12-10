# s247cli (npm wrapper)

Status: planned, not published. Two guards make an accidental `npm publish` fail:
`"private": true` and a `prepublishOnly` script that exits 1.

This package runs the [s247cli](https://github.com/JoanathanPS/s247cli) release binary
through `npx` or a global install. It contains no Go code. The CLI itself is documented
in the [main README](../../README.md).

```sh
npx s247cli status        # after publishing
npm install -g s247cli
```

## How it gets the binary

A `postinstall` step downloads the release archive for your OS and CPU from GitHub
Releases (`s247cli_<version>_<os>_<arch>.tar.gz`, `.zip` on Windows), checks its SHA-256
against the release's `checksums.txt`, and unpacks `s247cli` into `vendor/`. The package
version is the release version: package `0.1.0` downloads tag `v0.1.0`. If the download
fails, or install scripts were skipped (`--ignore-scripts`), the launcher tries again on
first run. It stops on any checksum mismatch.

Why this and not one npm package per platform (`optionalDependencies`): that needs six
packages published and kept in step, which is more publishing surface and more approvals.
One package with a checksum-verified download from the release, the same way
`scripts/install.sh` works, is simpler. The cost is that install needs network access to
github.com. The checksum file comes from the same release as the archive, so it detects a
damaged or swapped download, not a compromised release.

It needs Node 18 or later and a `tar` that unpacks `.zip` on Windows (Windows 10 and later
include one).

## Release checklist (needs TL approval; not done yet)

1. Check that the name `s247cli` is free on npm. If it is taken, use a scope and update
   `plugin.json`, the main README and this file.
2. Decide the license and set it in `package.json` and `plugin.json` (both say
   `UNLICENSED` now), then add a `LICENSE` file at the repo root.
3. Tag the release (`vX.Y.Z`), wait for the GitHub release to be published (it is created
   as a draft), and set the `version` here and in `plugin.json` to `X.Y.Z`.
4. Remove `"private": true` and the `prepublishOnly` script from `package.json`. They are
   the guards against an accidental `npm publish`, and removing them is the release step.
5. From `npm/s247cli`, run `npm pack --dry-run`, then `npm publish` (with 2FA).

`go test ./internal/packaging` checks that the versions match `plugin.json` and that the
download names match `.goreleaser.yaml`. `npm test` in this folder runs the launcher tests.
