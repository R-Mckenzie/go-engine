# Go Game Engine

A 2D Go engine with normal-mapped lighting, sprite animation, Tiled maps,
post-processing, keyboard, mouse and gamepad input, UI widgets and audio.

See the [development roadmap](ROADMAP.md) for progress and upcoming milestones.

## Run the demo

Use Go 1.27 or newer with cgo enabled, a C compiler and an OpenGL 4.1 core
context. On Linux, install pkg-config and the development files for OpenGL,
X11 (including Xcursor, Xinerama, XInput, Xxf86vm and XRandR) and ALSA. The demo
needs a graphical session and audio output.

Run these commands from the repository root.

```sh
go mod download
go run .
```

To build a standalone executable, run `go build -o go-engine .`. The binary
includes the game assets and shaders and runs from any directory. Rebuild
after editing assets. For live shader editing, launch from the repository
root with `-watch-shaders`.

| Control | Action |
| --- | --- |
| Tab | Pause or resume |
| F5 / F9 | Save or load while paused |
| WASD or arrow keys | Move |
| P / O / M | Play or resume music / pause music / stop and rewind |
| Right click | Swing toward the clicked position |
| V | Swing in the direction last faced |
| R | Retry after defeat or start a new game after victory |
| E or click the door | Use a nearby door |
| I | Toggle inventory |
| = / - / 0 | Zoom in / out / reset |
| F3 | Toggle collision outlines and frame statistics |
| C | Toggle the edge shader |
| Left click | Focus the pause menu name field or click outside to restore keyboard controls |
| Escape (outside text input) or window close | Quit |

Press **Tab** to pause gameplay. Use the menu buttons or press **F5** to
replace the single save slot. To resume a previous run, open the menu
and press **F9**, then **Tab**. Loading restores your room, position, facing,
health, damage cooldown, inventory and enemies across all rooms. An attack
in progress is cancelled. Music controls remain separate.

The first GLFW-mapped gamepad controls the player. Move with the left stick
or D-pad, attack with X, interact or retry with A, and toggle inventory with Y.
Start pauses or resumes. While paused, use the left bumper to save and the
right bumper to load. B resumes play.

In the pause menu, use up/down to select a row, left/right to change a
setting and Enter or A to activate a row. Mouse controls also work.
Music and effects volume, VSync and the edge shader save automatically to
`settings.json`. Starting over leaves `dungeon.json` intact.

Both files live in the user configuration directory under `go-engine`.

| Platform | Default directory |
| --- | --- |
| Linux | `$XDG_CONFIG_HOME/go-engine` or `~/.config/go-engine` |
| Windows | `%AppData%\go-engine` |
| macOS | `~/Library/Application Support/go-engine` |

Walk right and down to collect the smaller figure in the hall. Continue
right to the green light marked **vault**. Press **E** or click **Enter**
while standing at the door to enter the vault. The vault's return door
is on the left. The figurine unlocks the vault and stays in your inventory when you return.

A red glow marks the vault guard. Right-click it at close range. Aim locks when the swing starts. Each swing
hits on the third frame. Three hits defeat the guard. You have five health
points and one second of protection after taking damage. Retrying restores
your health and resets surviving guards. You keep your inventory.

Clear the vault and the crypt to open their right-hand doors. The left-hand
doors stay open if you need to retreat. In the sanctum, the Warden takes
eight hits and deals two damage per strike. At half health the Warden
speeds up. Defeat the Warden to win, then press **R** to start over.

## Engine API and examples

Run these scenes from the repository root. Each reads files from `res/`.
Press Escape to quit. Add `-profile` before the scene name to measure 120
frames and exit automatically.

| Command | What to try |
| --- | --- |
| `go run ./examples lighting` | Hold Space to remove the [moving point light](examples/lighting.go) and compare ambient lighting. |
| `go run ./examples maps` | Press Space to zoom in on the [Tiled spawn point](examples/maps.go). The marker stays the same size. |
| `go run ./examples animation` | Press Space to freeze the [six-frame run cycle](examples/animation.go). Press again to restart it. |

