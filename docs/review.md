# Codebase review

Reviewed `scene2d-api` at `25797dd` on 19 December 2026. The merge at `67db297` has the same implementation. Checkboxes track proposed work. The final section records behaviours to preserve.

`go test ./...` passed across all six packages. Temporary Go tests checked transform output, pixel conversion, tile geometry, clip coordinates and float-to-int conversions. Allocation findings use Go 1.27.0 compiler escape analysis on macOS arm64. The opt-in graphics and audio tests were skipped, so visual and audio effects below are inferred from the code.

## Follow-up

Checked items record implemented changes. The findings, line numbers and original test results below describe the reviewed revision. Unchecked items remain open, including partially addressed suggestions.

- The [rendering and lifecycle regressions](../engine/review_test.go) and [combat replay](../examples/combat_test.go) passed on macOS with the graphics tests dispatched to the main thread using a temporary Go test overlay. Linux CI now runs all six examples and the opt-in suite. The hosted runner has yet to verify that configuration.
- The first matching immediate-mode control consumes a press at its original position. Text fields keep keyboard focus by buffer address. Unsupported characters occupy one cell and display as a question mark.
- Saves sync the temporary file before replacement and tolerate unknown fields. Directory persistence after a power loss is not guaranteed.
- Tests compare flat and tilted normals at four heights. The reflected-light cap remains in place, with emission added afterwards. Changing the lighting model still needs a visual comparison.
- Source images use RGBA8 and HDR targets retain RGBA16F. Performance checkmarks indicate implementation only. No speedup is claimed.

## Confirmed correctness issues

### Rendering

