# Implementation plan for a simpler 2D game API

**First release goal** — A developer can load a Tiled room, place an animated
hero under a warm light and run the scene without writing a draw loop,
managing GPU resources or choosing shader coefficients. Aim for 30 lines of
scene setup, including error handling. Keep the code readable if it takes more.

The [architecture guide](../ARCHITECTURE.md) describes the current engine.
All new names here are proposals. The [release roadmap](roadmap.md) tracks
the existing dungeon and platform checks separately.

## Working example

Run `go run ./examples showcase` from the repository root. The
[scene setup](../examples/showcase.go) places the animated hero at the start
spawn and attaches a lantern. Move with WASD, arrows, the D-pad or left
stick. Press Space to switch between dusk and neutral
lighting. The [launcher](../examples/main.go) creates the game and handles setup
errors. See the [public API tests](../scene2d_test.go) for clip switching,
material comparisons and embedded assets.

The hall resolves `res/test.tmx` → `atlas.tsx` → `atlas.png` and contains a
spawn named `start`. The idle sheet has four 32 × 32 frames. Use these as
fixtures for the path resolution and frame inference tests.

## Design decisions to test

- Build on `Game`, `Scene`, `World` and `Renderer2D`. Existing scenes and
  constructors continue to compile. Avoid a second game loop or render queue.
- Make common choices automatic and uncommon choices explicit. Use named Go
  fields for settings, world pixels for distances and `time.Duration` for time.
  Use existing math types internally. Basic examples should only import the
  engine and Go's standard library.
- Return errors from fallible setup calls. Include the asset path, failing
  field and expected value. Keep `log.Fatal` at the program boundary.
- Give each managed object one owner for updates, drawing and disposal.
  Adding a managed sprite registers it once. A caller can still submit a
  manually owned sprite through the renderer.
- Start with full visibility under neutral lighting. Offer stylised lighting
  through editable preset values. Keep shake, flashes and post effects opt-in.

## Milestone 1 — One polished room

**Implementation complete · 19 December 2026** — Sections 1–5 are complete.
Run `go run ./examples showcase` to see the [managed hall](../examples/showcase.go)
with the animated hero. The remaining section 6 check is an independent
developer walkthrough. Give a developer unfamiliar with the API the
[showcase](../examples/showcase.go) and `go doc -all ./engine`. Ask them to move
the hero, change the lantern colour and swap the idle sheet for the run sheet.
Record which steps needed extra explanation before adding more helpers.

Build, vet, unit tests, race tests, asset checks and desktop smoke tests
passed. The [filesystem test](../scene2d_test.go) confirmed identical hall
frames from disk and embedded assets under a point light. Disabling normal
discovery changed the lit frame. Using the diffuse atlas as emission in
darkness reproduced the neutral map pixel for pixel. All three reference
PNGs reproduced byte for byte. An OpenGL test measured the flat surface
response at the centre, radius and cutoff at heights of 5 and 180 pixels.
Fixed captures distinguished dusk alone, lantern and torch lighting.

Deliver the following changes in reviewable pull requests. Start with the
example and evidence, then implement the smallest API that supports it.

### 1. Capture the baseline

See the [reference frames and profiles](../examples/baseline/README.md).

- [x] Run the [lighting](../examples/lighting.go), [animation](../examples/animation.go)
  and [map](../examples/maps.go) examples. Record screenshots at a fixed camera,
  light position and animation frame. Keep the original examples as references.
- [x] Record the manual steps in each example, including asset loading,
  animation updates, render submission and cleanup. Capture hall and crypt
  performance using the commands below on the same machine.
- [x] Add a small external-package compile test for the proposed public
  surface alongside each implementation change. Avoid tests that require
  access to private renderer fields to use the API.

**Pass when** the team can reproduce the reference frames and explain which
steps the new scene will handle.

### 2. Add a managed scene and a safe entry point

- [x] Implement `Scene2D` in `engine/scene2d.go` using the existing
  [scene lifecycle](../engine/engine.go) and [world](../engine/world.go). Include
  a camera, neutral environment, optional map and optional gameplay and HUD
  callbacks. Keep gameplay rules outside the package.
