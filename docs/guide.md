# Engine guide

Run the [examples](../README.md#engine-api-and-examples) from the repository
root. For a walkthrough of the loop and resource ownership, see
[how the engine works](../ARCHITECTURE.md).

- [Scene setup](#scene-setup) · [Scene timing](#scene-timing) · [Asset lifetimes](#asset-lifetimes)
- [Input actions](#input-actions) · [Movement and camera tracking](#movement-and-camera-tracking) · [Movement and triggers](#movement-and-triggers) · [Managed animation](#managed-animation) · [Tiled gameplay objects](#tiled-gameplay-objects)
- [Pixel art and pointer input](#pixel-art-and-pointer-input) · [Camera and debugging](#camera-and-debugging) · [Sprite drawing order](#sprite-drawing-order) · [Camera culling](#camera-culling)
- [Lighting and live shader editing](#lighting-and-live-shader-editing) · [Lighting inspector](#lighting-inspector) · [Live asset editing](#live-asset-editing) · [Text](#text)
- [Combat effects](#combat-effects) · [Pause menu layout](#pause-menu-layout) · [Audio](#audio)

## Scene setup
Start with the [shared launcher](../examples/main.go). It creates the game
before loading graphics and passes the selected scene to `Game.SetScene`.
For a managed scene, pass a setup function to `engine.NewScene2D`.
It runs on each entry. `LoadMap` resolves the atlas and the scene closes the
map on exit. `Game.RunE` returns setup errors after cleanup. Use `OnInput`
for pause controls and `OnHUD` for UI that stays active while paused.

`s.Sprite("res/man.png")` registers a centred, native-size sprite on layer 10.
Use `At(x, y)` to place it in world pixels. Changing `Scale` preserves its
centre. Set `Layer` and `SortOffset` to control draw order. Call `Remove()`
to stop drawing it early. The scene owns its textures until exit.

`Sprite` and `LoadMap` look beside the sprite or resolved atlas for
`_n.png` normals and `_e.png` emission at unit strength. Missing siblings
are optional. Corrupt files and dimension mismatches fail setup. Use
`SpriteWithMaterial` or `LoadMapWithMaterial` with
`engine.MaterialOptions{NoDiscovery: true}` to disable lookup. Set
`Normal` or `Emission` to require a specific file relative to the asset root.
Discovery results are cached until the scene assets unload.

For custom world drawing, register an entity with `s.World.Spawn(entity)`.
Its `Draw()` can submit a manually owned sprite with `engine.Renderer.PushItem`.
The scene already starts the render pass and submits managed sprites.
Use `s.OnHUD` for screen-space labels inside the existing UI pass.

See the [reference frames and profiles](../examples/baseline/README.md) for
reproducible snapshots.

For a manual scene, advance simulation in `Update(dt)` and start each
`Draw()` with `Renderer.BeginScene`. Submit the map, sprites and lights
again every draw. The renderer clears the previous submissions when
the next scene draw begins.

Read the [package overview](../engine/doc.go) or use Go to inspect the API.

```sh
go doc ./engine
go doc ./engine.Assets.LoadTilemap
go doc ./engine.NewLight
go doc ./engine.Clip
go doc ./engine.ManagedSprite
go doc ./engine.NewAnimation
go doc -all ./engine
```

The Linux CI job generates a plain-text reference in the `engine-api`
workflow artifact.

## Scene timing

Implement `Update(dt time.Duration)` and `Draw()` on each scene. The game
runs fixed updates at 60 Hz and requests vsync. A frame can contain zero
or several updates. After a stall the loop accepts at most 250 ms of elapsed
time to limit catch-up work.

- Read gameplay input in `Update`. Call `animator.Update(dt)` and
  `tileMap.Update(dt)` there to advance active animations.
- Start each `Draw` with `engine.Renderer.BeginScene`, then submit world
  geometry, lights and UI. UI input is consumed once per frame.
- Create persistent sprites, textures and maps during setup. The engine
  releases shared assets when the game exits. Call `tileMap.Close()` when a
  map is no longer needed to release its chunk buffers. A map loaded directly
  with `engine.LoadTilemap` also owns and releases its atlas images; maps loaded
  through `Game.Assets` leave those images in the asset cache.

Scenes can implement optional `Enter()` and `Exit()` hooks. The initial
scene enters before polling input. During play, `SetScene` queues a change
until the current update or rendered frame finishes. The last request wins.
The old scene exits, transient input clears and the new scene enters.
The active scene also exits before GPU shutdown.

Use a zero-value `engine.World` to group entities with `Update(time.Duration)`
and `Draw()` methods. Call `world.Spawn(entity)` and keep the returned handle
for `handle.Remove()`. Both passes visit entities in spawn order. Changes
become visible after the current pass, so a pickup removed during an update
disappears before the next draw. Keep the world at a stable address once
you spawn entities.

## Asset lifetimes

Use `game.Assets` for shared files and `game.SceneAssets` for room files.
Each cache offers `Image`, `Texture`, `Font`, `Music`, `Track` and `Sound` methods returning
the asset and an error. Paths are relative to the filesystem root.
Within a cache, an image and a texture loaded from the same path share
one GPU allocation. The two caches own independent copies.

Load room assets in `Enter`. Drop references in `Exit`. After that hook,
the engine stops room sounds, deletes room textures and font atlases,
and clears the room cache. Shared assets last until game shutdown.
Call these APIs on the game thread. Use `Len()` to inspect cached file counts.

`CreateGame` uses the working directory. Pass an `fs.FS` to `CreateGameFS`
for the UI and both caches, or use `NewAssets(files)` for a standalone cache
and call its `Unload()` before the graphics context closes. The demo uses
`game.Assets.LoadTilemap` and `game.Assets.LoadShader` to load embedded files.

See the [dungeon room](../internal/dungeon/room.go) for the playable example.

## Input actions

Bind controls after creating the game. Read actions in fixed updates.

```go
engine.Input.Bind("attack", engine.KeyV, engine.MouseRight)
engine.Input.Bind("interact", engine.KeyE)
```

Use `ActionDown` while any binding is held, `ActionOnce` for the first press
and `ActionUp` when the last binding is released. A quick tap can set both
edges in one tick. Pressing a second binding while holding the first keeps
the action active without another press.

Calling `Bind` again replaces the controls. Call `Bind("attack")` to remove
them. Bindings survive scene switches and window focus changes. Text fields
suppress keyboard actions while mouse buttons remain available.

## Movement and camera tracking

The [showcase](../examples/showcase.go) calls `s.LoadCharacter("res/hero.json")`.
The [manifest](../res/hero.json) uses the same clip and character validation as
`s.LoadClip` and `s.Character`. Both approaches are supported. Image paths
start at the asset filesystem root. Place the sprite centre with
`hero.At(x, y)` on a clear tile. The 14 × 8 collider sits 10 world pixels
below that centre, independent of sprite scale.

Use `engine.DefaultMoveActions()` to bind WASD, arrow keys and gamepad directions
in one call, or bind custom names on `engine.MoveActions`. In `s.OnUpdate`, call
`hero.Walk(move.Direction(), dt)` once per tick. You can also pass a direction
from your own controller. Walking normalises diagonal input, slides along walls
and returns an `engine.Motion` for trigger checks. Zero input returns the hero
to idle. Both `s.Track` and `lamp.AttachTo` accept `hero` directly.

```go
s.Camera.SetZoom(2)
s.Camera.PixelSnap = true
s.Track(hero, 90*time.Millisecond)
```

Tracking centres the camera immediately within the map bounds. After each
`AfterUpdate`, the camera closes half the remaining distance to a stationary
target every 90 milliseconds. Pass zero for instant tracking or
`s.Track(nil, 0)` to stop. Small maps stay centred. Pixel snapping rounds
the final translation in logical screen pixels and preserves fractional
camera motion. For manual scenes, call `Camera2D.FollowSmooth` each tick.

## Movement and triggers

Give each `engine.KinematicBody` a rectangular `Solid` and a collision
`Mask`. Use separate bits for each layer. Include `engine.MapLayer` in the
mask to block movement through tiles and beyond the map edges. Start in
a clear position and use `SetPos` to teleport.

Call `body.Move(delta, &tileMap, solids...)` once per tick with displacement
in pixels and any other solid objects. The body carries fractional movement
between ticks. It sweeps horizontally, then vertically, stopping at the last
clear pixel on each axis. Read `body.Bounds.Center()` for the sprite position
and the returned motion's `BlockedX` and `BlockedY` for wall contacts.

A nonblocking `engine.Trigger` has bounds and a mask selecting the layers
it detects. Call `trigger.Check(motion)` after movement. A complete crossing
in one tick reports both `Entered` and `Exited`. Use `Inside` for ongoing
overlap, including an actor that starts inside the trigger.

## Managed animation

Use `s.AnimatedSprite` to load a standalone animated sprite from a
sheet. Set `FrameWidth`, `FrameHeight` and `FPS` in `engine.Clip`. Each cell
must fit exactly. Frames run left to right, then top to bottom. Leave
`Frames` at zero for the whole sheet or set it to skip unused trailing cells.
The sprite starts stopped at frame zero. Call `Play()` to loop or `PlayOnce()`
for a single pass. Both start at zero. `Restart()` repeats the current mode.

Load additional clips during setup so switching takes no file access.
For example, after creating the hero, play an attack and return to idle.

```go
idle, err := s.LoadClip("res/hero_idle.png", engine.Clip{
    FrameWidth: 32, FrameHeight: 32, FPS: 5,
})
if err != nil {
    return err
}
attack, err := s.LoadClip("res/hero_attack.png", engine.Clip{
    FrameWidth: 72, FrameHeight: 32, FPS: 10,
})
if err != nil {
    return err
}
hero.SetClip(attack)
hero.OnComplete = func() {
    hero.SetClip(idle)
    hero.Play()
}
hero.PlayOnce()
```

Actors share cached frames for the scene entry and keep independent clocks.
`SetClip` stops on frame zero and preserves the world centre, scale, facing
and callbacks. Set `hero.FlipX = true` to mirror around the centre.

`OnFrame func(int)` runs after each frame change during an update, including
frame zero on loop wraparound. Starting playback and drawing emit no events.
A tick that crosses several frames reports each index in order. Removing,
stopping, restarting or changing the clip inside a callback ends that
playback's work for the tick. A one-shot holds its final frame and fires
`OnComplete` once after that frame's duration elapses.

## Tiled gameplay objects

Edit the `Gameplay` layer in [the hall](../res/test.tmx), [the vault](../res/vault.tmx),
[the crypt](../res/crypt.tmx) or [the sanctum](../res/sanctum.tmx).
Use a point of class `Spawn` named `start` for the player. Use axis-aligned
rectangles for `Pickup` and `Door`. The pickup's `texture` property specifies
an asset path. The pickup name identifies the inventory item. A door can require that item with the optional `requires` property. The door's `target` property names the destination room
(`hall`, `vault`, `crypt` or `sanctum`). Set `unlock` to `clear` to require
defeating all enemies in the room. Place point objects of class `Torch`
for warm lights, `Guard` for enemies and `Warden` for the final boss.
All rooms load once at startup.

Read `tileMap.Objects` or use `engine.LoadMapObjects(path, scale)` without
OpenGL. Object positions are centers in world pixels, including group and
layer offsets. Use `SpawnPoint(name)` to look up a unique spawn. Register
constructors by class in `engine.ObjectFactories` and call `Build` with
the objects and layer name. Constructors can read custom properties with
`o.Properties.GetString`, `GetInt`, `GetFloat` and `GetBool`. The returned
entities can be spawned in a world on each room entry. See [the example
constructors](../internal/dungeon/factories.go).

### Place a torch in Tiled

Open [the hall](../res/test.tmx) or [the vault](../res/vault.tmx) in Tiled.
On the `Gameplay` object layer, add a point with class `Torch`. Give it an
optional Color property named `color` to change the light and rising embers.
The hall uses warm colours and the vault uses blue. Save the map and run
`go run .` again to embed the changes. Removing the property restores the
[torch definition](../res/torch.json) default.

The [dungeon](../internal/dungeon/session.go) loads the definition once with
`game.Assets.LoadPrefab("res/torch.json")`. A prefab requires a looping
`animation` with an asset-root image path, frame dimensions and FPS. It
accepts optional `scale`, `color`, `light`, `embers` (0–256 per second)
and `sound`. Unknown fields produce errors. The flame uses a six-frame
sheet and a matching emission map. Each instance has its own clock.

To reuse a loaded prefab on a managed scene layer, pass
`engine.ObjectFactories{"Torch": torch.Factory}` to `s.SpawnLayer`.
For a caller-owned world, register the same factory with `Build` and call
`world.DrawSparks(view)` inside the UI pass before drawing the HUD.
The room controls the shared `torch.Sound` loop. The dungeon starts it
only in rooms with torches, pauses it with the menu and stops it on exit.
The effects volume controls the synthesized crackle.

### Tiled effects in Scene2D

Create an object layer named `Effects` and place points or rectangles on it.
After loading the map in scene setup, call

```go
if err := s.SpawnLayer("Effects", nil); err != nil {
    return err
}
```

| Object class | Tiled properties |
| --- | --- |
| `Light` | Starts with `Lantern()`. Set `color`, positive `radius`, `height` and `intensity`, or `flicker` from 0 to 1. Distances are world pixels. |
| `Sprite` | Set `image` to a file relative to the TMX. Optional positive `scale` defaults to 1 and draw `layer` to 10. Normal and emission maps follow the usual sibling naming rules. |
| `Emitter` | Set integer `rate` from 1 to 256 sparks per second (default 12) and `color` (default gold). |

Use Tiled colours (`#AARRGGBB`) or `#RRGGBB`. Only sparks use alpha.
Each call adds a fresh copy at the object centres. Unknown properties and
invalid values report the layer, object ID and property before anything
spawns. Pass an `engine.ObjectFactories` map in place of `nil` to add or
override classes. Constructors should return entities for the scene to
spawn. Loading a map alone leaves all objects as metadata.

## Pixel art and pointer input

The showcase calls `game.SetIntegerScaling(true)` after creating the game.
Resize the window to see the world and HUD stay centered at the largest
whole-number scale that fits the framebuffer. Below native resolution the
image shrinks proportionally. Existing games stretch to fill by default.

Use `pos, inside := engine.Input.Pointer()` for hover checks. Pass `pos` to
`camera.ScreenToWorld` when `inside` is true. For clicks, use
`engine.Input.MousePressPosition(engine.MouseLeft)` to get the position
recorded when the button went down. Presses in the black bars are ignored.

## Camera and debugging

The demo follows the player and remembers zoom separately for each room.
Zoom ranges from 0.5× to 4×. A small room stays centered when the viewport
is larger than the map. The UI keeps its size as the world zooms.

Call `camera.SetZoom(factor)` before `camera.Follow(target, mapWidth, mapHeight)`
in the fixed update. Supply the target and map dimensions in world pixels.
The camera uses the game's logical screen dimensions. Its `X` and `Y`
fields are now `float32` to support fractional origins. The constructor
and `SetPos` still accept integer coordinates.

Use `camera.WorldToScreen(point)` to position a UI label over the world.
Use `camera.ScreenToWorld(engine.Input.MousePosition())` to pick a world
point with the mouse. Light positions and heights are in world pixels.

Press **F3** to see tile walls in coral, body colliders in cyan and triggers
in yellow. The panel shows active entities, milliseconds between draws
including vsync, and zoom. Frame time is zero on the first draw.

To add an overlay to another scene, keep an `engine.DebugOverlay` and call
`overlay.Draw(camera, &world, &tileMap, game.FrameTime())` between
`engine.UI.Begin()` and `engine.UI.End()`. Entities can implement
`DrawDebug(*engine.DebugOverlay)` and call `Collider` or `Trigger` on the
overlay. Only entities still in the world submit outlines.

## Sprite drawing order

The Z argument to `NewSprite` sets the layer. Change it through `sprite.Pos[2]`.
Lower layers draw first. Tilemap tile layers use layer zero unless they set a
`layer` custom property, and the dungeon actors use layer ten. Within a layer,
sprites farther down the world draw later. Equal positions keep their
submission order. Set `sprite.SortOffset = sprite.Height / 2` to sort an
unscaled sprite by its feet instead of its center.

To draw a Tiled tile layer in front of actors, select the layer in Tiled's
Layers panel, add a float custom property named `layer`, and set it above the
actor layer (for example `16`). The tiles, including animated tiles, then sort
as one block on that layer, while collision and layer visibility work as
before. Layers without the property stay at layer zero in map order.

Adjacent sprites with matching images, emission strength and effects draw
together, even when they use different atlas frames. UI draws separately in submission order.

## Camera culling

With `Camera2D`, the renderer skips sprites whose transformed bounds miss the
viewport. It splits tilemaps into 16×16 tile chunks, skips empty chunks and
updates hidden animated geometry when it returns to view. Animation clocks
and collisions continue across the whole map. Custom camera implementations
keep all geometry visible.

Lights outside the viewport can still illuminate visible surfaces. The
renderer culls managed lights beyond twice their radius. For `NewLight`,
it skips off-screen lights whose maximum contribution at the nearest visible
point is below 1/255 per RGB channel. Several faint lights together could
exceed this threshold.

The shader uses the first 15 visible lights in submission order. `Scene2D`
submits lights from world entities, then explicit `Lights`, then managed
lights in creation order. Read
`engine.Renderer.DroppedLights()` in `OnHUD` for the number over the limit.
The count resets at each `BeginScene`.

## Lighting and live shader editing

```go
s.Environment = engine.Dusk()
lamp := s.Light(engine.Lantern())
lamp.Colour = engine.Hex(0xffcc88)
lamp.Radius = 140
lamp.AttachTo(hero)
lamp.Offset(12, -8)
```

Use `lamp.At(x, y)` for a stationary light. An attached light disappears
when its sprite is removed. Swap `Lantern()` for `Torch()` to add flicker
that freezes while paused. Both presets return independent settings.

On a flat surface, `Intensity` sets centre brightness before ambient light,
clamping and post-processing. Brightness falls to 10% at `Radius` and zero
at twice that distance. `Height` changes the angle on normal-mapped surfaces.
Distances are in world pixels. Use `NewLight` for direct falloff control.

Torches vary in brightness with simulation time and pause with the room.
Pickups use their own texture as a glow map. To light selected regions of
a sprite, use `sprite.SetEmission(&glow, 0.55)` with a map matching the
diffuse atlas layout. Black or transparent texels contribute no light.
Visible emission also creates a soft screen-space halo. The renderer blurs
only the emission map contribution and adds it before tone mapping and UI.
Use `PushLight` for lighting that responds to nearby surface normals.
Clear the map with `sprite.SetEmission(nil, 0)`.

Each `BeginScene` resets bloom to a radius of 16 logical pixels and intensity
0.8. Call `engine.Renderer.SetBloom(24, 1.2)` after `BeginScene` to change
both for this frame. Radius is capped at 32. Use `SetBloom(0, 0)` to keep
self-emission without the halo. Frames with bloom and emissive submissions
use two extra draws. Run `go run ./examples emission` and press B to compare
or Space to switch off ambient light.

## Lighting inspector

Run `go run ./examples -inspect-light showcase` from the repository root.
In your own game, import `github.com/R-Mckenzie/go-engine/engine/lightinspect`
and call `lightinspect.Open(s, lamp)` inside your scene setup.
Add `-watch-assets` before `showcase` to preview sprite edits at the same time.
Movement stays active while the panel is open.

| Control | Action |
| --- | --- |
| Click a row or press Tab | Select radius, intensity, height, flicker, RGB channels, offset or exposure |
| Click − or +, or press the minus or equals key | Adjust the selected value |
| Space | Switch between dusk and neutral ambient light while keeping exposure |
| F2 | Hide or show the panel |
| R | Restore the starting lantern, offset and environment |
| G | Print the current Go statements to the terminal |

With the panel hidden, Space and movement still work. Show it again to edit
or export. Paste the printed statements into a scene setup after loading
`hero`, using `s` for the scene. Replace the existing environment and lamp
setup to avoid spawning a second light. The export includes the sprite
attachment and offset. It leaves your source files untouched.

The [restart test](../engine/lightinspect/inspector_test.go) compiles the exported settings
in a fresh process and compares the rendered pixels at the same simulation tick.

## Live asset editing

Run either command from the repository root, then save edits during play.

```sh
go run . -watch-assets
go run ./examples -watch-assets showcase
```

Try changing `light.radius` in `res/torch.json` in the dungeon, or `speed`
in `res/hero.json` in the showcase. Existing torch placements refresh on
their next update and retain Tiled colour overrides. Character edits restart
the current idle or run animation and preserve position and camera tracking.

Call `game.WatchAssets()` before loading definitions in a development build.
Every half second the game reads the working directory for edits to shaders,
cached images and loaded prefab and character JSON in both asset caches.
It checks changed definitions with the startup validators. A missing file,
bad edit or incompatible image size leaves the previous version active.
Save a correction to retry. Same-size images update the existing GPU texture,
including atlas, normal and emission maps. Restart to change dimensions,
material discovery or referenced file paths. Rebuild to package changes
in an embedded game.

To reload a file of your own, such as dialogue, call
`game.Assets.WatchFile("res/text/en.json", apply)`. It passes the contents to
`apply` once, then again after each edit while watching is enabled. If `apply`
returns an error, the engine logs it, so parse the file fully before replacing
live data.

## Text
The UI draws ASCII, Latin, Greek, Cyrillic and common punctuation when the
active font includes them. Other characters appear as `?`. The default font
covers ASCII and Western European accents. For more, load a TrueType font with
`Assets.Font` and pass it to `engine.UI.SetFont`.

`engine.UI.Wrap(text, size, width)` returns lines that fit `width` pixels.
Draw each with `Label`. It keeps existing line breaks and blank lines.

Run `go run . -watch-shaders` from the repository root to edit GLSL during
play. The engine checks built-in files under `engine/shaders/` and shader
pairs loaded from disk every half second. Save a change to recompile it.
Read, compile and link errors appear in the terminal while the previous
program stays active. Keep attribute locations and uniform types compatible
with the renderer.

## Combat effects

Run `go run ./examples combat` to try the [managed example](../examples/combat.go).
Press Space to swing. Frame 2 triggers the sound, sparks, flash and shake.
M disables shake, sparks and hit stop. F disables flashes independently.
P pauses, and T transitions between dusk and neutral lighting.

In a `Scene2D`, effects use simulation time. Pause and `s.HitStop` freeze
them while `OnInput` and `OnHUD` continue. Hit stop rounds up to whole ticks.

- `sprite.FadeTo(0.5, time.Second)` replaces the previous fade from its
  current opacity. `CancelFade()` holds that value. `Flash(120*time.Millisecond)`
  restarts the white flash and `Flash(0)` clears it.
- `sprite.Burst(14)` and `sprite.Emit(20)` share a budget of 256 live sparks
  per sprite. The continuous rate is sparks per second, capped at 256.
  Extra births are dropped. `Emit(0)` lets particles finish and
  `CancelSparks()` clears them immediately. Removing the sprite clears its effects.
- `s.Shake.Kick(4, 140*time.Millisecond)` keeps the stronger displacement and
  restarts the decay. `s.Shake.Cancel()` restores the stable view.
- `s.TransitionTo(engine.Dusk(), time.Second)` eases ambient colour and
  exposure from their current values. `s.CancelTransition()` holds both.

### Dungeon effects

Gold sparks mark a hit on a guard or the Warden. Red sparks and a stronger
camera shake signal damage to the player. Effects pause with the menu and
clear on retry or room exit.

Use `engine.Tween` to ease a scalar from `From` to `To` over `Duration`.
Advance it with `Update(dt)` and read `Value()`. Both `engine.CameraShake`
and `engine.Sparks` use this timing. Apply `CameraShake.View` to a copy of
the gameplay camera when drawing. Draw each spark batch after `UI.Begin()`
and before the HUD.

## Pause menu layout

Use logical screen pixels inside the UI pass. `Anchor` aligns matching
points on the parent and child, then applies horizontal and vertical offsets.
`Row` takes a zero-based index, row height and gap. It leaves clipping to
the caller. Use the same bounds for drawing and hit testing.

```go
screen := engine.UIRect{W: 960, H: 640}
menu := screen.Anchor(engine.Center, 384, 142, 0, 0)
for i, label := range []string{"Resume", "Settings", "Quit"} {
    row := menu.Row(i, 44, 5)
    hover, clicked := engine.UI.RegionIn(row)
    style := theme.Style(i == selected, hover, false)
    engine.UI.Rect(row.X, row.Y, row.W, row.H, style.Background)
    engine.UI.Label(label, row.X+22, row.Y+9, 26, style.Text)
    if clicked {
        selected = i
    }
}
```

Define `theme` as an `engine.UITheme` and keep `selected` in scene state.
Disabled styling takes priority over selection, then hover. The caller
decides whether to accept a click. The [dungeon menu](../internal/dungeon/settings.go) skips
disabled rows during navigation and ignores clicks on them.

## Audio

Open the Tab menu to adjust Music and Effects independently in 10% steps.
Both start at 100% each session. Muting keeps playback moving. Press O during
play to hold the current music position, or M to restart from the beginning
next time you press P.

Use `s.Sound(path)` / `s.Music(path)` in a `Scene2D`, or `game.Assets.Music(path)`
for a shared MP3, OGG or WAV track. `Play(volume)` and `Loop(volume)` use linear
gain (`0` is silent, `1` is full volume). `Loop(0.5)` opens a seekable file
and decodes at half volume as it plays. `PauseLoop()` preserves the stream and
`StopLoop()` closes it. Use `Sound(path)` for buffered effects.
`engine.MusicVolume.Set(50)` and `engine.EffectsVolume.Set(50)` apply half
gain to current and future playback in each group.

For music in layers, `game.Assets.Track("res/base.ogg", "res/drums.ogg")` loops
its stems in step. They must share a sample rate and length. `Play(volume, fade)`
and `Stop(fade)` fade the whole track, so stopping one while playing another
crossfades them. `SetStem(1, 0, time.Second)` fades out the second stem, which
keeps its place in the loop. Prefer OGG or WAV, as MP3 encoders usually add a gap
at the loop point.

Output is always 44.1 kHz. Files at other rates are resampled.
