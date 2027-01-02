# ARC REACTOR CORE

Turn AI activity, token usage or build status into a glowing **WebGL reactor**. Paste one web component into your app, or use a looping GIF in your GitHub profile. No runtime dependencies.

[![Classic reactor](graphics/social/classic.gif)](https://arcreactor-core.021flow.com/?utm_source=github#profiles) [![Hex reactor](graphics/social/hex.gif)](https://arcreactor-core.021flow.com/?utm_source=github#profiles) [![Delta reactor](graphics/social/delta.gif)](https://arcreactor-core.021flow.com/?utm_source=github#profiles)

**[Try the playground](https://arcreactor-core.021flow.com/?utm_source=github) · [Copy a GitHub profile GIF](https://arcreactor-core.021flow.com/?utm_source=github#profiles) · [Paste into HTML](#paste-into-html)**

## Install from npm

```sh
npm install @021flow/arcreactor-core
```

The [npm package](https://www.npmjs.com/package/@021flow/arcreactor-core) includes TypeScript declarations. The current release is a **1.0 release candidate**. [See the JavaScript API](#use-the-javascript-api).

**Want a live activity meter?** [Generate a daily reactor from your GitHub contributions, streak and merged PRs](docs/activity.md).

## Add a reactor to your GitHub profile

Paste this into your profile README. Replace `classic.gif` with `hex.gif` or `delta.gif` for the other designs. These are pre-rendered loops. Use the web component for live data.

```md
[![Arc Reactor](https://raw.githubusercontent.com/021flow/arcreactor-core/main/graphics/social/classic.gif)](https://github.com/021flow/arcreactor-core)
```

Star the repository to find the designs again. [Explore live examples](https://arcreactor-core.021flow.com/?utm_source=github#gallery) and use **Copy link** to share your lighting, camera and effects without token counts or file paths.

Watch the 15-second tour in [English](https://arcreactor-core.021flow.com/?lang=en#intro) or [Korean](https://arcreactor-core.021flow.com/?lang=ko#intro).

[Live playground](https://arcreactor-core.021flow.com/) · [Installation guide](https://arcreactor-core.021flow.com/#install) · [Download the ES module](https://arcreactor-core.021flow.com/v/1.0.0-rc.3/arc-reactor.js)

![Classic copper coils and the Tribute glass case rendered by the library](https://raw.githubusercontent.com/021flow/arcreactor-core/main/docs/reactors.png)

## Rendering

The WebGL renderer uses GGX specular highlights, brushed steel, individual copper turns with terminal screws, layered glass reflections and shadows below the stand. Choose **High** or **Static** to sample additional contact shadows. Use **View & lighting** to see the reflections move. The SVG fallback remains a simplified still illustration.

## Floating desktop app

The [Windows and macOS widget](desktop/README.md) supports pinning, dragging, size presets, local usage files and saved preferences. It works offline.

## Paste into HTML

```html
<script type="module">
  import { defineReactor } from 'https://arcreactor-core.021flow.com/v/1.0.0-rc.3/arc-reactor.js';
  defineReactor();
</script>

<arc-reactor variant="tribute" state="thinking" effect="crackle orbit" view="25 10" light="-0.42 0.62 1.4" style="width:min(100%, 420px)"></arc-reactor>
```

The hosted module tracks the live demo. To pin a copy, download the file, serve it alongside your HTML over HTTP or HTTPS and change the import to `./arc-reactor.js`. The browser needs no connection to our server when you self-host.

## Display stand and AI token meter

Add `stand` to any design except Tribute for a metal base with illuminated support arms. The segmented arc shows the fraction of a **token budget used**. Both features are optional.

```html
<arc-reactor id="ai" variant="hex" stand tokens="6200" limit="10000"></arc-reactor>
```

The playground and desktop widget start with both token overlays off. In **Token overlay**, switch **Gauge** and **Percentage** independently. Hiding an overlay does not disconnect a usage file. In the desktop widget, connect a file from the menu to supply live counts.

For compatibility, a standalone element with `tokens` and `limit` shows the gauge by default. Toggle `no-gauge` to hide the arc without clearing the data and `show-usage` to show the percentage. For example, this displays only the percentage.

```html
<arc-reactor variant="tribute" tokens="6200" limit="10000" no-gauge show-usage></arc-reactor>
```

After calling `defineReactor()`, pass each completed AI response to your app's handler. Keep provider keys on your server. Use a running total only when each response reports a single request.

```js
import { tokenUsage } from '@021flow/arcreactor-core';

const core = document.querySelector('#ai');
let total = Number(core.getAttribute('tokens'));
const budget = 10000;
function onResponse(response) {
  total += tokenUsage(response, budget).used;
  core.setUsage(total, budget);
}
```

For an already cumulative report, call `core.setUsage(report, budget)` directly. The helper accepts a count, a usage object, or an object containing `usage`. It prefers `total_tokens`, otherwise sums `input_tokens` and `output_tokens` or `prompt_tokens` and `completion_tokens`. Cached and reasoning subtotals are never added separately. The arc stops at 100% while the count can exceed the budget. Call `core.setUsage(null)` to hide it. The budget is your own reference value, independent of billing or subscription limits.

For Claude Code, select a session JSONL file under `~/.claude/projects/`. The viewer totals the latest complete usage per assistant message ID in the final 4 MiB, including input, output, cache writes and cache reads. On large files this rolling count can decrease. It is not a billing estimate.

In the playground, **Open usage file** reads a local JSON response or a Claude Code or Codex session JSONL snapshot. **Follow local file** in supported browsers checks the selected file every three seconds. Enable **Codex last turn only** to read `info.last_token_usage` instead of cumulative totals. For Codex, select a session under `~/.codex/sessions/`. The viewer reads the latest `token_count` event with `info.total_token_usage` in the final 4 MiB. File data stays in the browser. Copied HTML includes the current counts only when an overlay is enabled. It does not include a live connection. Moving the sample slider stops following.

## Choose a design

| `variant` | Core | Windings | Default light |
| --- | --- | ---: | --- |
| `tribute` | Engraved ring and glass display case with a removable base | 10 | Ice blue |
| `classic` (default) | Round lens with rotating segments | 10 | Blue |
| `delta` | Triangular lens | 6 | Cyan |
| `hex` | Hexagonal lens | 12 | Violet |
| `halo` | Open center with two luminous rings | 4 | Amber |
| `nova` | Diamond lens | 8 | Pink |

Change the design at runtime with `element.setAttribute('variant', 'halo')` or `core.setVariant('halo')`. The SVG helper accepts the same designs, for example `reactorIcon('default', 'hex')`. Status colors override the design's default light while keeping its geometry.

## States and effects

Set `state` to `default`, `idle`, `pending`, `thinking`, `streaming`, `charging`, `success`, `warning`, `error` or `offline`. Offline dims the light and stops motion. Combine any of the twelve effects by separating their names with spaces in `effect`. Use `normal` or remove the attribute to clear the extra layers. The default reactor motion continues until you enable `static`.

| Effect | Appearance |
| --- | --- |
| `aurora` | Flowing green and violet curtains around the coils |
| `starlight` | Scattered points of light that twinkle independently |
| `flare` | Horizontal lens flare with a drifting reflection |
| `helix` | Two luminous strands winding around the inner ring |
| `prism` | Rotating spectral colors across the coils |
| `corona` | A turbulent golden rim with fine glowing rays |
| `crackle` | Short, branching electrical arcs between coils |
| `lightning` | Radial bolts from the core |
| `scan` | Rotating light sweep |
| `ripple` | Expanding rings |
| `orbit` | Moving particle trails |
| `breathe` | Slow brightness cycle |

Import the `states` and `effects` arrays to populate your own controls.

Moving from pending to success or error produces a pulse. Add the boolean `static` attribute to freeze the graphic. The renderer also respects reduced motion preferences.

```js
const core = document.querySelector('arc-reactor');
core.setAttribute('state', 'success');
core.toggleAttribute('static', true);
```

## Tribute display case

The WebGL renderer places the engraved metal ring, reactor, post and base inside a glass volume. The camera projects all eight corners of the case. Front and rear glass reflections are depth-tested against the internal parts. The engraving uses vector outlines traced from the supplied reference frame, so it needs no installed font. The SVG fallback is a fixed front view.

Choose **Front** to inspect the lettering, or set `view="0 0"`. The default view is 14° yaw and 9° pitch. The glass edges, post and reactor move together when you drag. Use **All off** and leave **Gauge** and **Percentage** off to see the unadorned model.

## Display parts

Use **Display parts** in the playground or the desktop FX panel. Select **Core only** to remove the surroundings or **Show all** to restore them. The light effects and token meter remain independent.

```html
<arc-reactor variant="tribute" hide-parts="glass edges engraving"></arc-reactor>
```

The available names are `glass`, `edges`, `ring`, `engraving`, `post` and `base`. The engraving requires its ring. Other designs support the outer ring and the support and base of their optional stand. The JavaScript API accepts `hideParts` at creation and `core.setHiddenParts(['post', 'base'])` at runtime. Pass an empty array to restore all parts.

## Camera and lighting

Drag the preview in the playground or desktop app to aim the reactor. Open **View & lighting** for presets, fine adjustment and reset. **All off** clears only the effects. Copied snippets include the selected angles and lighting.

- `view="25 10"` sets yaw and pitch in degrees. The ranges are −55 to 55 and −40 to 40. Removing the attribute restores automatic placement and motion.
- `light="-0.42 0.62 1.05"` sets the horizontal and vertical position of the main studio light from −1 to 1 and its intensity from 0 to 3. Positive values move it right and up. Other reflections and the core's own glow remain visible.
- The controls are part of the demo and widget. A standalone element responds to attributes. The static SVG fallback cannot render shader effects or a custom viewpoint.

## Use the JavaScript API

Install the release candidate directly from GitHub.

```sh
npm install https://github.com/021flow/arcreactor-core/releases/download/v1.0.0-rc.3/021flow-arcreactor-core-1.0.0-rc.3.tgz
```

From your app, install a local checkout with `npm install /path/to/arcreactor-core`. The package includes TypeScript declarations. You can also import the same functions from the standalone module.

```js
import { createReactor, reactorIcon } from '@021flow/arcreactor-core';

const host = document.querySelector('#preview');
host.style.cssText = 'width:100%;height:320px';
const core = createReactor(host, { variant: 'hex', state: 'pending' });
core.setState('success');
core.setEffect(['crackle', 'orbit']);
core.setView([25, 10]);
core.setLight([0.6, 0.3, 1.8]);

const svg = reactorIcon('success'); // SVG string for icons or server rendering
// Call core.destroy() when your component unmounts.
```

Each instance owns its canvas, animation loop and state. Give the host a width and height. The canvas follows changes to the host size. In a framework, create the instance after mounting and destroy it during cleanup. The custom element handles cleanup automatically.

| Method | Effect |
| --- | --- |
| `setEffect(effect)` | Set one effect or an array of effects. An empty array clears them |
| `setView(angles)` | Set yaw and pitch or pass null to restore defaults |
| `setLight(values)` | Set main light X, Y and intensity or pass null to reset |
| `setStand(boolean)` | Show or hide the pedestal |
| `setUsage(value, limit)` | Update the token meter |
| `setVariant(variant)` | Change the design in place |
| `setState(state)` | Change color and rotation speed |
| `setStatic(boolean)` | Draw a still frame that updates on state changes |
| `setPaused(boolean)` | Suspend or resume rendering |
| `setInteractive(boolean)` | Switch between foreground and adaptive background rendering |
| `destroy()` | Release resources and remove the graphic |

For custom placement, pass a `layout(width, height)` callback returning `{ x, y, r, tilt: [xAngle, yAngle], dim }`. The center and radius use CSS pixels from the upper left, angles use radians and full brightness is 1.

[![GitHub stars](https://img.shields.io/github/stars/021flow/arcreactor-core?style=flat)](https://github.com/021flow/arcreactor-core/stargazers)
[![MIT License](https://img.shields.io/badge/license-MIT-32b898)](LICENSE)
[![100% AI-Coded](https://img.shields.io/badge/100%25-AI--CODED-39bcd9)](#credits-and-license)
![Version](https://img.shields.io/badge/version-1.0.0--rc.3-608ae0)
[![Verify](https://github.com/021flow/arcreactor-core/actions/workflows/verify.yml/badge.svg)](https://github.com/021flow/arcreactor-core/actions/workflows/verify.yml)
![Zero runtime dependencies](https://img.shields.io/badge/runtime_dependencies-0-32b898)
![WebGL / SVG](https://img.shields.io/badge/WebGL-SVG-53657c)
[![Windows and macOS](https://img.shields.io/badge/preview-Windows_%2F_macOS-53657c)](desktop/README.md)
[![Live demo](https://img.shields.io/badge/demo-live-32b898)](https://arcreactor-core.021flow.com/)

## Development

Run `npm test` with Node.js 24. To serve the playground from this checkout, run `go run ./cmd/arc-demo` with Go 1.27 and visit [localhost](http://127.0.0.1:18761/). The Go server embeds the module and demo at build time.

### Optional Google Analytics 4

Set `GA4_MEASUREMENT_ID` on the demo server and restart it to enable the consent prompt. Without a valid ID the Google tag stays disabled. The standalone library never loads it. The demo respects Do Not Track and Global Privacy Control. Visitors can change their choice in the footer. After opt-in, GA4 measures page views, `intro_play`, `intro_complete`, and `arc_*` interactions such as `arc_github` and `arc_copy_code`.

[Deployment](deploy/systemd/README.md) · [Optional Woodpecker integration and Go tools](docs/woodpecker.md)

## Credits and license

**100% AI-CODED** · Human-directed. AI-generated.

Creative direction by [Wayne Ryu](https://github.com/WayneRyu021) · [021flow](https://github.com/021flow) · [wayne.ryu@021flow.com](mailto:wayne.ryu@021flow.com)

This credit applies to the original graphics code. Original software is available under the [MIT License](LICENSE). See [license scope and third-party credits](NOTICE.md) for exclusions, including the film-inspired Tribute design and reference-derived lettering. Independent fan project, unaffiliated with Marvel Studios or Disney.

Woodpecker-derived web code retains its [Apache 2.0 license](web/LICENSE) and [notices](web/NOTICE).

## Release candidate and installation

Use a fixed version URL for production integrations. The version directory is immutable. The unversioned module and `/latest/arc-reactor.js` track the running playground, including release candidates. Unknown versions return 404. Older URLs with `?v=0.9.0` resolve to the original 0.9.0 module.

For a local installation, run `npm pack` in the checkout. Install the archive from your application.

```sh
npm install /path/to/021flow-arcreactor-core-1.0.0-rc.3.tgz
```

Run `npm ci && npm run examples` and then `python3 -m http.server 8080 --bind 127.0.0.1` from the checkout. Open [the local examples](http://127.0.0.1:8080/examples/browser/) to switch between plain HTML, React and Vue. The React example uses a transparent rectangular host. For server rendering, import the module anywhere and call DOM APIs after mounting.

## Presets, performance and errors

```js
import { exportPreset, applyPreset } from '@021flow/arcreactor-core';
const element = document.querySelector('arc-reactor');
const json = JSON.stringify(exportPreset(element));
applyPreset(element, JSON.parse(json));
```

Preset version 1 replaces visual attributes after validation. It excludes file handles, token counts, limits and meter preferences. The playground imports JSON files up to 8 KiB. An invalid preset leaves the previous configuration intact.

- Set `quality` to `auto` (default), `low` or `high`. Set `fps` to 15, 30 or 60 (default). These are ceilings. The renderer can lower resolution under sustained load. Use `setPerformance('low', 30)` on a renderer instance.
- Use `transparent` on the element or `transparent: true` on creation for a transparent WebGL background. Toggling the attribute recreates the graphics context.
- The element defaults to classic, default state, normal effect and no stand. An invalid visual attribute resets to its default. An invalid count or budget clears the meter. Listen for `reactor-error` on the element. Its detail names the field or reports `usage`. Correct the attributes to recover. Invalid values passed to JavaScript methods throw synchronously.
- `readUsage(text, true)` reads the latest complete Codex snapshot or totals unique Claude Code messages. Omit the second argument for a single JSON response. The readers reject JSON larger than 4 MiB and scan only the tail of JSONL. Live reads retry after three seconds. Disconnecting clears the value.
- `setHiddenParts(parts)` replaces the list of hidden parts. Use `[]` to show them again. Destruction is idempotent. Discard the handle after destroying it. Only one custom element implementation can be registered per document.
- Offscreen, hidden and paused renderers suspend animation. Reduced motion and static mode render still frames. SVG fallback provides a simplified still image without 3D controls. Supply a meaningful accessible name or hide decorative hosts from assistive technology.

Run `npm run verify` for package installation, strict TypeScript, example bundling, Go tests and artifact checksums. See [release operations](docs/release-operations.md) for browser checks and rollback.

### Migrating from 0.9.0

Change the module URL from `/arc-reactor.js?v=0.9.0` to the pinned URL above. Keep existing tags and options. Load only one version per document. Repeated calls to `defineReactor()` keep the first registration. The following rules apply when settings overlap.

| Input | Behavior |
| --- | --- |
| Destroy or disconnect | Releases the instance. Reconnecting an element mounts from its attributes |
| Paused, hidden or outside the viewport | Suspends the loop until visible and resumed |
| Static, reduced motion or offline | Draws a still frame. Offline also dims the core |
| Removed attribute | Restores the default or clears the optional value |
| Usage without both counts and limit | Hides the reading |
| Direct method validation | Invalid counts or visual values throw before updating the setting |

```html
<arc-reactor aria-hidden="true" static></arc-reactor>
<arc-reactor role="img" aria-label="Build completed" state="success"></arc-reactor>
```

Try **Import preset** with [Cinematic](examples/cinematic.json) or [Reset](examples/reset.json). Reset restores the initial visuals and leaves the current token input and overlay switches unchanged.
