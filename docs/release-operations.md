# Release operations

Use Node 24 and Go 1.27. The repository is [021flow/arcreactor-core](https://github.com/021flow/arcreactor-core). The web component has no runtime dependencies. The Electron application ships separately.

## Distribution boundary

Original software is MIT licensed. Review [license scope and credits](../NOTICE.md) before redistribution. Preserve all third-party notices. The JS and desktop builds include Tribute. Review the excluded material separately before packaging for a public registry or app store.

## Rehearse a release

1. Start from a clean checkout. Run `npm ci`. To cut a new version use `npm version <version> --no-git-tag-version` and `node scripts/freeze.mjs`. The freeze command refuses to reuse an existing version directory. Preserve all previous snapshots. Review the diff and API declarations.
2. Run `npm run verify`. Save the versioned artifacts and SHA256SUMS. Review compressed package size and compare archived JS checksums with the previous release. Never replace a published file. Tag the tested commit only after review.
3. Start `artifacts/$(cat graphics/version.txt)/arc-demo -listen 127.0.0.1:18767`. Run `npx playwright install --with-deps chromium firefox webkit`, then `npm run browser`, `ENGINE=firefox npm run browser` and `ENGINE=webkit npm run browser`. Use `UPDATE=1` only to prepare reviewed replacement Chromium baselines. Run `MATRIX=1 npm run performance` and `SECONDS_PER_RUN=1800 npm run performance`. Log hardware, DPR, thermal behavior and memory separately. Verify on actual Safari, iOS, Edge and Android before making support claims.
4. On the deployed host run `bash scripts/deploy.sh`. The script checks digests, keeps one previous binary and automatically restores it on local health failure. Run `bash scripts/health.sh` from the checkout to compare HTTPS payloads. For an external failure inspect DNS and service logs before deciding to roll back. Run `bash scripts/deploy.sh rollback` and check the previous home page and module. A full binary rollback can remove newer version paths. Keep the version archive available when building a corrective release.
5. Check `systemctl --user is-enabled arc-core-demo arc-core-tunnel` and the user journal after boot. See [host notes](../deploy/systemd/README.md). Compare 200 responses, MIME, CORS, cache policy and hashes for each supported path. Contact the maintainers through the repository with OS, browser, version and a minimal preset. Omit account files, prompts and keys.

## Desktop release

Run `npm ci` in desktop. On Linux run `bash desktop/archive.sh` from the root. Optional RCODESIGN must point to an absolute executable for local ad hoc signing. Each build writes fresh preview ZIPs under desktop/out. Retain the previous directory and verify SHA256SUMS before extraction. Quit the app first. Back up the app user data directory before upgrading. Extract into a new directory, run the executable with `--smoke-test`, then check position, preferences and Start at login. For rollback quit, restore the previous data directory, launch the previous binary and refresh the login item.

For production use a trusted signing identity on each platform before archiving. On macOS verify nested signatures, notarize with the publisher account, staple, verify Gatekeeper acceptance and test launch on Intel and Apple Silicon. On Windows verify the publisher signature, launch on a clean account and check SmartScreen. The ZIP smoke tests do not establish publisher trust. Test moving across displays, changing DPI, unplugging a monitor, sleep and wake, invalid settings and reboot. Run `desktop/soak.ps1 -Executable <absolute-path>` on an idle Windows test desktop for eight hours. The test opens the widget and closes its test window at the end. Review the CSV for CPU deltas, memory growth and GPU engine utilization. Missing counters require a native performance trace.

The RC module is 56,871 bytes before compression. If the host is unavailable, serve the verified JS from your application's static directory with a JavaScript MIME type. For module load errors check the exact version path, CORS and script policy. For blank output check positive host dimensions and allow data URI images for fallback. For local npm failures verify Node 24, the archive checksum and its full filename. For a 404 on a historical version use a verified archive. Never substitute the current module silently.

Use `node scripts/release-gate.mjs` for mandatory web checks or append `--desktop` for the full 25-item review. A nonzero exit lists unresolved checks. Mark an item complete only with evidence. CI for a candidate can pass while the final release gate is still closed.