Start with the [shared launcher](examples/main.go). It creates the game
before loading graphics and passes the selected scene to `Game.SetScene`.
In your own scene, advance simulation in `Update(dt)` and start each
`Draw()` with `Renderer.BeginScene`. Submit the map, sprites and lights
again every draw. The renderer clears the previous submissions when
the next scene draw begins.

Read the [package overview](engine/doc.go) or use Go to inspect the API.

```sh
go doc ./engine
go doc ./engine.Assets.LoadTilemap
go doc ./engine.NewLight
go doc ./engine.NewAnimation
go doc -all ./engine
```

The Linux CI job generates a plain-text reference in the `engine-api`
workflow artifact.

## Lighting and live shader editing

Torches vary in brightness with simulation time and pause with the room.
Pickups use their own texture as a glow map. To light selected regions of
a sprite, use `sprite.SetEmission(&glow, 0.55)` with a map matching the
diffuse atlas layout. Black or transparent texels contribute no light.
Emission brightens the sprite itself. Use `PushLight` to illuminate nearby
surfaces. Clear the map with `sprite.SetEmission(nil, 0)`.

Run `go run . -watch-shaders` from the repository root to edit GLSL during
play. The engine checks built-in files under `engine/shaders/` and shader
pairs loaded from disk every half second. Save a change to recompile it.
Read, compile and link errors appear in the terminal while the previous
program stays active. Keep attribute locations and uniform types compatible
with the renderer.

## Combat effects

Gold sparks mark a hit on a guard or the Warden. Red sparks and a stronger
camera shake signal damage to the player. Effects pause with the menu and
clear on retry or room exit.

Use `engine.Tween` to ease a scalar from `From` to `To` over `Duration`.
Advance it with `Update(dt)` and read `Value()`. Both `engine.CameraShake`
and `engine.Sparks` use this timing. Apply `CameraShake.View` to a copy of
the gameplay camera when drawing. Draw each spark batch after `UI.Begin()`
and before the HUD.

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

## Tiled gameplay objects

Edit the `Gameplay` layer in [the hall](res/test.tmx), [the vault](res/vault.tmx),
[the crypt](res/crypt.tmx) or [the sanctum](res/sanctum.tmx).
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
constructors](scene2.go).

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
  releases their GPU resources when the game exits. Switching scenes does
  not unload them.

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

## Audio

Open the Tab menu to adjust Music and Effects independently in 10% steps.
Both start at 100% each session. Muting keeps playback moving. Press O during
play to hold the current music position, or M to restart from the beginning
next time you press P.

Use `game.Assets.Music(path)` for a shared MP3 or WAV track. Call `Loop(-1)`
to open a seekable file and decode as it plays. `PauseLoop()` preserves the
stream and `StopLoop()` closes it. Use `Sound(path)` for buffered effects.
`engine.MusicVolume.Set(50)` and `engine.EffectsVolume.Set(50)` apply half
gain to current and future playback in each group.

## Asset lifetimes

Use `game.Assets` for shared files and `game.SceneAssets` for room files.
Each cache offers `Image`, `Texture`, `Font`, `Music` and `Sound` methods returning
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

See [scene.go](scene.go) for the playable example.

## Release builds

With the build dependencies above and Python 3.9 or newer, run the following
from the repository root on the target platform.

```sh
python3 scripts/package.py --render
```

On Windows use `python` with a MinGW-w64 C compiler on PATH. Omit
`--render` on machines without a display. The script builds the native
executable, bundles it with this README and runs the unpacked binary
from an empty directory. Every build runs `-check-assets` to load all four
maps, decode PNGs and check for empty files. With `--render`, both the
hall and crypt must also finish their 120-frame profiles.

Look in `dist/` for a Windows ZIP or a Linux/macOS tar.gz and its SHA-256
checksum. For example, on Linux run `sha256sum -c *.sha256` inside `dist/`.
Extract the archive and launch `go-engine` or `go-engine.exe`.

The [Test and package workflow](.github/workflows/ci.yml) runs on pushes,
pull requests and manual dispatches. Each successful platform job uploads
its archive and checksum as a workflow artifact. Linux also runs the race
detector and renders under Xvfb with Mesa. Verify graphics on Windows and
macOS by running the unpacked executable with `-profile-hall` and
`-profile-crypt` on a desktop before publishing a release.

