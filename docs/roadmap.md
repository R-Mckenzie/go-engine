# Go Game Engine roadmap

Build a lightweight Go engine for 2D pixel art games with dynamic lighting.
Keep OpenGL, GLFW and Tiled, and use a small top-down dungeon crawler to
guide which features become part of the engine.

**Current status** — The 2D API plan has completed Milestones 1–3. Milestone 4
implementation is complete, including Tiled object factories, reusable torch
prefabs, character manifests and the themed pause menu. Manual mouse, keyboard
and gamepad checks remain.

Milestone 5 implementation is complete. It includes live asset editing
for shaders, textures, prefabs and character manifests, a lighting inspector
and the [Lantern Garden starter](../README.md#standalone-starter).
The unpacked starter reproduced an edited light pixel-for-pixel on restart.

Platform and stability work remains open. The independent Milestone 1
developer walkthrough, high-DPI pointer and physical gamepad checks,
crypt draw-order check under load, extended stability session, and Windows
and macOS build and graphics checks are still outstanding.

**Verification** — The graphical smoke test revisits the hall and vault,
checks resource counts, exercises four zoom levels and fights through the
crypt. It reloads a mid-combat save from the sanctum, defeats the Warden
and checks that restarting restores the dungeon. See the
[verification commands](../README.md#verification).

See the [2D API implementation plan](api-plan.md) for the proposed developer-facing API and example migrations.

## Phase 1 — Stabilise the engine

- [x] Move to Go 1.27 and update GLFW, OpenGL bindings, mathgl, go-tiled and x/image.
- [x] Separate fixed 60 Hz updates from drawing, bound catch-up work and enable vsync.
- [x] Advance sprites and animated tiles on the simulation clock.
- [x] Handle window close requests, quick key taps and keyboard focus in text fields.
- [x] Check every tile a collider overlaps and handle exact map boundaries.
- [x] Correct sparse tilemap buffer sizes, draw counts and shader uniform lookups.
- [x] Reuse UI geometry buffers and release tracked GPU resources at shutdown.
- [x] Add regression tests, a desktop smoke test and build instructions.
- [ ] Run an extended session while moving, resizing, typing and switching effects.
      Monitor frame times, memory and GPU resource counts.

**Done when** the demo stays responsive during extended play, resource usage
stabilises and the game exits cleanly.

## Phase 2 — Make gameplay straightforward

Use the hall and vault to test reusable gameplay systems.

- [x] Add a world that updates and draws entities and defers spawning and removal
      until iteration finishes. Start with Go structs and interfaces.
- [x] Add scene entry and exit hooks. Define which assets survive scene changes.
- [x] Cache textures, fonts and sounds behind an asset manager using `fs.FS`.
      Unload scene-owned resources when leaving a room.
- [x] Map keys and mouse buttons to actions such as move, attack and interact.
- [x] Add reusable kinematic movement, wall sliding, collision layers and triggers.
- [x] Read Tiled object layers, named spawn points and custom properties.
      Let games register constructors for pickups, enemies and doors.
- [x] Add camera following, map bounds, zoom and screen-to-world conversion.
- [x] Draw debug overlays for colliders, triggers, entity counts and frame times.

**Done when** the two-room example works through public engine APIs and
repeated room transitions keep resource counts stable.

## Phase 3 — Finish a small dungeon crawler

Keep game rules in the example game. Move reusable behaviour into the engine
when a second use makes the common requirements clear.

- [x] Build a handful of rooms with torchlight, enemies and a final encounter.
- [x] Add player movement, enemy pursuit, melee attacks, health and damage.
- [x] Aim melee swings at the right-click position across camera zoom levels.
      Lock aim at the start of the swing and keep V for facing-based attacks.
- [x] Tie attack timing to animation frames and support one-shot animations.
- [x] Add pickups, inventory, locked doors and level transitions.
- [x] Add victory, defeat and restart.
- [x] Add a pause menu, saving and loading.

**Done when** a player can start a new game, save, resume and reach an ending
without developer tools.

## Phase 4 — Improve performance and presentation

- [x] Record frame times, allocations and draw calls in a busy dungeon room.
      See the [crypt baseline](performance.md#crypt-performance-baseline).
- [x] Add stable render layers and Y-sorting, then batch compatible sprites.
- [x] Cull off-screen sprites and lights and split large tilemaps into chunks.
- [x] Add particles, tweening, camera shake and hit feedback.
- [x] Add flickering lights, emissive textures and shader hot reloading.
- [x] Fix audio pause and stop behaviour, stream music and add separate volume
      controls for music and sound effects.
- [x] Confirm live audio playback in the demo.
- [ ] Verify that overlapping sprites render in the correct order under load
      in the crypt.

The [starting hall measurements](performance.md#starting-hall-performance) show
that culling reduced draw calls from 15 to 10 at 1× zoom and from 15 to 9
at 2×. Allocations fell at both zoom levels. Frame times varied across runs.

**Done when** repeatable measurements show where performance improved and
the reference room renders in the correct order under load.

## Phase 5 — Package and distribute

- [x] Embed release assets and verify the game launches outside the repository
      (hall and crypt profiles on Linux ARM64).
- [x] Add controller bindings and persistent graphics and audio settings.
- [x] Verify save and settings locations on Linux.
- [ ] Verify save and settings locations on Windows and macOS and test with a physical gamepad.
- [x] Build and smoke-test the Linux ARM64 archive (Mesa, hall and crypt).
- [ ] Verify hosted builds and smoke-test Windows and macOS graphics.
- [x] Automate tests and release builds in CI (GitHub Actions workflow added).
- [x] Add [API documentation and runnable examples](../README.md#engine-api-and-examples) for lighting, maps, animation, the managed showcase and combat effects.

**Done when** a player can download a release, launch it on a supported
platform and keep settings and saves between sessions.

## Deferred until a game needs them

A custom level editor, full ECS, rigid-body physics, scripting, multiplayer,
a renderer rewrite and 3D support are outside the first game's scope.
