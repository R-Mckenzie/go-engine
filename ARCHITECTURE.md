# How the Go game engine works

The [engine package](engine/doc.go) owns the window, game loop and renderer.
It calls `Update(dt)` on the active scene at a fixed rate and `Draw()` once
per rendered frame. There are two ways to supply that scene.

- **Managed scene.** [Lantern Garden](starter/main.go) uses
  [`Scene2D`](engine/scene2d.go). The game loads a map and a character,
  attaches a lantern and supplies movement logic. The scene advances
  animations, draws the world and releases its resources on exit.
- **Manual scene.** The [dungeon](internal/dungeon/room.go) implements `Scene` directly.
  It keeps four rooms resident, chooses which entities return on each visit
  and controls the order of combat, camera and animation updates.

```text
engine.Game
  ├── GLFW window, input and fixed-step loop
  ├── Assets (game) and SceneAssets (current visit)
  └── Active Scene (Scene2D or a game-defined type)
        ├── Update(dt) → advance simulation
        └── Draw()     → submit world, lights and UI
                               ↓
                     Renderer → OpenGL → window
```

Follow the [game loop](#one-trip-through-the-game-loop), compare
[scene lifetimes](#scenes-and-room-transitions), or trace a
[player action](#following-a-player-action-through-the-engine) through to
[the rendered frame](#rendering-a-frame).

## Where the code lives

| Location | Responsibility |
| --- | --- |
| [engine/](engine/) | Reusable runtime, graphics, input, movement, audio and UI |
| [main.go](main.go) | Embed assets, parse flags and launch the dungeon |
| [internal/dungeon/](internal/dungeon/) | Game rules and tests for the four-room demo |
| [session.go](internal/dungeon/session.go) and [room.go](internal/dungeon/room.go) | Shared run state, room construction and scene lifecycle |
| [player.go](internal/dungeon/player.go) and [controls.go](internal/dungeon/controls.go) | Player movement, attacks and input bindings |
| [factories.go](internal/dungeon/factories.go) and [objects.go](internal/dungeon/objects.go) | Tiled constructors, pickups and doors |
| [combat.go](internal/dungeon/combat.go) | Enemy behaviour, damage and hit effects |
| [hud.go](internal/dungeon/hud.go) and [settings.go](internal/dungeon/settings.go) | Dungeon HUD, pause menu and preferences |
| [save.go](internal/dungeon/save.go) | Saving and restoring a dungeon run |
| [assets.go](internal/dungeon/assets.go) | Room map paths and validation of embedded assets |
| [res/](res/) and [shaders/](shaders/) | Game assets and custom shaders |
| [examples/](examples/main.go) | Small scenes demonstrating individual engine features |
| [starter/](starter/main.go) | Lantern Garden scene and standalone assets |
| [engine/lightinspect/](engine/lightinspect/inspector.go) | Optional lighting panel shared by the starter, showcase and external games |

## Startup and shutdown

The [starter](starter/main.go) embeds its own resources and configures a
managed scene. With the development tools turned off, startup reduces to
the following calls.

```go
game := engine.CreateGameFS(960, 640, files)
game.SetIntegerScaling(true)
game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
    return garden(s, false)
}))
if err := game.RunE(); err != nil {
    log.Fatal(err)
}
```

The [root launcher](main.go) passes the embedded filesystem and command-line
options to [`dungeon.Run`](internal/dungeon/session.go). It creates a game at
the same logical resolution of 960 × 640 pixels. In normal play it restores
settings and passes the hall to `SetScene`.
The [examples](examples/main.go) use `CreateGame` to read files from the
working directory. Both constructors need the built-in UI
assets `res/ProggyClean.ttf` and `res/ui9slice.png`.

[CreateGameFS](engine/engine.go) locks the calling goroutine to its OS thread,
opens a [GLFW window](engine/window.go), initialises input and OpenGL 4.1,
creates the renderer and asset caches, and loads the UI font and skin.
Keep graphics calls on the game thread. The package exposes
`engine.Renderer`, `engine.Input` and `engine.UI` globally and supports one
active game at a time.

On shutdown, the game exits the active scene, unloads scene and shared assets,
releases tracked GPU resources while the graphics context still exists, then
terminates the window and unlocks the thread. `RunE` returns a managed setup
error after cleanup. `Run` calls `RunE` and logs any returned error.

## One trip through the game loop

[Game.RunE](engine/engine.go) applies the initial scene before polling input.

1. Poll window events and the gamepad. Check for a quit request.
2. Add elapsed time to an accumulator and calculate how many fixed updates are due.
3. For each tick, call `scene.Update(dt)`, clear one-shot tick input and apply
   any pending scene change.
4. Check the framebuffer size. Skip drawing while it has zero width or height.
5. Poll for live edits if enabled, prepare frame input and call `scene.Draw()`.
6. Render the submitted work, swap the window buffers and apply any scene
   change requested during drawing.

### Why updates and draws are separate

The simulation runs at **60 ticks per second**. Each tick receives the same
duration, even when the time between draws varies.

| Steady rendering rate | Typical updates per draw |
| --- | --- |
| 30 FPS | Two |
| 60 FPS | One |
| 120 FPS | Alternates between zero and one |

The accumulator carries unused time into the next iteration. After a stall,
the engine accepts at most 250 ms of elapsed time in one iteration to bound
catch-up work. Advance movement, animations and gameplay timers in `Update`.
A draw may happen several times before the simulation changes again.

[Input](engine/input.go) keeps separate records for ticks and frames.
A quick tap between ticks can set both `ActionOnce` and `ActionUp` for
the next update. The engine clears these edges after that tick, so a second
catch-up tick sees only the held state. UI clicks and typed text stay
available until the end of the next draw.

## Scenes and room transitions

A scene implements this interface.

```go
type Scene interface {
    Update(dt time.Duration)
    Draw()
}
```

`Game.SetScene` queues a switch. The last request before the end of an
update or rendered frame wins. The game calls the old scene's optional
`Exit()`, unloads `SceneAssets` and clears pending input edges, clicks and
text. It then runs the new scene's setup function or optional `Enter()`.

### Managed scenes

[`NewScene2D`](engine/scene2d.go) stores a setup function that runs on every
entry. Load the map, register entities and lights, and install callbacks
there. Keep progress that should survive re-entry outside the scene.

| Phase | What `Scene2D` does, in order |
| --- | --- |
| Start of each tick | Call `OnInput`. If `Paused`, return. If `HitStop` is positive, subtract one tick and return. |
| Running tick | Advance camera shake and environment transitions, call `OnUpdate(dt)`, then update the map and world. |
| After movement | Call `AfterUpdate`, follow the tracked sprite, advance the lighting clock and remove expired lights. |
| Each draw | Begin the scene with a shaken copy of the camera, submit the map, world and lights, then draw sparks and call `OnHUD` inside the UI pass. |

Put pause controls in `OnInput` so they can resume play. Both pause and
hit stop leave the HUD live. Pausing also freezes the hit stop countdown.
The [combat example](examples/combat.go) uses this order to briefly freeze
the action when a sword swing connects.

On exit, `Scene2D` detaches entities and lights, closes the map and resets
the scene to its defaults, keeping only the setup function. The same
[cleanup runs if setup fails](engine/scene2d_test.go). The previous scene
has already exited and the incomplete scene never draws.

### Manual dungeon rooms

[`newSession`](internal/dungeon/session.go) constructs the hall, vault,
crypt and sanctum at startup. Each [`room`](internal/dungeon/room.go)
implements `Scene` and shares a pointer to the same session. Doors, saves
and restarts all use the session's room registry.

| Lifetime | Dungeon state |
| --- | --- |
| Session | Health, inventory, settings, player name, HUD toggles, music and player animator |
| Owned by each room | Tilemap, camera, spawn point, player instance and persistent entity objects |
| Active visit | World membership, temporary sound and pickup normal map |

### What happens when you use a door

1. The [door](internal/dungeon/objects.go) checks proximity, the lock conditions and player state.
2. It passes its destination to `switchTo`, which queues it with `game.SetScene`.
3. The old room's `Exit` removes its active entities from the world, stops
   the fire loop and drops references to temporary assets.
4. The new room's `Enter` loads temporary assets, positions the player,
   updates the camera and spawns the active entities.

Removing an entity from the world leaves the room's stored object intact.
On re-entry, the room skips defeated guards and collected pickups. This is
how a cleared room stays cleared during a run. [Saving](internal/dungeon/save.go) records
progress across rooms so it can also survive a restart.

## Worlds and entities

An [engine.World](engine/world.go) is an ordered collection of entities.
Each entity implements `Update(time.Duration)` and `Draw()`. The scene decides
when to call `world.Update(dt)` and `world.Draw()`.

```go
handle := world.Spawn(entity)
// Later, when the entity should leave the world
handle.Remove()
```

The world visits entities in spawn order. Changes requested during a pass
take effect when that pass finishes. A pickup can safely remove itself
during its own update. A handle identifies one spawn, so an old handle
cannot remove a later spawn of the same object. Handles point back to the
world, so keep it at a stable address once entities have spawned.

### Who advances a sprite?

The [clip loader](engine/clip.go) separates shared frame data from playback.
`Scene2D.LoadClip` caches a `SpriteClip` by path and clip settings for the
current entry. Each [`ManagedSprite`](engine/managed_sprite.go) has its own
frame, clock, callbacks and [effects](engine/effects.go).

| Created by | Who calls `Update` and `Draw`? |
| --- | --- |
| `s.Sprite` or `s.AnimatedSprite` | The scene registers the sprite in `s.World`, which updates and draws it. |
| `s.Character` or `s.LoadCharacter` | The world advances the registered sprite. Game code calls `Walk` to move the character. |
| `clip.NewSprite()` | The caller owns the unregistered sprite. The dungeon player uses one for attacks. |

`SetClip` stops on frame zero. Call `Play` to loop or `PlayOnce` for one
pass. `OnFrame` runs as playback crosses each frame boundary, and
`OnComplete` runs when the last frame of a one-shot finishes. Starting
playback alone emits no frame event.

## From Tiled maps to playable rooms

The [tilemap loader](engine/tileMap.go) reads a finite orthogonal map with
square tiles and a single atlas. The `Collision` layer provides walls and
is excluded from drawing. `Scene2D.LoadMap` loads one map at native scale
and resolves the atlas relative to the TMX or external TSX that names it.
The dungeon calls `game.Assets.LoadTilemap` with explicit atlas and normal
map paths and scales tiles and objects by two.

[Map objects](engine/objects.go) expose names, classes, layers, properties
and bounds in world pixels. The loader accounts for group and layer offsets.
Each dungeon room looks up a unique `Spawn` named `start`. Loading a map
makes this metadata available. The game chooses which layers to instantiate.

[`Scene2D.SpawnLayer`](engine/object_layer.go) provides constructors for
`Light`, `Sprite` and `Emitter`. Custom factories can add or override classes.
They return unregistered entities so the scene can add the whole group to
the world after every constructor succeeds. Calling it again adds another
copy. Both scene styles use `ObjectFactories.Build`, which skips spawn
markers and untyped annotations.

The dungeon separates construction from spawning. First the game creates
all rooms and registers them by name. Then it builds each room's entities
from the `Gameplay` layer.

```go
s.entities = mustLoad(s.factories().Build(s.tileMap.Objects, "Gameplay"))
```

By the second pass, a door can resolve its destination even if that room
was loaded later. The [game's factories](internal/dungeon/factories.go) decide how Tiled objects
become guards, pickups, doors and torches. The room keeps the resulting
slice and spawns eligible entities on entry.

The `Torch` factory creates one instance per placement from a
[shared prefab](res/torch.json). The Tiled object ID offsets animation and
light timing. Each instance submits its own sprite, light and embers.
The room controls one shared [sound loop](engine/sound.go) and pauses it
with the simulation.

## Following a player action through the engine

### Walk in the managed showcase

The [showcase](examples/showcase.go) loads the hero from
[`res/hero.json`](res/hero.json). The [JSON loader](engine/definitions.go)
passes the idle and run clips, speed and collider settings to
`Scene2D.Character`.

```go
s.OnUpdate = func(dt time.Duration) { hero.Walk(move.Direction(), dt) }
s.Track(hero.Sprite, 90*time.Millisecond)
```

[`MoveActions.Direction`](engine/character.go) combines four action bindings.
`Walk` normalises the direction, moves the body, aligns the sprite with its
collider and selects the idle or run clip. The hero's 10-pixel foot offset
places the collider centre and sort point 10 pixels below the sprite centre.
`Track` centres the camera immediately within map bounds. After each world
update it smooths the follow motion with a 90 ms half-life. The attached
lantern samples the sprite position at draw time, so it stays with the hero
as the camera catches up.

### Move right in the dungeon

1. [Input](engine/input.go) polls devices. [Action bindings](engine/actions.go)
   let the game read `ActionDown("moveRight")` from keyboard or
   [gamepad](engine/gamepad.go) controls.
2. The room updates its world. The player turns the movement direction,
   speed in pixels per second and fixed timestep into a displacement.
3. [KinematicBody.Move](engine/movement.go) sweeps horizontally, then
   vertically. It moves in whole pixels and carries fractional travel into
   later ticks. A blocked axis loses its remainder.
4. The player copies the collider centre into the sprite position. The
   resulting `Motion` records the start, end and blocked axes. Triggers use
   this motion to check interactions.
5. The room updates the [camera](engine/camera2D.go) and selects the running
   animation. The next draw submits the sprite at its new position.

A body's `Layer` identifies it to other bodies and triggers. Its `Mask`
selects which layers can block it. The dungeon player belongs to the player
layer and collides with the map layer.

### Swing a weapon in the dungeon

The player reads `ActionOnce("attack")` to start one swing per press. A
right-click uses the camera to convert the recorded press position from
screen coordinates to world coordinates. The player locks the attack
direction when the swing starts.

The rooms share one [attack clip](engine/clip.go) loaded with
`game.Assets.LoadClip`. Each player owns a separate `clip.NewSprite()` and
calls its `Update` and `Draw` during a swing. At 10 FPS, `OnFrame(2)` sets
a one-tick strike flag at 200 ms, even if the tick crosses several frames.
The player spawns before the guards, so [guards](internal/dungeon/combat.go) see the
flag during the same update and check range and direction. The room plays
the strike sound. While the third frame is visible, the player also submits
a light at the weapon tip.

This distinction matters at high frame rates. Several draws can show the
weapon flash while damage is evaluated only once for that swing.

## Rendering a frame

Both scene styles use the same [renderer](engine/renderer.go).
`Renderer.BeginScene` clears previous submissions and sets the camera,
ambient light and exposure. A [manual scene](internal/dungeon/room.go) calls it at the
start of every draw and brackets its UI with `UI.Begin()` and `UI.End()`.
`Scene2D` handles both steps. Add custom world drawing through an entity's
`Draw` and screen-space controls in `OnHUD`.

```text
Map + sprites + lights
          ↓
Visibility checks and world draw ordering
          ↓
Batch compatible adjacent sprites
          ↓
Draw the lit world into an off-screen texture
          ↓
Apply the post-processing shader
          ↓
Draw the screen-space UI
          ↓
Swap window buffers
```

### Visibility and draw order

With `Camera2D`, [visibility checks](engine/visibility.go) skip off-screen
sprites and tilemap chunks. Each chunk covers up to 16 × 16 tiles.
Animation clocks keep running across the map. Hidden chunks refresh their
animated geometry when they return to view.

The renderer sorts by layer, then by Y. Lower layers draw first. Tilemap
layers default to layer zero and can set a numeric `layer` Tiled property to
render at another depth, such as above the actors. Within a layer, a larger Y
draws later and ties preserve submission order.
`SortOffset` moves a sprite's sort point, for example to its feet. Only
adjacent sprites with matching images, emission strength and effects batch
together, preserving transparent overlaps.

### Materials and lights

Managed sprites, clips and maps use [material discovery](engine/material.go).
Beside the base image, the loader looks for a matching `_n.png` normal map
for directional lighting and an `_e.png` emission map for glowing pixels.
Both files are optional. When present, they must match the base image's
dimensions. `MaterialOptions` can require explicit paths or disable discovery.

The [lighting code](engine/light.go) samples a managed point light at its
fixed position or its attached sprite's centre plus an offset. Flicker
uses simulation time. Lights outside the viewport can still affect visible
pixels, so culling accounts for their reach.

The shader receives the first **15 visible lights** in submission order.
In `Scene2D`, world entities such as torches submit first, followed by
`s.Lights`, then managed lights in creation order. Check
`Renderer.DroppedLights()` in `OnHUD` to diagnose a missing light.

### From world pixels to the window

World coordinates use pixels with positive Y down. The
[camera](engine/camera2D.go) maps them to logical screen pixels.
`PixelSnap` rounds the final translation for drawing, culling and picking
while preserving the camera's smooth position.

The renderer post-processes the world texture into the window, then draws
sparks and the [UI](engine/ui.go) in submission order. This keeps the
dungeon's edge effect off the menus. The [pause menu](internal/dungeon/settings.go) uses
the same [`UIRect`](engine/layout.go) bounds to draw and hit-test each row.
`UITheme` chooses colours. The game decides which rows can be activated.

By default the game stretches to fill the framebuffer.
[`SetIntegerScaling(true)`](engine/presentation.go) centres the largest
whole-number scale that fits, shrinking proportionally below native size.
`Input.Pointer` converts window coordinates through the same display
rectangle, accounting for high-DPI scaling and black bars. Use its logical
coordinates directly for UI or pass them to `Camera2D.ScreenToWorld` for
world interactions. Presses in the bars are ignored.

## Resource ownership

Each [asset cache](engine/assets.go) reads from the game's filesystem and
shares files by path within its own lifetime. A texture and an image for
the same path share a GPU allocation within that cache.

| Owner | Examples | Release point |
| --- | --- | --- |
| `game.Assets` | Hero sheets, music, UI font and atlas images | Game shutdown |
| `game.SceneAssets` | Managed scene images, dungeon strike sound and pickup normal map | After the scene's `Exit` |
| `Scene2D` | Map geometry, registered sprites, lights and cached clips | On exit, including failed setup |
| Manual room or level | Tilemap geometry | Call `Tilemap.Close()` when disposing of the map |
| Renderer | Tracked GPU resources | Before the window is destroyed |

The dungeon retains its maps across visits. Closing a map loaded through
`Assets.LoadTilemap` releases its geometry and leaves the atlas images in
the cache. A map loaded directly with `engine.LoadTilemap` owns its atlas
images too and releases them in `Close`.

## Live editing and verification

Call [`game.WatchAssets()`](engine/watch.go) before loading definitions.
Before drawing, the game checks the working directory at most twice a second,
even when the initial assets came from an embedded filesystem. It watches
[shaders](engine/shader.go), cached images and loaded character and prefab
definitions. Unloading a cache clears its image and definition watches.

Same-size image edits replace pixels in the existing texture. Character
edits preserve position and restart the current clip. Prefab instances
refresh on their next update, retaining Tiled colour overrides. Failed
validation or shader compilation leaves the previous version active.
Changing image dimensions or referenced paths requires a restart. Rebuild
embedded games to include edits in the binary.

The [lighting inspector](engine/lightinspect/inspector.go) installs
`OnInput` and `OnHUD` callbacks in the starter and showcase. It edits the
live light and environment and prints Go setup code for reuse.

The examples also offer two ways to check rendering changes.
[`RunSnapshot`](engine/snapshot.go) runs one tick without polling hardware
input and reads back the framebuffer, including the UI.
[`RunFrameProfile`](engine/profile.go) forces one tick per frame and
measures 120 frames after 30 warm-up frames. See the
[reference frames and profiles](examples/baseline/README.md).

## Where to start making changes

| Goal | Start here |
| --- | --- |
| Build a small standalone scene | [Lantern Garden](starter/main.go) and [packaging instructions](README.md#standalone-starter) |
| Change managed movement or camera tracking | [Showcase](examples/showcase.go) and [character controller](engine/character.go) |
| Time effects to an animation | [Combat example](examples/combat.go) and [clip playback](engine/clip.go) |
| Add a dungeon object | [Object factories](internal/dungeon/factories.go) and [world membership](internal/dungeon/room.go) |
| Change collision behaviour | [Movement](engine/movement.go) and [colliders](engine/collision.go) |
| Change lighting or drawing | [Lighting example](examples/lighting.go) and [renderer](engine/renderer.go) |
| Change what survives a room transition | [Room lifecycle](internal/dungeon/room.go) and [save data](internal/dungeon/save.go) |

The current design makes a few trade-offs. Package-level services make
isolated tests harder. Keeping every room resident simplifies revisits but
increases startup work and memory use as the dungeon grows. The
[dungeon replay](internal/dungeon/demo_test.go) checks that revisiting rooms,
loading saves and starting over preserve the intended state.

See the [README](README.md) for build instructions and controls, the
[engine guide](docs/guide.md) for API examples and the
[profiling notes](docs/performance.md) for benchmarks.