- [x] Accept a setup function returning an error. Run it on each entry after
  the game creates the graphics context. Add an internal error-returning entry
  path for managed scenes and a runner that returns setup errors after cleanup.
  Preserve existing `Enter()`, `Exit()` and `Game.Run()` behaviour for existing
  callers. Never draw a partially built scene.
- [x] On each tick, process pause and input, update the map and world, then
  resolve followers and the camera. On each draw, begin the scene, submit map,
  world and lights, then run one UI pass. Allow the pause UI to keep running
  while simulation time is frozen.
- [x] On exit or setup failure, remove managed objects, detach callbacks and
  close owned map geometry before the game unloads scene assets. Rebuild on
  re-entry. Keep persistent state in the calling game.

**Pass when** an empty scene and a map scene work without user-defined
`Update` or `Draw`. Test failed setup after loading a map, repeated entry,
pause, two updates before one draw and two draws without an update.

### 3. Load sprites and maps with sensible defaults

- [x] Add `s.Sprite(path)` using [Assets](../engine/assets.go). Infer native
  dimensions, centre the sprite and use the existing actor layer convention.
  Expose position, scale, layer and Y-sort offset. Keep transforms consistent
  with collider and camera coordinates.
- [x] Resolve Tiled atlas paths relative to the referencing TMX or TSX file
  through the configured `fs.FS`. [Assets.LoadTilemap](../engine/tileMap.go)
  accepts an explicit atlas path and reports unsupported tilesets.
- [x] Discover optional `_n.png` and `_e.png` siblings during loading.
  Missing optional files are fine. Reject corrupt images or mismatched atlas
  dimensions. Allow overrides and an explicit opt-out. Cache the result.
- [x] Apply sprite emission with the existing material API. Add tilemap
  emission only after verifying tile UVs and the map rendering path.

**Pass when** the same scene runs from disk and embedded files, a plain PNG
works alone, and adding a matching normal map changes its response to light
without editing Go code. Test missing files and malformed material pairs.

### 4. Make lighting predictable

- [x] Add colour helpers and editable `PointLight` settings in
  [light.go](../engine/light.go). Start with colour, radius, intensity and height.
  Keep `NewLight` for direct attenuation control.
- [x] Define radius as the horizontal distance where a light on a flat,
  upward-facing surface contributes 10% of its centre brightness before
  ambient light, clamping and post-processing. Verify the current shader's
  distance and normal terms together. If height prevents that curve, implement
  an explicit radius mode in the shader and match [culling](../engine/visibility.go)
  to it. Preserve the existing shader path for legacy lights.
- [x] Use [Neutral()](../engine/scene2d.go) as the default environment for each scene entry.
- [x] Ship the dusk environment plus lantern and torch presets.
  Return independent values so customising one light leaves others unchanged.
  Use simulation time for flicker. Resolve offsets after movement and detach
  lights when their target disappears.
- [x] Expose a debug count when visible light submissions exceed the current
  15-light shader limit. Keep selection stable and document the limit.

**Pass when** tests cover centre brightness, radius, different heights,
off-screen lights reaching the viewport and the light limit. Compare a fixed
frame with ambient light alone, a lantern and a flickering torch. Verify
that pausing freezes flicker.

### 5. Make animation own frame selection

- [x] Add a managed animated sprite over [sprite.go](../engine/sprite.go).
  Use named clip fields, infer rows and columns from image dimensions and
  validate frame sizes, counts and FPS. Support looping, one-shot playback,
  horizontal mirroring and explicit restart.
- [x] Share sheet data across actors. Keep playback state per instance.
  Automatically apply changed frames during fixed updates. Preserve a stable
  anchor when the hero switches from 32-pixel idle to 72-pixel attack cells.
- [x] Deliver frame events for every crossed frame in order, including loop
  wraparound. Fire completion once per one-shot play. Define callback order
  when an event removes an actor or starts another clip.

**Pass when** two actors can play the same clip independently, repeated
draws never repeat events, and a sword strike fires once on frame index 2
even when a tick crosses multiple frames.

### 6. Publish the working example