- [x] **`Transform` multiplies `S * T * R`, scaling world translation** — [`engine/transform.go`](../engine/transform.go#L19-L26)
  - A local origin at world position `(100, 50)` transformed with scale `(2, 2, 1)` lands at `(200, 100)`. Non-uniform scaling after rotation can also skew the sprite. [Managed sprites](../engine/managed_sprite.go#L96-L100) already resize their quads to preserve the centre.
  - Use `translationMat.Mul4(rotationMat).Mul4(scaleMat)` and change [Y sorting](../engine/sprite.go#L62) to `s.Pos[1] + s.SortOffset`. Test raw and managed sprites, culling and sorting together.

- [x] **Translucent diffuse and emission textures lose brightness** — [`engine/texture.go`](../engine/texture.go#L68-L76), [`engine/renderer.go`](../engine/renderer.go#L268), [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L83-L90)
  - `imagePixels` converted straight RGBA `(255, 0, 0, 128)` to `(128, 0, 0, 128)`. Standard source-alpha blending then multiplies RGB by alpha again. The emission shader also multiplies the sampled glow RGB by its alpha.
  - Upload straight colour with `color.NRGBAModel.Convert` or equivalent. Include partially transparent diffuse and glow pixels in a render test. Raw `image.RGBA` bytes are premultiplied and need conversion too.

- [x] **Tilemap layer ordering, Z-clipping, and odd tile-size seams** — [`engine/tileMap.go`](../engine/tileMap.go#L388-L401), [`engine/tileMap.go`](../engine/tileMap.go#L434-L441), [`engine/tileMap.go`](../engine/tileMap.go#L459-L464), [`engine/camera2D.go`](../engine/camera2D.go#L104), [`engine/renderer.go`](../engine/renderer.go#L119)
  - `appendItems` emits `staticMesh` before `animatedMesh` per chunk with `DEPTH_TEST` disabled, so animated tiles on layer 0 draw over overlapping static tiles on higher layers.
  - Vertex `z = float32(l)` combined with `Camera2D` (`Z = -10`) and `Ortho(..., -0.1, 10.1)` clips out render layers with index `>= 11`. Layer 11 projects to normalized Z `-1.176`, outside `[-1, 1]`.
  - `halfTile := t.tileSize / 2` truncates odd `tileSize`, shrinking every tile quad by 1 px and leaving seams. Two 5 px tiles produced X spans `0–4` and `5–9`.
  - Group/emit tile geometry in painter order by layer, set tile vertex `z = 0`, and compute tile corners from `col*t.tileSize` / `row*t.tileSize` plus `t.tileSize`.

- [x] **Horizontal flipping breaks normal-map lighting** — [`engine/managed_sprite.go`](../engine/managed_sprite.go#L92-L95), [`engine/texture.go`](../engine/texture.go#L160-L165), [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L39)
  - Swapping U coordinates mirrors the normal texture without negating `N.x`, lighting mirrored sprites from the wrong side.
  - Carry the mirror sign per vertex, or split [sprite batches](../engine/renderer.go#L235-L259) by flip state if using a uniform. Negate `N.x` for mirrored sprites. Test adjacent flipped and unflipped sprites sharing a texture.

- [x] **`SetPostShader` after `BeginScene` can leave `exposure` stale** — [`engine/renderer.go`](../engine/renderer.go#L177-L178), [`engine/renderer.go`](../engine/renderer.go#L218-L225), [`engine/renderer.go`](../engine/renderer.go#L327-L328)
  - `BeginScene` only uploads `exposure` to the current `r.postShader`. Swapping post shaders afterward can leave `exposure` stale or `0.0` (black output).
  - Store `r.exposure` on `renderer` and upload it in `render()` (or inside `SetPostShader`).

### Dungeon and developer tools

- [x] **Clicking "Resume" in the pause menu leaves torch audio paused** — [`internal/dungeon/settings.go`](../internal/dungeon/settings.go#L101-L102), [`internal/dungeon/settings.go`](../internal/dungeon/settings.go#L221-L223), [`internal/dungeon/room.go`](../internal/dungeon/room.go#L149-L154)
  - `drawMenu()` calls `selectMenu(menuResume)`, which sets `s.paused = false` without calling `s.syncFire()` during drawing. Keyboard resume synchronizes fire during `Update`. Ambient fire stays silent until the next room transition or keyboard pause toggle.
  - Route all pause/resume transitions (keyboard, mouse, and cancel) through a shared `setPaused(bool)` helper that calls `s.syncFire()`.

- [x] **Door left-click hit-testing uses current cursor instead of press position** — [`internal/dungeon/objects.go`](../internal/dungeon/objects.go#L64-L68)
  - Uses `engine.Input.MousePosition()` (unclamped cursor at tick time) instead of `MousePressPosition(engine.MouseLeft)` (unlike right-click combat in [`internal/dungeon/player.go`](../internal/dungeon/player.go#L92)).
  - Use `if click, ok := engine.Input.MousePressPosition(engine.MouseLeft); ok` and convert `click` with `d.room.camera.ScreenToWorld(click)`.

- [x] **Gameplay settings failures disappear before the menu opens** — [`internal/dungeon/room.go`](../internal/dungeon/room.go#L141-L196), [`internal/dungeon/settings.go`](../internal/dungeon/settings.go#L89-L96), [`internal/dungeon/settings.go`](../internal/dungeon/settings.go#L121-L124), [`internal/dungeon/controls.go`](../internal/dungeon/controls.go#L19-L20)
  - Pressing `C` writes settings. A failed save is logged and sets `s.notice`, but only the pause menu draws the notice. Opening the menu clears it first.
  - Show a transient HUD message or retain the notice until displayed. Consider feedback for a disabled save shortcut while paused.

- [x] **Inspector edits can overwrite offsets and export the wrong ambient colour** — [`internal/lightinspect/inspector.go`](../internal/lightinspect/inspector.go#L13-L33), [`internal/lightinspect/inspector.go`](../internal/lightinspect/inspector.go#L71-L111)
  - `adjust` reapplies the inspector’s cached offset even when editing an unrelated property. Read `OffsetXY()` before editing and write only when adjusting an offset.
  - `ambient()` labels every non-Dusk colour as Neutral. The [exported snippet](../internal/lightinspect/inspector.go#L93-L111) loses custom colours. Emit the actual ambient value for custom settings. `export()` already checks the print error when setting `i.exported`.

- [x] **Character reload loses fractional movement and retains removed actors** — [`engine/watch.go`](../engine/watch.go#L20-L54), [`engine/definitions.go`](../engine/definitions.go#L56-L84), [`engine/definitions.go`](../engine/definitions.go#L136-L152), [`engine/definitions.go`](../engine/definitions.go#L249-L260)
  - The reload callback converts the sprite centre to integers and calls [Character.At](../engine/character.go#L81-L86), which clears the body's fractional travel. Normal walking already uses whole-pixel centres, but a speed-only edit still discards pending motion.
  - Preserve the remainder when updating collider dimensions and foot offset. Skip detached sprites and release their callbacks. Test two actors using one manifest, including removal of one actor before an edit.
  - Validation builds clips in a temporary scene. The character retains the clips through `c.opts`, but they bypass `s.clips`. Reuse validated clips where practical.

### Resource ownership and error handling

- [x] **Partial initialization can leave resources live after a recovered panic** — [`engine/engine.go`](../engine/engine.go#L52-L81), [`engine/window.go`](../engine/window.go#L18-L35)
  - `CreateGameFS` locks the OS thread before initialization. A failed `glfw.CreateWindow` leaves GLFW initialized. Later failures can leave the window, GL resources and thread lock active. The `glfw.Init` error branch already calls `Terminate`.
  - Unwind completed steps in reverse order on failure. Release GL resources while the context is current. An error-returning constructor could support callers that want to recover.

- [x] **Shutdown skips scene assets when there is no active scene** — [`engine/engine.go`](../engine/engine.go#L119-L125), [`engine/engine.go`](../engine/engine.go#L204-L212)
  - `exitScene` only unloads `SceneAssets` when `g.scene != nil`. A cache populated before scene entry can retain audio streams and other resources. Destroying the GL context still releases its GPU objects.
  - Ensure shutdown unloads any remaining scene cache even when no scene entered. Preserve `Exit` before unload and release resources before terminating GLFW.

- [x] **Shader registration retains replaced programs and watches** — [`engine/shader.go`](../engine/shader.go#L41), [`engine/shader.go`](../engine/shader.go#L68-L69), [`engine/shader.go`](../engine/shader.go#L101-L103), [`engine/shader.go`](../engine/shader.go#L240-L241)
  - Registering a name again leaves the previous shader in `watchedShaders` until [GPU shutdown](../engine/renderer.go#L532-L539). Each program already has [cleanup](../engine/shader.go#L77-L84). In-place reload [deletes the old program](../engine/shader.go#L148-L155).
  - Define ownership when replacing a named shader, including any active post shader. Retire obsolete watches and programs once unused. `Assets.LoadShader` registers globally, so document that unloading the cache does not unregister it.

- [x] **Shader diagnostics write into Go strings** — [program log](../engine/shader.go#L65-L71), [shader log](../engine/shader.go#L237-L244)
  - Both GL calls receive a pointer into a string. Use writable byte buffers, handle zero-length logs and construct the error string from the bytes written.

- [x] **Shader array setters trust caller-supplied counts** — [uniform setters](../engine/shader.go#L180-L206)
  - `&v[0]` panics on an empty slice. An oversized count can cause GL to read beyond the slice. Handle zero counts and validate `0 <= count <= len(v)/components` before passing a pointer.

## Test coverage and packaging

- [x] **Linux profiles three of six examples and skips most opt-in tests** — [`.github/workflows/ci.yml`](../.github/workflows/ci.yml#L39-L52)
  - The example loop runs `lighting`, `maps` and `animation`. Add `emission`, `showcase` and `combat`. The [starter script](../scripts/package_starter.py#L40-L45) enables `GO_ENGINE_DEMO=1` only for the unpacked starter. The [demo script](../scripts/package.py#L51-L57) profiles two rooms separately.
  - Run `GO_ENGINE_DEMO=1 xvfb-run -a go test -count=1 ./...` on Linux with Mesa and a working audio backend. This also covers the root and engine GPU tests. Check that the audio-dependent tests work on the runner before requiring the job.

- [x] **Extend the combat replay** — [combat test](../examples/combat_test.go#L17-L51)
  - The snapshot draws once after several synthetic updates. Assert visible flash and transition output and check that completion returns the character to idle.

- [x] **Include the font notice in the demo archive and expand asset checks** — [`scripts/package.py`](../scripts/package.py#L40-L47), [`scripts/package_starter.py`](../scripts/package_starter.py#L41-L44), [`.github/workflows/ci.yml`](../.github/workflows/ci.yml#L68-L80), [`main.go`](../main.go#L14), [`internal/dungeon/assets.go`](../internal/dungeon/assets.go#L20-L53)
  - The demo embeds the font but omits [its licence file](../starter/ProggyClean-LICENSE.txt). Copy the notice into the staged archive and check the unpacked contents. The starter already includes it.
  - `CheckAssets` loads the room maps, checks for empty files and decodes lowercase `.png` files. Add checks for spawn points, referenced textures, the torch manifest, font and audio decoding.
  - Optional packaging changes include explicit `-mod=readonly`, a starter checksum and publishing the portable starter once while still testing on all three platforms. Audit the broad embed patterns for example-only assets.

## Conditional risks and defensive checks

### Lifecycle and playback

- [x] **Calling a run method without a scene panics** — [`engine/engine.go`](../engine/engine.go#L128-L147), [`engine/snapshot.go`](../engine/snapshot.go#L19-L31)
  - [The package guide](../engine/doc.go#L22-L24) requires `SetScene` first. Without it `applyScene` can return success with a nil scene, and the first update or draw panics.
  - Return an explanatory error from `run` and `RunSnapshot` before dispatching to a missing scene. `Run` can log it as usual.

- [x] **Retained image copies can expose stale GL names** — [`engine/assets.go`](../engine/assets.go#L53-L64), [`engine/assets.go`](../engine/assets.go#L101-L104), [`engine/texture.go`](../engine/texture.go#L84-L117)
  - [Assets](../engine/assets.go#L12-L14) explicitly expire at `Unload`. Cached images are deleted directly, so copies still hold their old IDs. Blank images register cleanup but discard the entry. Standalone caches require an explicit unload.
  - If stale copies should become inert, share a cleanup entry and release it exactly once on unload or shutdown. Replace direct deletion on those paths to prevent double deletion. Save the blank image entry and reject pixel updates on released images.

- [x] **Example setup failures can bypass teardown** — [`examples/animation.go`](../examples/animation.go#L19), [`examples/lighting.go`](../examples/lighting.go#L20), [`examples/maps.go`](../examples/maps.go#L20-L24), [`examples/emission.go`](../examples/emission.go#L19-L25)
  - The examples construct scenes [before entering a run method](../examples/main.go#L36-L55). A panic or `log.Fatal` during setup skips the run method’s deferred shutdown. Move fallible setup inside managed entry or expose an explicit cleanup path for constructor errors.

- [x] **Concurrent audio callers can race and resuming ignores the new volume** — [`engine/sound.go`](../engine/sound.go#L131-L189), [`engine/sound.go`](../engine/sound.go#L236-L286)
  - Two concurrent `Loop` calls can both pass the initial check and open decoders. `s.decoder`, `outputRate`, `soundBank` and the gap between controller registration and playback need a concurrency policy. This was identified by inspection, without a reproduced race.
  - Document single-threaded control or serialize public control operations separately from the mixer lock. Beep v1.1.0 `speaker.Play` and `speaker.Clear` both acquire the speaker mutex internally. Calling either while holding `speaker.Lock()` would deadlock. Keep completion callbacks independent of any outer control lock.
  - Resuming an existing loop only clears `Paused`. Decide whether to apply the requested volume or document the retained gain. The first sound establishes the output rate and later sounds are resampled.

### Input and validation

- [x] **Empty fields collapse and backspace can corrupt prefilled UTF-8** — [`engine/input.go`](../engine/input.go#L26-L31), [`engine/fonts.go`](../engine/fonts.go#L62), [`engine/fonts.go`](../engine/fonts.go#L163-L171), [`engine/ui.go`](../engine/ui.go#L75-L101)
  - With an empty hint and value, the field has no hit area. Size it from a glyph advance and line height. The field normally renders before it can receive focus, so no first-frame character loss was demonstrated.
  - Typing is restricted to codes 32–127, including DEL. Limit printable ASCII to 32–126. If callers can supply non-ASCII strings, delete complete runes and define how unsupported glyphs count toward field width.

- [x] **Overlapping controls can accept the same click** — [`engine/ui.go`](../engine/ui.go#L17-L48), [`engine/ui.go`](../engine/ui.go#L126), [`engine/input.go`](../engine/input.go#L89-L92), [`engine/input.go`](../engine/input.go#L147-L158)
  - Buttons and regions share `clicked` and test the current pointer. Decide whether only the top control should receive a press. Clamp hover colours if the UI expects normalized components. `Checkbox` is an empty stub.
  - Focus follows the address of the string variable. Editing that string preserves focus. Moving the variable itself, for example by growing a slice of fields, can change its address.

- [x] **Validate boundary inputs where callers can supply invalid values**
  - [`engine/movement.go`](../engine/movement.go#L57-L58), [`engine/movement.go`](../engine/movement.go#L89-L98) — Reject non-finite and out-of-range displacement before converting to `int`. On the tested arm64 build NaN produced 0, positive infinity produced `MaxInt` and negative infinity produced `MinInt`. Negating `MinInt` overflows.
  - [`engine/collision.go`](../engine/collision.go#L52-L64) — [Map validation](../engine/tileMap.go#L225-L279) checks map dimensions and layer lengths. For valid maps the early bounds checks keep `c.X+c.width-1` in range. A short nonempty collision slice requires a malformed internal map.
  - [`engine/world.go`](../engine/world.go#L28-L48) — `Spawn(nil)` stores a nil entity that panics during visitation. Removing through a nil handle also panics. Repeated removal through a valid handle is safe.
  - [`engine/sprite.go`](../engine/sprite.go#L104-L145) — `Animator.Frame` needs a current animation. The low-level constructor documents positive inputs, but zero FPS or FPS above one billion can cause division by zero.
  - [`engine/fonts.go`](../engine/fonts.go#L61-L74), [`engine/fonts.go`](../engine/fonts.go#L138) — Validate positive font sizes. Drawing after unload violates the cache lifetime.
  - [`engine/engine.go`](../engine/engine.go#L56-L65), [`engine/engine.go`](../engine/engine.go#L98-L103) — Validate window dimensions before integer conversion and initialization. Negative elapsed time is a defensive case for the monotonic game loop.
  - [`engine/camera2D.go`](../engine/camera2D.go#L34-L38) — A sufficiently small positive subnormal zoom overflows `1 / c.Zoom()` to `+Inf` in `ScreenToWorld`.

- [x] **Document initialization and non-nil prerequisites**
  - [`engine/profile.go`](../engine/profile.go#L26) — Profiling assumes the built-in renderer. It shuts down the game on return, so restoring the previous culling flag is unnecessary for normal use.
  - [`engine/window.go`](../engine/window.go#L83-L85) — `WindowSize` assumes a current context.
  - [`engine/presentation.go`](../engine/presentation.go#L12-L14), [`engine/presentation.go`](../engine/presentation.go#L32-L38) — Integer scaling requires an initialized window and positive logical dimensions.
  - [`engine/visibility.go`](../engine/visibility.go#L19-L20) — `cameraBounds` panics on typed-nil `(*Camera2D)(nil)`.
  - [`engine/definitions.go`](../engine/definitions.go#L207-L222) — `Prefab.Factory` panics in `refresh()` if `p == nil` or `p.clip == nil`.

- [x] **Map and music validation**
  - [`engine/object_layer.go`](../engine/object_layer.go#L19-L36), [`engine/object_layer.go`](../engine/object_layer.go#L50), [`engine/object_layer.go`](../engine/object_layer.go#L73-L178) — Missing layers yield no entities. Factories are explicitly required to return unregistered entities. Consider reporting duplicate properties and directory paths earlier. Light colours discard alpha when converted to RGB.
  - [`engine/objects.go`](../engine/objects.go#L24-L56) — Validate scale as in `validateTilemap`. The documented model is axis-aligned. Consider rejecting rotated objects explicitly and adding an `fs.FS` variant.
  - [`engine/assets.go`](../engine/assets.go#L84-L95) — `Music` checks existence and intentionally defers decoding to playback. Directory and unsupported extension errors could be reported earlier.

- [x] **Decide how durable and strict saves should be** — [`internal/dungeon/save.go`](../internal/dungeon/save.go#L58-L77), [`internal/dungeon/save.go`](../internal/dungeon/save.go#L111-L114)
  - `writeJSON` closes a temporary file and renames it without syncing. If crash durability matters, consider syncing the file and, where supported, its parent directory after rename.
  - `json.Unmarshal` rejects trailing non-whitespace data. It accepts unknown fields, and `validateSave` checks the decoded state. Reject unknown fields only if that fits save compatibility requirements.

### Rendering and effects

- [x] **Non-zero image origins can produce incorrect samples and upload sizes** — [`engine/texture.go`](../engine/texture.go#L41-L42), [`engine/texture.go`](../engine/texture.go#L62-L78)
  - The built-in PNG path produces zero-origin images. A decoder returning a positive origin could make `Bounds().Max` exceed the packed pixel dimensions and cause GL to read past the buffer.
  - Use `Dx()` and `Dy()` for upload sizes and add `Bounds().Min` when sampling. Test the helper with an offset subimage.

- [x] **Check font atlas alignment with rendered glyphs** — [`engine/fonts.go`](../engine/fonts.go#L93-L107), [`engine/fonts.go`](../engine/fonts.go#L122-L124), [`engine/fonts.go`](../engine/fonts.go#L195-L200)
  - The first row contains only space and its UVs start below zero with repeat wrapping. The baseline uses `size/4` at 72 DPI, but the sampled cell also starts half a cell above `gy`. Quads are one pixel smaller than the full UV cell.
  - Compare spaces, ascenders, descenders and row boundaries at multiple sizes. Derive baseline and cell bounds together from font metrics before changing the shift, wrapping or quad size.

- [x] **Check low-height lighting on tilted normals** — [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L56)
  - The response divides by the flat-surface contribution. A flat normal gives 1. At one torch radius a horizontal normal facing the light gives `120/48 = 2.5` before the `0.1` distance gain. The response is bounded for fixed positive height and radius but can grow as height approaches zero.
  - Compare several heights and normal directions before adding a clamp. Preserve the [documented flat-surface falloff](../engine/light.go#L44-L46).

- [x] **Handle non-finite effect inputs and degenerate shader vectors** — [`engine/bloom.go`](../engine/bloom.go#L21-L36), [`engine/bloom.go`](../engine/bloom.go#L68), [`engine/shaders/bloom.glsl`](../engine/shaders/bloom.glsl#L15-L21), [`engine/light.go`](../engine/light.go#L116), [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L39), [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L72), [`engine/effects.go`](../engine/effects.go#L34-L36)
  - NaN can bypass nonpositive checks in bloom and point lights and propagate through shake amplitude. Validate finite ranges. A zero-duration kick replaces an existing shake.
  - Guard zero-length vectors before normalization and define a fallback for zero or negative legacy attenuation denominators. A negative denominator alone gives negative attenuation. Exact mid-grey is unavailable in a nearest-sampled 8-bit source.

- [ ] **Evaluate the HDR lighting clamp** — [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L82)
  - Per-channel saturation can shift hue and caps ambient plus diffuse before tone mapping. Emission and bloom can still exceed 1. Compare reference scenes before changing the lighting model.

- [x] **Improve GL diagnostics and remove a duplicate bind** — [`engine/renderer.go`](../engine/renderer.go#L329-L331), [`engine/renderer.go`](../engine/renderer.go#L366-L394), [`engine/shader.go`](../engine/shader.go#L180-L206), [`engine/snapshot.go`](../engine/snapshot.go#L33-L36)
  - The renderer normally restores texture unit zero. Make it explicit before the post pass and remove the second bind. Check framebuffer completeness after setup.
  - Report earlier rendering errors separately from `ReadPixels` failures. Silently draining errors could hide a broken frame.

- [x] **Additional rendering & effect edge cases**
  - [`engine/tileMap.go`](../engine/tileMap.go#L67-L77), [`engine/tileMap.go`](../engine/tileMap.go#L165), [`engine/tileMap.go`](../engine/tileMap.go#L260), [`engine/tileMap.go`](../engine/tileMap.go#L369), [`engine/tileMap.go`](../engine/tileMap.go#L384) — Layer visibility is ignored. The square atlas limit rejects tall layouts even though [atlas slicing](../engine/tileMap.go#L309-L329) computes rows separately. Large time steps can require many iterations. Include wave displacement in chunk bounds.
  - [`engine/textureAtlas.go`](../engine/textureAtlas.go#L9-L26) — The standalone `Atlas` assumes equal row and column counts. Validate its dimensions and document that constraint or support rectangular atlases.
  - [`engine/texture.go`](../engine/texture.go#L154-L171) — `NewTextureFromAtlas` does not guard `image.width == 0 || image.height == 0`.
  - [`engine/sprite.go`](../engine/sprite.go#L154-L170) — `Animation.Update` doesn't clamp negative `dt`.
  - [`engine/effects.go`](../engine/effects.go#L81-L94), [`engine/effects.go`](../engine/effects.go#L115) — `Sparks.advanceParticles` uses raw unclamped `dt` for physics while clamping inside lifetime update. `Sparks.Draw` aliases a reusable batch slice if called twice in one frame.
  - [`engine/clip.go`](../engine/clip.go#L62-L69) — A zero-sized cached image can yield zero frames. Normal PNG decoding excludes that case.
  - [`engine/material.go`](../engine/material.go#L29-L36) — `missingMaps` caches absent `_n.png`/`_e.png` until `Assets.Unload()`, preventing discovery of newly added sibling maps during live editing.

- [x] **Reusable debug batches can alias within one frame** — [`engine/debug.go`](../engine/debug.go#L27-L32), [`engine/debug.go`](../engine/debug.go#L51-L58), [`engine/debug.go`](../engine/debug.go#L67-L77)
  - `PushUI` stores slice headers. Drawing the same overlay twice can overwrite earlier geometry. Document one draw per frame or use separate storage.
  - The overlay expects a valid world and map dimensions. `Close` leaves CPU collision data intact. The 330 px panel may be too narrow for long labels. Very short outlines can emit zero-height sides.

## Performance opportunities

Only the escape-analysis results below were checked with the compiler. Measure frame time, allocations and GPU cost before choosing optimizations.

- [x] **Reuse light uniform buffers** — [`engine/renderer.go`](../engine/renderer.go#L133-L156), [`engine/renderer.go`](../engine/renderer.go#L244), [`engine/renderer.go`](../engine/renderer.go#L414-L425)
  - All three `pushLightUniforms` backing arrays escape to the heap. Consider renderer-owned storage. The compiler inlined `quad()` at the sprite batching call and neither returned slice escaped there.

- [x] **8-bit textures stored as `gl.RGBA16F`** — [`engine/texture.go`](../engine/texture.go#L54)
  - `RGBA16F` uses twice the nominal bytes per texel of `RGBA8`. Benchmark `RGBA8` for uploaded source images and retain floating-point storage for HDR targets. Actual bandwidth depends on the GPU.

- [ ] **Fast-path `*image.NRGBA`/`*image.RGBA` in `imagePixels`** — [`engine/texture.go`](../engine/texture.go#L66-L78) to avoid per-pixel interface dispatch.
- [x] **The shader iterates over 15 slots per surviving fragment** — [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L44-L45). Inactive slots skip lighting work. Benchmark passing `uniform int lightCount` from `pushLightUniforms`.
- [ ] **Bloom lazy compilation & full-res vertical pass** — [`engine/bloom.go`](../engine/bloom.go#L43-L85), [`engine/shaders/bloom.glsl`](../engine/shaders/bloom.glsl#L15-L20). Measure first-use shader compilation and consider half-res for both passes (or bilinear tap pairing).
- [x] **Tilemap animated-chunk rebuilds** — [`engine/tileMap.go`](../engine/tileMap.go#L383-L397), [`engine/tileMap.go`](../engine/tileMap.go#L420-L421). Any single animated tile advancing dirties all animated chunks, allocates/discards `indices`, and calls `gl.BufferData` instead of `gl.BufferSubData`.
- [ ] **Font & UI per-frame allocations / queries** — [`engine/fonts.go`](../engine/fonts.go#L112) (`Pow2Image` returns the existing power-of-two image during atlas creation), [`engine/fonts.go`](../engine/fonts.go#L182-L183), [`engine/ui.go`](../engine/ui.go#L35-L131) (fresh slices per widget and GLFW pointer queries per control instead of caching once in `ui.Begin()`).
- [x] **`DebugOverlay` viewport clipping & slice reuse** — [`engine/debug.go`](../engine/debug.go#L51-L58), [`engine/debug.go`](../engine/debug.go#L73-L74). Iterate only visible collision cells and reuse the `panel` slice.
- [x] **Synchronous SHA-256 reads on the render thread** — [`engine/watch.go`](../engine/watch.go#L33-L74). Consider grouping reads by path while preserving every callback. A size and timestamp filter can miss same-size edits.
- [ ] **Repeated construction in example and inspector** — [`examples/emission.go`](../examples/emission.go#L59-L66) rebuilds three sprites and a label slice every `Draw()`. [`internal/lightinspect/inspector.go`](../internal/lightinspect/inspector.go#L46-L60) rebuilds `controls()` on every `input()`/`draw()`.

## Optional API, gameplay and maintenance changes

- [x] **Support pickup-specific normal maps** — [`internal/dungeon/room.go`](../internal/dungeon/room.go#L33-L38)
  - The [current pickup](../res/test.tmx#L103) uses the figurine texture. Other art would still receive the figurine normal. Resolve a sibling map or explicit property when adding other pickups.

- [x] **Gamepad stick deadzone & missing constants** — [`engine/gamepad.go`](../engine/gamepad.go#L20-L56)
  - Uses per-axis `0.5` thresholds (misses diagonal `(0.49, 0.49)` and can chatter without hysteresis), supports only the first connected controller, and lacks exported `PadBack`/`PadGuide`/`PadLeftThumb`/`PadRightThumb` constants.

- [ ] **Dungeon design and tooling choices**
  - [`internal/dungeon/combat.go`](../internal/dungeon/combat.go#L45-L49), [`internal/dungeon/factories.go`](../internal/dungeon/factories.go#L12-L16) — Warden boss (`88×88` sprite) reuses regular guard's `48×48` collider.
  - [`internal/dungeon/combat.go`](../internal/dungeon/combat.go#L58) — The melee range is a forward semicircle. Confirm the intended arc before changing combat tests.
  - [`internal/dungeon/combat.go`](../internal/dungeon/combat.go#L73) — Guards don't collide with each other or the player, allowing stacking.
  - [`internal/dungeon/room.go`](../internal/dungeon/room.go#L111-L139) — Retry does not explicitly reset `strike`, but [player updates](../internal/dungeon/player.go#L80) clear it. Restart switches scenes and [Exit](../internal/dungeon/room.go#L93-L108) clears hit effects. Decide whether zoom and debug preferences should persist.
  - [`internal/dungeon/settings.go`](../internal/dungeon/settings.go#L179) — `s.playerName` is editable but never saved or displayed elsewhere.
  - [`internal/dungeon/session.go`](../internal/dungeon/session.go#L33-L40), [`internal/dungeon/session.go`](../internal/dungeon/session.go#L107), [`main.go`](../main.go#L21-L60) — Hall-only profiling flags are labelled as such. Consider rejecting conflicting room flags and reporting profile close errors. Session maps rely on engine GPU shutdown for final mesh cleanup.
  - [`.github/workflows/ci.yml`](../.github/workflows/ci.yml) — GitHub Actions are tag-pinned (`@v4`/`@v5`) rather than SHA-pinned.

- [ ] **Clear package globals in `shutdown()` and plan migration to `Game`** — [`engine/engine.go`](../engine/engine.go#L39-L43), [`engine/ui.go`](../engine/ui.go#L7). Clear `Renderer`, `Input`, `UI`, `ScreenW`, `ScreenH` on shutdown. Use a distinct exported type name such as `UIContext` to avoid a collision with the `UI` variable.
- [x] **Make `Escape`-to-quit configurable** — [`engine/engine.go`](../engine/engine.go#L155). An uncaptured Escape exits before scene updates.
- [x] **Export `Game.SetTitle(string)`** — [`engine/window.go`](../engine/window.go#L32), [`engine/window.go`](../engine/window.go#L50-L52).
- [ ] **Consistency & minor ergonomics**
  - [`engine/shader.go`](../engine/shader.go#L160-L220) — `UniformLoc` uses a pointer receiver while `Set*` methods use value receivers.
  - [`engine/renderer.go`](../engine/renderer.go#L11) & [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L3) — `MAX_LIGHTS = 15` is duplicated.
  - [`engine/collision.go`](../engine/collision.go#L3-L8) — `Collider.width`/`height` are unexported with no accessors.
  - [`engine/character.go`](../engine/character.go#L65-L69) — Double-copies `opts.Idle.sprite` during creation. No `Remove()` helper.
  - [`engine/scene2d.go`](../engine/scene2d.go#L81), [`engine/scene2d.go`](../engine/scene2d.go#L160-L185) — `LoadMapWithMaterial` hardcodes `scale = 1`. `Draw()` resets UI after `World.Draw()`. `Exit()` only calls `clearPlayback()` on top-level `*ManagedSprite` entries.
  - [`engine/object_layer.go`](../engine/object_layer.go#L72) vs [`engine/definitions.go`](../engine/definitions.go#L180-L186) — Document map-relative sprite paths and asset-root manifest paths. Direct map lights start at the same flicker phase.
  - [`engine/definitions.go`](../engine/definitions.go#L20) — Drops underlying JSON syntax error on trailing garbage.
  - [`engine/sound.go`](../engine/sound.go#L238-L251) — `LoadSound` panics instead of returning an error, and `soundBank` entries cannot be unloaded.
  - [`engine/profile.go`](../engine/profile.go#L25-L30) — No error-returning variant of `RunFrameProfileWithCulling`.
  - [`internal/dungeon/hud.go`](../internal/dungeon/hud.go#L31-L87), [`internal/lightinspect/inspector.go`](../internal/lightinspect/inspector.go#L144-L210) — Both panels already use `UIRect.Anchor`. Some HUD coordinates and the inspector’s 586 px height remain fixed.
  - [`internal/dungeon/factories.go`](../internal/dungeon/factories.go#L10-L52) — Guard nil `s.game`/`s.torch` consistently for headless factory tests.
  - Compare the duplicated helpers in `examples/combat.go:106-111` (`state`) vs `internal/dungeon/settings.go:147-152` (`onOff`). Movement binding setup in `examples/showcase.go:27-32` vs `starter/main.go:49-54`.

- [x] **Remove dead code and update docs**
  - [`engine/window.go`](../engine/window.go#L13-L61) — Duplicate `ContextVersionMajor` hint, obsolete window movement fields and empty conditional in `redraw()`.
  - [`engine/renderer.go`](../engine/renderer.go#L360) — Unused `frameBuffer.quad`.
  - [`engine/input.go`](../engine/input.go#L293-L421) — Unused `mouseNames` and `buttonNames`.
  - [`engine/fonts.go`](../engine/fonts.go#L142-L161) — Unused `toPNG` helper that calls `os.Exit(1)`.
  - [`engine/doc.go`](../engine/doc.go#L1-L42) — `RunE` is already covered. Consider linking to snapshots, profiling, hot reload, managed factories and the debug overlay. Clarify Escape handling and the ownership difference between standalone and cached tilemaps.

## Behaviour to preserve

- **World membership** changes after the current pass. [TestWorldChangesBetweenPasses](../engine/world_test.go#L15-L42) requires an entity removed by an earlier entity to finish that pass.
- **Text focus** captures keyboard events including Escape, as [tested](../engine/engine_test.go#L103-L146). [Keyboard-only resets](../engine/actions.go#L65-L77) preserve mouse and gamepad edges. [Window focus loss](../engine/input.go#L101-L104) clears both. Presses in letterbox bars are deliberately ignored.
- **Live editing** reads from the working directory even for embedded assets. [The reload contract](../ARCHITECTURE.md#L424-L435) restarts character clips and refreshes prefabs on their next update. An initial disk check can pick up changes from the embedded version. Seeding hashes from disk without comparing the loaded bytes could miss those edits.
- **Save and load shortcuts** are [pause-only controls](../README.md#L46-L50).
