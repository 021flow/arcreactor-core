# Arc Reactor floating widget

The widget uses a local copy of the graphics module. It works offline. The default design is Tribute and the window starts pinned above other windows.

## Run

On Windows x64, extract the entire ZIP before opening **Arc Reactor.exe**. Keep the resources and DLLs next to the executable.

On macOS, choose the arm64 build for Apple Silicon or x64 for Intel. Extract **Arc Reactor.app** and move it into Applications. The preview builds have no Developer ID signature or Apple notarization. Gatekeeper may block them. The Windows build has no publisher signature. You can also run from source on either platform with Node.js 24.

```sh
cd desktop
npm ci
npm start
```

## Controls

- Hover over the window to see controls. Drag the ARC label at the top to move it.
- Use the menu or right-click to change window size, toggle Always on Top, minimize or quit.
- Drag the reactor to rotate it. The lower controls select the design, state, stand and motion. In **FX → Display parts**, switch the glass, edges, ring, engraving, support and base on or off. **Core only** hides them together. **Show all** restores them.
- Open **FX** to combine any of twelve effects, such as Aurora, Starlight and Flare. Expand **View & lighting** to adjust yaw, pitch, light X, light Y and intensity. Press Escape to close the panel. The app remembers these settings.
- Under **FX → Token overlay**, toggle **Gauge** and **Percentage** independently. Both start hidden. Changing either setting keeps the file connection active.
- Set the token budget in the upper input. Choose **Follow usage file** and select a local usage JSON or a Claude Code or Codex session JSONL. The app checks for changes every three seconds and reads at most the last 4 MiB. **Disconnect meter** stops reading. The app remembers the budget but does not reopen files on launch.
- Position, size and pinning persist on normal exit. The widget restores the last selected design and effects.

## Build

Run `npm run build` inside this directory to package Windows x64 and both Mac architectures under `out/`. The build copies the graphics module before packaging. It does not sign or notarize the resulting apps. For Mac distribution, sign and notarize on macOS using your own credentials. The bundled entitlements file enables JIT for the renderer.

Run the packaged executable with `--smoke-test` to open an isolated profile and check the default image, canvas, usage API and pinned state. A successful test exits with code 0.

## Preview checks

Use **Start at login** in the packaged app menu to opt in. Quality and FPS settings persist. The app brings the widget back into the work area on display changes and resume. Build and verify separate archives with `bash desktop/archive.sh` from the repository root. See [release operations](../docs/release-operations.md) for signing, soak tests and rollback.

For Claude Code, select a session JSONL file under `~/.claude/projects/`. The viewer totals the latest complete usage per assistant message ID in the final 4 MiB, including input, output, cache writes and cache reads. On large files this rolling count can decrease. It is not a billing estimate.