- [x] Add `go run ./examples showcase` to the [launcher](../examples/main.go)
  and [README](../README.md) and load the hall.
- [x] Add the hero idle animation, normal-mapped floor and lantern. Provide a toggle
  for neutral versus dusk lighting so the difference is easy to inspect.
- [x] Replace the sketch above with the tested example link. Document setup
  errors, resource lifetimes, defaults and how to add custom drawing.
- [ ] Ask a developer unfamiliar with the API to move the hero, change the
  light colour and swap the sheet using only the example and Go documentation.
  Record confusing steps and fix them before adding more helpers.

**Release gate** — The example runs without direct renderer calls, manual
frame copying, raw falloff coefficients or custom cleanup. Existing examples
and the dungeon still pass their checks. Compare screenshots and performance
against the baseline before migrating gameplay.

## Milestone 2 — A playable character and a crisp camera

**Implementation complete · 19 December 2026** — The showcase enables integer scaling.
[Viewport tests](../engine/presentation_test.go) cover native, smaller and simulated
high-DPI windows, zoom from 0.5× to 4× and presses in the bars. The
[desktop test](../presentation_test.go) checks HUD clipping after a resize.
The [playable showcase](../examples/showcase.go) now follows a character at 2×
zoom with a 90 ms camera half-life and pixel snapping. [Camera tests](../engine/camera2D_test.go)
check clipping bounds, smoothing and picking. [Movement tests](../engine/character_test.go)
cover diagonal speed, facing, wall sliding, idle/run transitions and simulated
gamepad input. The [desktop replay](../scene2d_test.go) walks 60 pixels in 30
ticks and checks the camera projection and animation frame. Physical high-DPI
pointer and gamepad checks remain open. The [dungeon replay](../internal/dungeon/demo_test.go) passed combat, repeated room changes and
a mid-combat save and reload. See the [profile results](../examples/baseline/README.md#milestone-2-dungeon-trial).

| Work | Implementation | Acceptance check |
| --- | --- | --- |
| Pixel art presentation | [x] Shared viewport calculation across window, renderer and pointer input. Optional integer scaling, nearest filtering and letterboxing, with fractional fit below native size. | Automated mapping and resize tests pass. Physical high-DPI pointer testing remains open. |
| Camera | [x] [Camera2D](../engine/camera2D.go) supports target tracking, smoothing and map bounds. Pixel snapping applies to the rendered translation and camera conversions. | Fixed-step tracking, small-map centering, bounds and world-to-screen round trips pass. Desktop replay confirms whole-pixel projection. |
| Character | [x] [Character](../engine/character.go) composes animated clips and a [kinematic body](../engine/movement.go). Named movement actions support keyboard and gamepad bindings. Collider size and foot offset are independent. | Diagonal speed, wall sliding, facing, idle/run transitions and simulated keyboard/gamepad directions pass. Physical gamepad check remains open. |
| Dungeon trial | [x] The player owns sword playback and Tiled torches sample the Torch preset. Room ownership, damage, AI, inventory and saves stay in the game. | Replay verified the 100-pixel reach, strike at 200 ms, completion at 400 ms, skipped frames and persistent room state. |

## Milestone 3 — Reusable visual feedback

**Complete · 19 December 2026** — Try `go run ./examples combat`.
See the [controls and replacement rules](guide.md#combat-effects) and
[GPU measurements](../examples/baseline/README.md#milestone-3-effects).

- [x] Extend [Tween, CameraShake and Sparks](../engine/effects.go) with cancellable
  fades, hit flashes, bursts and continuous emitters. Define what replaces a
  tween on the same property. Cancel work when its target leaves the scene.
- [x] Add environment transitions using ambient colour and exposure first.
  Evaluate bloom, grading and vignette individually against reference frames
  and measured GPU cost.
- [x] Add a small combat example combining an animation event, sound, sparks
  and shake. Provide controls to reduce motion and flashes. Keep hit stop
  separate from menu input and UI time.

[Tests](../engine/effects_test.go) verify pause and resume, removal, scene exit
and the 256-spark limit per batch. The [combat replay](../examples/combat_test.go)
checks impact timing and motion controls during hit stop. Grading, vignette
and bloom remain test shaders so the default presentation stays unchanged.

## Milestone 4 — Author levels and UI with less code

**Implementation complete · 19 December 2026** — Tiled effects and the shared torch prefab
are implemented. The dungeon places colourable torches in the hall and vault,
and the showcase loads a validated character manifest. See the [Tiled setup](guide.md#tiled-effects-in-scene2d), [factory and prefab tests](../engine/definitions_test.go) and [profiles](../examples/baseline/README.md#milestone-4-torch-prefab).

- [x] Extend [object factories](../engine/object_layer.go) with opt-in Tiled classes
  for lights, sprites and emitters. Report object ID, layer and property on
  validation errors. Preserve custom game factories.
- [x] Build a [reusable torch](../res/torch.json) from an animated sprite, light, embers and sound.
  Place it in two maps. Use that experience to define a small prefab format
  and optional [character manifests](../res/hero.json) with the same validation as Go setup.
- [x] Add [theme values, anchors and vertical layout](../engine/layout.go) over [UI](../engine/ui.go).
  Rebuild the pause menu with navigation, focus and pointer handling intact.

The [pause menu](../internal/dungeon/settings.go) uses anchored rows and a shared theme.
Automated checks cover row bounds, style priority, navigation and input focus.

**Manual verification remains** — Check the menu with a mouse, keyboard and physical gamepad.
Check name entry and click-away focus, selection wraparound, disabled Save,
volume buttons, confirmation and resume.

**Pass when** an artist can place and recolour a torch in Tiled without
changing Go code, and the menu remains usable with mouse, keyboard and gamepad.

## Milestone 5 — Shorten the edit and preview cycle

**Implementation complete · 19 December 2026** — Run
`go run ./starter -inspect-light` or [build the standalone archive](../README.md#standalone-starter).
The [unpacked project](../examples/baseline/README.md#milestone-5-standalone-starter)
reproduced an edited light on restart.

[Live editing](guide.md#live-asset-editing) is available with `-watch-assets`.
[Reload tests](../engine/watch_test.go) cover invalid edits, recovery, existing
instances, GPU pixel readback and cleanup. Texture sizes and dependency paths
stay fixed during a session.

- [x] Extend shader watching to textures and definitions in development
  builds. Validate replacements before swapping them in. Retain the last
  working asset on failure and release replaced GPU resources.
- [x] Build an optional [lighting inspector](guide.md#lighting-inspector) that exports reproducible Go
  settings. Start with the same controls used by the showcase.
- [x] Publish a minimal [standalone starter](../starter/README.md) containing
  its UI font, skin, art and [asset licences](../starter/ASSETS.md). Verify
  it outside this repository. Add a project generator only after the
  starter works as a copyable project.

**Pass when** a new developer can launch the starter, tune a light and
reproduce the result after a restart without depending on the dungeon files.

## Verification for every milestone

Run the existing checks and add focused tests for each new public behaviour.

```sh
go build ./...
go vet ./...
go test ./...
go test -race ./...
go run . -check-assets
```

On a desktop with graphics and audio, run the existing smoke tests and profiles.

```sh
python3 scripts/package_starter.py --render
GO_ENGINE_DEMO=1 go test -run '^(TestStarterGPU|TestInspectorGPU|TestCombatGPU|TestSpriteEffectsGPU|TestPostProcessingGPU|TestDemo|TestCharacterGPU|TestPresentationGPU|TestAssetGPU|TestDebugGPU|TestScene2DGPU|TestScene2DFilesystems|TestPointLightGPU|TestLightingPresetsGPU|TestHeroClipsGPU)$' -count=1 -timeout 45s -p 1 -v ./...
go run . -profile-hall
go run . -profile-hall -profile-zoom 2
go run . -profile-crypt
```

Record hardware, resolution, zoom, draw calls, allocations and frame times.
Compare like-for-like runs and investigate regressions before merging.
Check sprite overlap in the crypt, UI sharpness, camera edges and texture
cleanup across repeated scene changes. Use fixed simulation times for visual
comparisons. Track outstanding platform checks in the [roadmap](roadmap.md).