## Verification

```sh
go build ./...
go vet ./...
go test ./...
go test -race ./...
```

The regular tests run without opening a window. On a desktop, run the
following smoke test to load the demo, render at least 120 frames and
check for OpenGL errors across five scene round trips at four zoom levels.
GPU tests check texture and font atlas deletion over 20 cycles and read
back overlay pixels before and after removing an entity. Windows close
automatically.

```sh
GO_ENGINE_DEMO=1 go test -run '^(TestDemo|TestAssetGPU|TestDebugGPU)$' -count=1 -timeout 45s -v ./...
```

[Lighting demo video](https://github.com/R-Mckenzie/go-engine/assets/37301641/d0d26c15-14c0-4441-8297-9f6f11df8da3)
## Sprite drawing order

The Z argument to `NewSprite` sets the layer. Change it through `sprite.Pos[2]`.
Lower layers draw first. Tilemaps use layer zero and the dungeon actors use
layer ten. Within a layer, sprites farther down the world draw later. Equal
positions keep their submission order. Set `sprite.SortOffset = sprite.Height / 2`
to sort an unscaled sprite by its feet instead of its center.

Adjacent sprites sharing a diffuse image, normal map, emission map and
emission strength draw together, even
when they use different atlas frames. UI draws separately in submission order.

## Camera culling

With `Camera2D`, the renderer skips sprites whose transformed bounds miss the
viewport. It splits tilemaps into 16×16 tile chunks, skips empty chunks and
updates hidden animated geometry when it returns to view. Animation clocks
and collisions continue across the whole map. Custom camera implementations
keep all geometry visible.

Lights outside the viewport can still illuminate visible surfaces. Before
applying the 15-light limit, the renderer skips an off-screen light if its
maximum contribution at the nearest visible point is below 1/255 per RGB
channel. Several faint lights together could exceed this threshold.

## Starting hall performance

Run `go run . -profile-hall` at the starting position. Add `-profile-zoom 2`
for 2× zoom and `-profile-unculled` to submit all chunks and sprites with
the same camera view. Leave the controls idle. Each run warms up for 30
frames and measures 120 with vsync enabled.

| Zoom | Culling | Draws/frame | Allocations/frame | Bytes/frame | Mean ms | p95 ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 1× | Off | 15 | 145.38 | 13,663 | 17.643 | 30.669 |
| 1× | On | 10 | 110.15 | 9,403 | 17.351 | 18.777 |
| 2× | Off | 15 | 145.33 | 13,648 | 17.486 | 19.218 |
| 2× | On | 9 | 101.12 | 9,112 | 17.918 | 31.034 |

Each row represents one run. Culling reduced draw calls and allocations
at both zoom levels. Frame times varied in both directions.

## Crypt performance baseline

Run `go run . -profile-crypt` from the repository root and leave the controls
idle. The game opens the crypt with two guards and four torches, warms up for
30 frames, measures 120 frames and exits. Profiling advances the simulation
by one 1/60 second update per frame so runs cover the same game time.

The initial run on 2026-12-18 at 960×640 with Mesa 26.3.0-devel averaged
17.647 ms per frame (p95 26.941 ms, maximum 33.606 ms). Per frame it averaged
138.28 Go allocations, 13,142.4 allocated bytes and 11 OpenGL draw calls.

After stable sorting and sprite batching, the same workload averaged 17.231 ms
(p95 18.547 ms, maximum 32.078 ms), 116.05 allocations, 7,497.9 allocated
bytes and 10 draw calls per frame. These are single runs.

With culling enabled, the crypt averaged 17.222 ms and 10 draws per frame.
Its 15×10 tiles fit in one chunk. The hall spans four chunks and is a better
place to inspect chunk boundaries while moving and zooming.

Frame times include event handling, updates, rendering and waiting for vsync.
Compare runs on the same display and hardware. Allocation counts cover the
whole Go process, including audio. Draw calls include the world, post-processing
and UI.

