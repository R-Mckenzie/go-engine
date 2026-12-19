# Codebase review

Findings from a read-only review of branch `scene2d-api` (`25797dd`, 19 December 2026) covering `engine/`, `engine/shaders/`, `main.go`, `internal/dungeon/`, `internal/lightinspect/`, `starter/`, `examples/`, `scripts/`, and `.github/workflows/ci.yml`.

Items are grouped by priority and area, with exact locations and concrete fixes.

---

## High priority — bugs, leaks, and safety issues

### Engine lifecycle and resource management

- [ ] **Init panic paths leak GLFW, GL, and OS thread lock** — [`engine/engine.go`](../engine/engine.go#L52-L81), [`engine/window.go`](../engine/window.go#L18-L35)
  - `CreateGameFS` locks the OS thread, creates the window, initializes OpenGL, and loads `res/ProggyClean.ttf` / `res/ui9slice.png`, panicking on failure without calling `glfw.Terminate()`, `releaseGPU()`, `assets.Unload()`, or `runtime.UnlockOSThread()`. `createWindow` also panics on `glfw.CreateWindow` failure without terminating GLFW.
  - **Fix:** Add error-returning constructors (`CreateGameFSE`, error-returning `createWindow`) with a `success := false; defer func() { if !success { ... } }()` cleanup path.

- [ ] **`SceneAssets` leaks on shutdown when `g.scene == nil`** — [`engine/engine.go`](../engine/engine.go#L119-L125), [`engine/engine.go`](../engine/engine.go#L204-L212)
  - `shutdown()` only calls `g.Assets.Unload()`. `g.SceneAssets.Unload()` only runs inside `exitScene()` when `g.scene != nil`, so resources loaded before `SetScene` or after exiting a scene leak GL textures, fonts, sounds, and open music decoders.
  - **Fix:** Always call `g.SceneAssets.Unload()` in `shutdown()` when non-nil, after `g.exitScene()`.

- [ ] **Nil-scene dereference in `Run`, `RunE`, and `RunSnapshot`** — [`engine/engine.go`](../engine/engine.go#L128-L139), [`engine/snapshot.go`](../engine/snapshot.go#L19-L31)
  - Calling these without a prior `SetScene()` leaves `g.scene == nil` and panics on `g.scene.Update` or `g.scene.Draw`.
  - **Fix:** Return an explicit error when `g.scene == nil` after `g.applyScene()`.

- [ ] **Asset-owned and blank images can return dangling/reused GL IDs after release** — [`engine/assets.go`](../engine/assets.go#L53-L64), [`engine/assets.go`](../engine/assets.go#L101-L104), [`engine/texture.go`](../engine/texture.go#L84-L117)
  - `Assets.Image` uses `decodeImage` without attaching a `gpuCleanupEntry`, so callers retaining an `Image`/`Texture` after `Assets.Unload()` can get a stale or newly reused OpenGL texture ID. Standalone `NewAssets(...)` caches are also not tracked by `trackGPUCleanup`.
  - `NewBlankImage` discards the `*gpuCleanupEntry` returned by `trackGPUCleanup`, leaving `Image.cleanup == nil`.
  - `replacePixels` binds `i.id` instead of `i.gpuID()`, failing to guard released textures.
  - **Fix:** Track `Assets`-created images and managed font atlases with `trackGPUCleanup`, store the cleanup entry in `NewBlankImage`, and use `i.gpuID()` in `replacePixels`.

- [ ] **Hot-reload bugs in `WatchAssets`, `LoadCharacter`, and `LoadPrefab`** — [`engine/watch.go`](../engine/watch.go#L20-L54), [`engine/definitions.go`](../engine/definitions.go#L56-L84), [`engine/definitions.go`](../engine/definitions.go#L136-L152), [`engine/definitions.go`](../engine/definitions.go#L249-L260)
  - `WatchAssets()` registers already-loaded images with a zero hash (`nil`), triggering spurious reloads on the first poll, and hardcodes `a.edits = os.DirFS(".")`, ignoring `a.files`.
  - `Assets.watch` appends unconditionally without deduplicating; repeated loads of the same manifest register duplicate watches.
  - `LoadCharacter` reload truncates position with `int(pos.X())`/`int(pos.Y())` (losing fractional coordinates, rounding negatives toward zero, clearing `c.Body.remainder`), resets clips and playback even when only speed/collider changed, and keeps updating removed characters. Replacement clips are also loaded into a throwaway map instead of `s.clips`.
  - `LoadPrefab` reload replaces `*p = *fresh` immediately, while instances only refresh on `Update()` (lagging while paused/in hitstop) and rebuild `v.sprite` (wiping live particles, light phase, tint/fade).
  - **Fix:** Seed initial file hashes in `WatchAssets` and respect the FS root; deduplicate watch entries; early-return when a character's sprite is detached, preserve position/remainder, and only reset clips when clip definitions change; update prefab instances via a revision counter while preserving instance state where possible.

- [ ] **Shader reload leaks & immutable Go `string` mutation** — [`engine/shader.go`](../engine/shader.go#L41), [`engine/shader.go`](../engine/shader.go#L68-L69), [`engine/shader.go`](../engine/shader.go#L101-L103), [`engine/shader.go`](../engine/shader.go#L240-L241)
  - `LoadShader` and `Assets.LoadShader` overwrite `shaderMap[name]` without removing the previous entry from `watchedShaders`, leaking the old GL program and continuing to poll it. `Assets.LoadShader` also ignores `Assets.Unload()` and polls `fs.FS`-loaded paths with `os.ReadFile`. Neither guards a `nil` `shaderMap`.
  - `gl.GetProgramInfoLog` and `gl.GetShaderInfoLog` pass `gl.Str(strings.Repeat("\x00", ...))`, mutating an immutable Go string's backing memory.
  - **Fix:** Remove replaced entries from `watchedShaders`, track shader cleanup, and use `buf := make([]byte, logLength+1)` for GL info logs (guarding `logLength <= 0`).

### Rendering, transforms, fonts, and lighting

- [ ] **`Transform` multiplies `S * T * R` instead of `T * R * S`** — [`engine/transform.go`](../engine/transform.go#L19-L26)
  - Translation is applied before scale, so scaling moves the object's world position (e.g. `Scale: {2,2,1}` at `(100,50)` renders at `(200,100)`) and non-uniform scale + rotation introduces shear. Callers already carry workarounds ([`engine/sprite.go`](../engine/sprite.go#L62), [`engine/managed_sprite.go`](../engine/managed_sprite.go#L97)).
  - **Fix:** Multiply `translationMat.Mul4(rotationMat).Mul4(scaleMat)` and remove the downstream scale-position workarounds.

- [ ] **Non-zero-origin images cause out-of-bounds reads in `gl.TexImage2D`** — [`engine/texture.go`](../engine/texture.go#L41-L42), [`engine/texture.go`](../engine/texture.go#L62-L78)
  - `decodeImage` derives `w, h` from `img.Bounds().Max` while `imagePixels` allocates `Dx() * Dy() * 4` bytes and samples `img.At(x, y)` without adding `Bounds().Min`.
  - **Fix:** Use `b := img.Bounds(); w, h := b.Dx(), b.Dy()` and sample `img.At(b.Min.X+x, b.Min.Y+y)`.

- [ ] **Premultiplied alpha uploaded into a non-premultiplied blend pipeline** — [`engine/texture.go`](../engine/texture.go#L68-L76), [`engine/renderer.go`](../engine/renderer.go#L268), [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L83-L90)
  - `color.Color.RGBA()` returns premultiplied values, while rendering uses `gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA` and multiplies emission by `glow.a` again. Translucent pixels and glow maps darken as `alpha²`.
  - **Fix:** Convert to non-premultiplied `color.NRGBA` in `imagePixels` (with fast paths for `*image.NRGBA` and `*image.RGBA`), or consistently switch blending and shaders to premultiplied alpha.

- [ ] **Tilemap layer ordering, Z-clipping, and odd tile-size seams** — [`engine/tileMap.go`](../engine/tileMap.go#L388-L401), [`engine/tileMap.go`](../engine/tileMap.go#L434-L441), [`engine/tileMap.go`](../engine/tileMap.go#L459-L464), [`engine/camera2D.go`](../engine/camera2D.go#L104), [`engine/renderer.go`](../engine/renderer.go#L119)
  - `appendItems` emits `staticMesh` before `animatedMesh` per chunk with `DEPTH_TEST` disabled, so animated tiles on layer 0 always draw over static tiles on higher layers.
  - Vertex `z = float32(l)` combined with `Camera2D` (`Z = -10`) and `Ortho(..., -0.1, 10.1)` clips out any layer index `>= 11`.
  - `halfTile := t.tileSize / 2` truncates odd `tileSize`, shrinking every tile quad by 1 px and leaving seams.
  - **Fix:** Group/emit tile geometry in painter order by layer, set tile vertex `z = 0`, and compute tile corners from `col*t.tileSize` / `row*t.tileSize` plus `t.tileSize`.

- [ ] **Horizontal flipping breaks normal-map lighting** — [`engine/managed_sprite.go`](../engine/managed_sprite.go#L92-L95), [`engine/texture.go`](../engine/texture.go#L160-L165), [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L39)
  - Swapping U coordinates mirrors the normal texture without negating `N.x`, lighting mirrored sprites from the wrong side.
  - **Fix:** Pass a flip flag into `fragmentShader.glsl` and negate `N.x` when mirrored.

- [ ] **`SetPostShader` after `BeginScene` leaves `exposure` unset** — [`engine/renderer.go`](../engine/renderer.go#L177-L178), [`engine/renderer.go`](../engine/renderer.go#L218-L225), [`engine/renderer.go`](../engine/renderer.go#L327-L328)
  - `BeginScene` only uploads `exposure` to the current `r.postShader`. Swapping post shaders afterward can leave `exposure` stale or `0.0` (black output).
  - **Fix:** Store `r.exposure` on `renderer` and upload it in `render()` (or inside `SetPostShader`).

- [ ] **Font atlas wrapping, baseline shift, wrap mode, and quad sizing bugs** — [`engine/fonts.go`](../engine/fonts.go#L93-L107), [`engine/fonts.go`](../engine/fonts.go#L122-L124), [`engine/fonts.go`](../engine/fonts.go#L195-L200)
  - Row 0 sets `glyphs[gi].y = int(gy) - int(gh)/2` (negative), producing negative `vmin` while textures default to `GL_REPEAT`.
  - `if gi%16 == 0` wraps immediately after glyph 0 (putting only `' '` on row 0).
  - `c.PointToFixed(float64(size)) >> 8` shifts a `fixed.Int26_6` value by 8 instead of 6 (`size/4` px instead of `size`).
  - Drawn glyph quads use `g.width-1` / `g.height-1` against full-cell UVs.
  - **Fix:** Use `(gi+1)%16 == 0`, compute cell heights and baselines with proper `fixed.Int26_6` (`>> 6`) metrics and non-negative `y`, set `GL_CLAMP_TO_EDGE`, and emit full `g.width` / `g.height` quads.

### Input, audio, bounds checks, and panics

- [ ] **Audio concurrency races, decoder leak, and ignored resume volume** — [`engine/sound.go`](../engine/sound.go#L131-L189), [`engine/sound.go`](../engine/sound.go#L236-L286)
  - `s.decoder` is assigned outside `speaker.Lock()`, and `Loop` releases the lock before calling `s.start`; concurrent `Loop` calls can leak decoders and active loops.
  - `s.start` unlocks before `speaker.Play(ctrl)`, leaving a window where stop/release detaches `ctrl` before queueing.
  - `ClearSounds()` calls `speaker.Clear()` before acquiring `speaker.Lock()`.
  - `Loop(volume)` resumes a paused loop without applying the new `volume`.
  - `outputRate` and `soundBank` are unguarded package-level globals.
  - **Fix:** Serialize `start`/`Loop`/`ClearSounds`/`outputRate` transitions under lock, lock before detaching/clearing in `ClearSounds()`, guard `soundBank` (or document main-thread-only use), and either apply updated volume on resume or document that it is kept.

- [ ] **Focused text input swallows `KeyEscape`, drops first-frame chars, and mishandles UTF-8** — [`engine/input.go`](../engine/input.go#L26-L31), [`engine/fonts.go`](../engine/fonts.go#L62), [`engine/fonts.go`](../engine/fonts.go#L163-L171), [`engine/ui.go`](../engine/ui.go#L75-L101)
  - `input.go` intercepts every key `< MouseLeft` except `KeyBackspace` when a text field has focus, blocking `KeyEscape` and providing no keyboard blur/submit key.
  - `isPrintable` returns `false` when `len(f.renderedSizes) == 0`, dropping characters typed before the first render; `high := rune(127)` treats ASCII DEL as printable.
  - `TextInputColors` backspaces a single byte (corrupting multi-byte UTF-8), checks `len(*buf)` in bytes for `widthInChars`, and collapses the input box to `0×0` when both value and hint are empty.
  - **Fix:** Let `KeyEscape` (and optionally `KeyEnter`/`KeyTab`) unfocus/pass through; check `char >= 32 && char <= 126` directly in `isPrintable`; use `utf8.DecodeLastRuneInString` / `utf8.RuneCountInString`; size the field from a fixed glyph advance and font line height.

- [ ] **Numeric overflow, bounds checks, and unguarded nil receivers**
  - [`engine/movement.go`](../engine/movement.go#L57-L58), [`engine/movement.go`](../engine/movement.go#L89-L98): `NaN`/`±Inf`/huge `delta` converts to `math.MinInt`, overflowing `-step` in `sweep` and corrupting body bounds.
  - [`engine/collision.go`](../engine/collision.go#L52-L64): Checks `len(t.collision) == 0` instead of `len(t.collision) < t.width*t.height`; `w-c.width` and `c.X+c.width-1` can overflow for extreme values.
  - [`engine/profile.go`](../engine/profile.go#L26): Unchecked `Renderer.(*renderer)` type assertion, and `disableCulling` is not restored with `defer`.
  - [`engine/window.go`](../engine/window.go#L83-L85): `WindowSize()` dereferences `glfw.GetCurrentContext()` without checking nil.
  - [`engine/world.go`](../engine/world.go#L28-L48): `World.Spawn(nil)` and `(*EntityHandle)(nil).Remove()` panic.
  - [`engine/debug.go`](../engine/debug.go#L51-L59): Panics on `world == nil` or `tiles.width <= 0` with non-empty collision slice.
  - [`engine/presentation.go`](../engine/presentation.go#L12-L14), [`engine/presentation.go`](../engine/presentation.go#L32-L38): `SetIntegerScaling` panics if `g.window == nil`; `fitDisplay` divides by `ScreenW`/`ScreenH` without checking `<= 0`.
  - [`engine/sprite.go`](../engine/sprite.go#L104-L145): `Animator.Frame()` dereferences nil `a.Current`; `NewAnimation` does not validate `fps` or sheet dimensions.
  - [`engine/visibility.go`](../engine/visibility.go#L19-L20): `cameraBounds` panics on typed-nil `(*Camera2D)(nil)`.
  - [`engine/definitions.go`](../engine/definitions.go#L207-L222): `Prefab.Factory` panics in `refresh()` if `p == nil` or `p.clip == nil`.
  - [`engine/fonts.go`](../engine/fonts.go#L61-L74), [`engine/fonts.go`](../engine/fonts.go#L138): `genNewFontSize` does not validate `size > 0`, and `renderItem` panics on `f.atlas == nil` after `Assets.Unload()`.

### Dungeon demo and CI

- [ ] **Clicking "Resume" in the pause menu leaves torch audio paused** — [`internal/dungeon/settings.go`](../internal/dungeon/settings.go#L101-L102), [`internal/dungeon/settings.go`](../internal/dungeon/settings.go#L221-L223), [`internal/dungeon/room.go`](../internal/dungeon/room.go#L149-L154)
  - `drawMenu()` calls `selectMenu(menuResume)`, which sets `s.paused = false` without calling `s.syncFire()` (unlike the `Tab` path in `room.go`). Ambient fire stays silent until the next room transition or keyboard pause toggle.
  - **Fix:** Route all pause/resume transitions (keyboard, mouse, and cancel) through a shared `setPaused(bool)` helper that calls `s.syncFire()`.

- [ ] **Door left-click hit-testing uses current cursor instead of press position** — [`internal/dungeon/objects.go`](../internal/dungeon/objects.go#L64-L68)
  - Uses `engine.Input.MousePosition()` (unclamped cursor at tick time) instead of `MousePressPosition(engine.MouseLeft)` (unlike right-click combat in [`internal/dungeon/player.go`](../internal/dungeon/player.go#L92)).
  - **Fix:** Use `if click, ok := engine.Input.MousePressPosition(engine.MouseLeft); ok` and convert `click` with `d.room.camera.ScreenToWorld(click)`.

- [ ] **Hardcoded figurine normal map applied to every pickup** — [`internal/dungeon/room.go`](../internal/dungeon/room.go#L33-L38)
  - Ignores the pickup's own `texture` property ([`internal/dungeon/factories.go`](../internal/dungeon/factories.go#L45)) and always assigns `res/figurine_n.png`.
  - **Fix:** Derive the normal map path from each pickup's texture (or use `engine.Assets` sibling discovery / an explicit Tiled property).

- [ ] **CI skips 3 of 6 examples and never runs `GO_ENGINE_DEMO=1` tests** — [`.github/workflows/ci.yml`](../.github/workflows/ci.yml#L39-L52)
  - The Linux render loop runs only `lighting`, `maps`, and `animation`, omitting `emission`, `showcase`, and `combat`.
  - `TestDemo`, `TestInspectorGPU`, and `TestCombatGPU` never execute in CI (only `TestStarterGPU` runs via `scripts/package_starter.py --render`).
  - **Fix:** Add `emission`, `showcase`, and `combat` to the render loop, and add a Linux step running `GO_ENGINE_DEMO=1 xvfb-run -a go test -count=1 ./internal/dungeon ./internal/lightinspect ./examples`.

---

## Medium priority — correctness, edge cases, and tooling

### Lighting, shaders, and effects

- [ ] **Point-light normal response spikes at low `Height`** — [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L56)
  - `dot(N, lightDir) / lightDir.z` is unbounded when `Height < Radius` (e.g. default `Torch` has `Height=48, Radius=120`, yielding `response = 2.5` at 1 radius).
  - **Fix:** Clamp `response` or normalize against a minimum elevation angle.

- [ ] **`NaN` / `Inf` propagation paths into HDR framebuffer** — [`engine/bloom.go`](../engine/bloom.go#L21-L36), [`engine/bloom.go`](../engine/bloom.go#L68), [`engine/shaders/bloom.glsl`](../engine/shaders/bloom.glsl#L15-L21), [`engine/light.go`](../engine/light.go#L116), [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L39), [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L72), [`engine/effects.go`](../engine/effects.go#L34-L36)
  - `NaN` bypasses `<= 0` and `min(...)` checks in `SetBloom`, `PointLight`, and `CameraShake.Kick`. Zero-length normal texels `(0.5, 0.5, 0.5)` and zero/negative legacy light falloff denominators produce `NaN`/`Inf` in `fragmentShader.glsl`. Also `Kick(x, 0)` cancels an active shake.
  - **Fix:** Use negated positive range checks (`if !(x > 0 && x <= math.MaxFloat32)`), guard normal length before `normalize`, and clamp the legacy attenuation denominator to `max(..., 1e-4)`.

- [ ] **Per-channel clamping shifts hues and caps HDR lighting** — [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L82)
  - `min(vec3(1.0), ambient + diffuse)` shifts hues on saturated bright lights and prevents the `exp(-frag.rgb * exposure)` tone mapper in `postprocessFragment.glsl` from seeing HDR light accumulation (only emission exceeds `1.0`).
  - **Fix:** Scale uniformly by `max(1.0, max(c.r, max(c.g, c.b)))` for LDR, or remove the clamp and let tone mapping handle HDR lighting.

- [ ] **Renderer state & FBO checks** — [`engine/renderer.go`](../engine/renderer.go#L329-L331), [`engine/renderer.go`](../engine/renderer.go#L366-L394), [`engine/shader.go`](../engine/shader.go#L180-L206), [`engine/snapshot.go`](../engine/snapshot.go#L33-L36)
  - Explicitly call `gl.ActiveTexture(gl.TEXTURE0)` before binding `r.postFB.tex.image` (and remove the duplicate bind on line 331).
  - Check `gl.CheckFramebufferStatus(gl.FRAMEBUFFER) == gl.FRAMEBUFFER_COMPLETE` in `newFrameBuffer`.
  - Validate slice length against count and component width in `SetFloatArray` / `SetVec*Array`.
  - Drain pre-existing GL errors before `gl.ReadPixels` in `RunSnapshot`.

- [ ] **Additional rendering & effect edge cases**
  - [`engine/tileMap.go`](../engine/tileMap.go#L67-L77), [`engine/tileMap.go`](../engine/tileMap.go#L165), [`engine/tileMap.go`](../engine/tileMap.go#L260), [`engine/tileMap.go`](../engine/tileMap.go#L369), [`engine/tileMap.go`](../engine/tileMap.go#L384): `loadTilemap` ignores `l.Visible`; `validateTilemap` rejects tall rectangular atlases (`TileCount > Columns*Columns`); `Update` loops one frame per iteration (can stall on huge `dt` with tiny frame times); `Update`/`appendItems` lack nil guards; wave offsets aren't included in chunk culling AABBs.
  - [`engine/textureAtlas.go`](../engine/textureAtlas.go#L9-L26): `NewAtlas` doesn't validate positive dimensions, leaves `tileSize` unused, and divides `row` by `a.atlasWidth` (breaks non-square atlases).
  - [`engine/texture.go`](../engine/texture.go#L154-L171): `NewTextureFromAtlas` does not guard `image.width == 0 || image.height == 0`.
  - [`engine/sprite.go`](../engine/sprite.go#L154-L170): `Animation.Update` doesn't clamp negative `dt`.
  - [`engine/effects.go`](../engine/effects.go#L81-L94), [`engine/effects.go`](../engine/effects.go#L115): `Sparks.advanceParticles` uses raw unclamped `dt` for physics while clamping inside lifetime update; `Sparks.Draw` aliases a reusable batch slice if called twice in one frame.
  - [`engine/camera2D.go`](../engine/camera2D.go#L34-L38): Positive subnormal zoom overflows `1 / c.Zoom()` to `+Inf` in `ScreenToWorld`.
  - [`engine/clip.go`](../engine/clip.go#L62-L69): Zero-sized image allows `clip.Frames == 0`, panicking in `Frame()`.
  - [`engine/material.go`](../engine/material.go#L29-L36): `missingMaps` caches absent `_n.png`/`_e.png` until `Assets.Unload()`, preventing discovery of newly added sibling maps during live editing.

### Input, UI, world, and asset validation

- [ ] **Gamepad edges misrouted into `a.mouse`** — [`engine/actions.go`](../engine/actions.go#L12), [`engine/actions.go`](../engine/actions.go#L57-L60), [`engine/actions.go`](../engine/actions.go#L70-L77)
  - Because `PadA..KeyLast > MouseLeft`, gamepad press/release edges are stored in `a.mouse`, so `resetActions(true)` leaves them uncleared.
  - **Fix:** Add a separate `gamepad actionEdges` field and branch `key >= PadA` separately.

- [ ] **Gamepad stick deadzone & missing constants** — [`engine/gamepad.go`](../engine/gamepad.go#L20-L56)
  - Uses per-axis `0.5` thresholds (misses diagonal `(0.49, 0.49)` and can chatter without hysteresis), supports only the first connected controller, and lacks exported `PadBack`/`PadGuide`/`PadLeftThumb`/`PadRightThumb` constants.

- [ ] **Removed entities still run in the same `World.visit` pass** — [`engine/world.go`](../engine/world.go#L60-L69)
  - `ManagedSprite` and `ManagedLight` manually guard `handle.world`, whereas arbitrary `Entity` implementations still receive `Update`/`Draw` after another entity removes them in the same pass.
  - **Fix:** Skip `if h.world == nil { continue }` inside `visit()`.

- [ ] **UI controls: click-through, hover clamping, and letterbox unfocus** — [`engine/ui.go`](../engine/ui.go#L17-L48), [`engine/ui.go`](../engine/ui.go#L126), [`engine/input.go`](../engine/input.go#L89-L92), [`engine/input.go`](../engine/input.go#L147-L158)
  - `Button` hardcodes font size `32` and black text, adjusts hover RGB by `±0.3` without clamping to `[0, 1]`, and duplicates `y -= 2` in both branches. Overlapping controls all fire `clicked`. `Checkbox` is an empty stub.
  - Clicking in letterbox bars returns early before `focusAt`, leaving focused text fields stuck capturing keyboard input.
  - Pointer-identity focus (`*string`) silently breaks if a buffer's backing slice reallocates.

- [ ] **Validation gaps in Tiled loading, music, and engine startup**
  - [`engine/object_layer.go`](../engine/object_layer.go#L19-L36), [`engine/object_layer.go`](../engine/object_layer.go#L50), [`engine/object_layer.go`](../engine/object_layer.go#L73-L178): Missing layer names silently return `0, nil`; `SpawnLayer` can double-spawn an already-registered `*ManagedSprite`; duplicate properties overwrite silently; `file == "."` passes validation; `objectColour` hardcodes `"color"` in error messages and silently drops alpha on light colors.
  - [`engine/objects.go`](../engine/objects.go#L24-L56): `LoadMapObjects` omits `scale` validation, ignores `o.Rotation`, and lacks an `fs.FS` variant.
  - [`engine/assets.go`](../engine/assets.go#L84-L95): `Assets.Music` doesn't check `!info.IsDir()` or supported audio extensions (`.mp3`, `.wav`) until playback.
  - [`engine/engine.go`](../engine/engine.go#L56-L65), [`engine/engine.go`](../engine/engine.go#L98-L103): `CreateGameFS` doesn't validate finite positive `width`/`height`; `steps()` doesn't clamp negative `elapsed`.
  - [`engine/sound.go`](../engine/sound.go#L39-L66), [`engine/sound.go`](../engine/sound.go#L150-L156): Exported `Voice` is passed by value (cannot be mutated during playback), and `speaker.Init` locks the global mixer rate to whichever sound plays first.

- [ ] **`DebugOverlay` clipping, slice aliasing, and closed-map hazard** — [`engine/debug.go`](../engine/debug.go#L27-L32), [`engine/debug.go`](../engine/debug.go#L51-L58), [`engine/debug.go`](../engine/debug.go#L67-L77)
  - Hardcoded `330 px` panel width clips long stats strings; reusable slices pushed to `Renderer.PushUI` alias if `Draw()` runs twice in a frame; ignores `tiles.closed`; emits degenerate zero-size quads when `w == 2*line` or `h == 2*line`.

### Dungeon, inspector, examples, and packaging

- [ ] **Settings save error invisible during play & dead `F5`/`F9` outside pause menu** — [`internal/dungeon/room.go`](../internal/dungeon/room.go#L141-L196), [`internal/dungeon/settings.go`](../internal/dungeon/settings.go#L89-L96), [`internal/dungeon/settings.go`](../internal/dungeon/settings.go#L121-L124), [`internal/dungeon/controls.go`](../internal/dungeon/controls.go#L19-L20)
  - Pressing `C` calls `adjustSetting(menuEdges, 1)`, writing `settings.json` and storing any failure in `s.notice`, which is only rendered inside the pause menu.
  - `save` (`F5`) and `load` (`F9`) are only checked inside `updateMenu()`, and pressing `F5` when `!s.canSave()` gives no feedback.

- [ ] **Light inspector offset drift, ambient loss, and unexported return type** — [`internal/lightinspect/inspector.go`](../internal/lightinspect/inspector.go#L13-L33), [`internal/lightinspect/inspector.go`](../internal/lightinspect/inspector.go#L71-L111)
  - `Open` returns unexported `*lightInspector`.
  - `adjust()` unconditionally calls `i.lamp.Offset(i.x, i.y)` using coordinates snapshotted at `Open()`, overwriting external changes.
  - `ambient()` maps any value other than `engine.Dusk().Ambient` to `"Neutral"`, silently losing custom ambient colors.
  - `export()` ignores `fmt.Print` errors; `input()` omits numpad `+/-` and uses a `switch` that drops simultaneous key presses.

- [ ] **Save durability and strict decoding** — [`internal/dungeon/save.go`](../internal/dungeon/save.go#L58-L77), [`internal/dungeon/save.go`](../internal/dungeon/save.go#L111-L114)
  - `writeJSON` renames without calling `f.Sync()` first; `load` uses `json.Unmarshal` instead of `DisallowUnknownFields()` plus trailing-data check.

- [ ] **Packaging, font license, and unused embedded assets** — [`scripts/package.py`](../scripts/package.py#L40-L47), [`scripts/package_starter.py`](../scripts/package_starter.py#L41-L44), [`.github/workflows/ci.yml`](../.github/workflows/ci.yml#L68-L80), [`main.go`](../main.go#L14), [`internal/dungeon/assets.go`](../internal/dungeon/assets.go#L20-L53)
  - `scripts/package.py` omits `ProggyClean-LICENSE.txt` and `-mod=readonly`.
  - `scripts/package_starter.py` omits a `.sha256` checksum, and CI rebuilds/uploads the identical platform-independent `lantern-garden.zip` on all 3 matrix OSes.
  - `main.go` embeds unused files (`res/atlascobble_n.png`, `res/man.png`, `res/hero.json`).
  - `CheckAssets` uses case-sensitive `.png` matching and doesn't verify `Start` spawns, object texture paths, `res/torch.json`, audio decoding, or font loading.

- [ ] **Examples exit without window/GL teardown** — [`examples/animation.go`](../examples/animation.go#L19), [`examples/lighting.go`](../examples/lighting.go#L20), [`examples/maps.go`](../examples/maps.go#L20-L24), [`examples/emission.go`](../examples/emission.go#L19-L25)
  - Mixes `panic` and `log.Fatal` after `engine.CreateGame`, bypassing `shutdown()`. Return errors from scene constructors to `examples/main.go`.

- [ ] **Dungeon minor bugs & hygiene**
  - [`internal/dungeon/combat.go`](../internal/dungeon/combat.go#L45-L49), [`internal/dungeon/factories.go`](../internal/dungeon/factories.go#L12-L16): Warden boss (`88×88` sprite) reuses regular guard's `48×48` collider.
  - [`internal/dungeon/combat.go`](../internal/dungeon/combat.go#L58): `delta.Dot(p.attackDirection()) <= 0` gives swings a full 180° semicircle (verify if intentional; existing tests assume this geometry).
  - [`internal/dungeon/combat.go`](../internal/dungeon/combat.go#L73): Guards don't collide with each other or the player, allowing stacking.
  - [`internal/dungeon/room.go`](../internal/dungeon/room.go#L111-L139): `retry()` omits `s.player.strike = false`; `restart()` doesn't reset `s.player.effects`, camera zoom, or `showDebug`.
  - [`internal/dungeon/settings.go`](../internal/dungeon/settings.go#L179): `s.playerName` is editable but never saved or displayed elsewhere.
  - [`internal/dungeon/session.go`](../internal/dungeon/session.go#L33-L40), [`internal/dungeon/session.go`](../internal/dungeon/session.go#L107), [`main.go`](../main.go#L21-L60): `tileMap.Close()` is never called on session teardown; `-profile-zoom`/`-profile-unculled` are ignored without `-profile-hall`; `-profile-hall` silently overrides `-profile-crypt`; profile `f.Close()` errors are ignored; `dungeon.Run` panics instead of returning an error.
  - [`.github/workflows/ci.yml`](../.github/workflows/ci.yml): GitHub Actions are tag-pinned (`@v4`/`@v5`) rather than SHA-pinned.

---

## Performance and maintainability

### Allocations and GPU cost

- [ ] **Per-sprite and per-frame allocations in `renderer.go`** — [`engine/renderer.go`](../engine/renderer.go#L133-L156), [`engine/renderer.go`](../engine/renderer.go#L244), [`engine/renderer.go`](../engine/renderer.go#L414-L425)
  - `quad()` allocates two slices per sprite every frame; `pushLightUniforms` allocates three slices every frame. Replace with stack arrays or inline writes into `r.batchVertices` / `r.batchIndices`.
- [ ] **8-bit textures stored as `gl.RGBA16F`** — [`engine/texture.go`](../engine/texture.go#L54)
  - Doubles VRAM and bandwidth vs `gl.RGBA8` for every diffuse, normal, and emission image; only `postFB.tex` and bloom targets need `RGBA16F`.
- [ ] **Fast-path `*image.NRGBA`/`*image.RGBA` in `imagePixels`** — [`engine/texture.go`](../engine/texture.go#L66-L78) to avoid per-pixel interface dispatch.
- [ ] **Always loops all 15 light slots per pixel** — [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L44-L45). Pass `uniform int lightCount` from `pushLightUniforms`.
- [ ] **Bloom lazy compilation & full-res vertical pass** — [`engine/bloom.go`](../engine/bloom.go#L43-L85), [`engine/shaders/bloom.glsl`](../engine/shaders/bloom.glsl#L15-L20). Precompile shader to avoid first-frame hitch and consider half-res for both passes (or bilinear tap pairing).
- [ ] **Tilemap animated-chunk rebuilds** — [`engine/tileMap.go`](../engine/tileMap.go#L383-L397), [`engine/tileMap.go`](../engine/tileMap.go#L420-L421). Any single animated tile advancing dirties all animated chunks, allocates/discards `indices`, and calls `gl.BufferData` instead of `gl.BufferSubData`.
- [ ] **Font & UI per-frame allocations / queries** — [`engine/fonts.go`](../engine/fonts.go#L112) (redundant `gltext.Pow2Image`), [`engine/fonts.go`](../engine/fonts.go#L182-L183), [`engine/ui.go`](../engine/ui.go#L35-L131) (fresh slices per widget and GLFW pointer queries per control instead of caching once in `ui.Begin()`).
- [ ] **`DebugOverlay` viewport clipping & slice reuse** — [`engine/debug.go`](../engine/debug.go#L51-L58), [`engine/debug.go`](../engine/debug.go#L73-L74). Iterate only visible collision cells and reuse the `panel` slice.
- [ ] **Synchronous SHA-256 reads on the render thread** — [`engine/watch.go`](../engine/watch.go#L33-L74). Check `fs.Stat` modtime/size before reading and hashing every watched asset every 500 ms.
- [ ] **Per-frame allocations in example & inspector** — [`examples/emission.go`](../examples/emission.go#L59-L66) rebuilds three sprites and a label slice every `Draw()`; [`internal/lightinspect/inspector.go`](../internal/lightinspect/inspector.go#L46-L60) rebuilds `controls()` on every `input()`/`draw()`.

### API polish, globals, duplication, and dead code

- [ ] **Clear package globals in `shutdown()` and plan migration to `Game`** — [`engine/engine.go`](../engine/engine.go#L39-L43), [`engine/ui.go`](../engine/ui.go#L7). Clear `Renderer`, `Input`, `UI`, `ScreenW`, `ScreenH` on shutdown; export the `UI` type.
- [ ] **Make `Escape`-to-quit configurable** — [`engine/engine.go`](../engine/engine.go#L155). Currently quits unconditionally before scenes can intercept it.
- [ ] **Export `Game.SetTitle(string)`** — [`engine/window.go`](../engine/window.go#L32), [`engine/window.go`](../engine/window.go#L50-L52).
- [ ] **Consistency & minor ergonomics**
  - [`engine/shader.go`](../engine/shader.go#L160-L220): `UniformLoc` uses a pointer receiver while `Set*` methods use value receivers.
  - [`engine/renderer.go`](../engine/renderer.go#L11) & [`engine/shaders/fragmentShader.glsl`](../engine/shaders/fragmentShader.glsl#L3): `MAX_LIGHTS = 15` is duplicated.
  - [`engine/collision.go`](../engine/collision.go#L3-L8): `Collider.width`/`height` are unexported with no accessors.
  - [`engine/character.go`](../engine/character.go#L65-L69): Double-copies `opts.Idle.sprite` during creation; no `Remove()` helper.
  - [`engine/scene2d.go`](../engine/scene2d.go#L81), [`engine/scene2d.go`](../engine/scene2d.go#L160-L185): `LoadMapWithMaterial` hardcodes `scale = 1`; `Draw()` resets UI after `World.Draw()`; `Exit()` only calls `clearPlayback()` on top-level `*ManagedSprite` entries.
  - [`engine/object_layer.go`](../engine/object_layer.go#L72) vs [`engine/definitions.go`](../engine/definitions.go#L180-L186): Inconsistent path roots (map-dir-relative vs `a.files`-relative); `mapLight.elapsed` starts at `0` (lockstep flicker).
  - [`engine/definitions.go`](../engine/definitions.go#L20): Drops underlying JSON syntax error on trailing garbage.
  - [`engine/sound.go`](../engine/sound.go#L238-L251): `LoadSound` panics instead of returning an error, and `soundBank` entries cannot be unloaded.
  - [`engine/profile.go`](../engine/profile.go#L25-L30): No error-returning variant of `RunFrameProfileWithCulling`.
  - [`internal/dungeon/hud.go`](../internal/dungeon/hud.go#L31-L87), [`internal/lightinspect/inspector.go`](../internal/lightinspect/inspector.go#L144-L210): Hardcoded `960×640` / `586 px` coordinates instead of `engine.UIRect.Anchor(...)`.
  - [`internal/dungeon/factories.go`](../internal/dungeon/factories.go#L10-L52): Guard nil `s.game`/`s.torch` consistently for headless factory tests.
  - Duplication: `examples/combat.go:106-111` (`state`) vs `internal/dungeon/settings.go:147-152` (`onOff`); movement binding setup in `examples/showcase.go:27-32` vs `starter/main.go:49-54`.
  - Test gap: [`examples/combat_test.go`](../examples/combat_test.go#L17-L38) runs all assertions inside the first `Update` with synthetic `dt`s and doesn't verify `Draw()` after `Flash`/`TransitionTo` or `OnComplete` returning to `idle`.
- [ ] **Remove dead code and update docs**
  - [`engine/window.go`](../engine/window.go#L13-L61): Duplicate `ContextVersionMajor` hint, unused `windowMoved`/`moveDir`, commented-out `redraw()` code.
  - [`engine/renderer.go`](../engine/renderer.go#L360): Unused `frameBuffer.quad`.
  - [`engine/input.go`](../engine/input.go#L293-L421): Unused `mouseNames` and `buttonNames`.
  - [`engine/fonts.go`](../engine/fonts.go#L142-L161): Unused `toPNG` helper that calls `os.Exit(1)`.
  - [`engine/doc.go`](../engine/doc.go#L1-L42): Out of date with `RunE`, `RunSnapshot`, `RunFrameProfile`, `WatchAssets`, `WatchShaders`, `SpawnLayer`, `LoadCharacter`, `LoadPrefab`, `DebugOverlay`, Escape-to-quit, and tilemap ownership differences.
