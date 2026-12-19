# Go Game Engine

[![Go Reference](https://pkg.go.dev/badge/github.com/R-Mckenzie/go-engine/engine.svg)](https://pkg.go.dev/github.com/R-Mckenzie/go-engine/engine)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A lightweight 2D Go game engine with normal-mapped lighting, sprite animation,
Tiled maps, post-processing, keyboard/mouse/gamepad input, UI widgets and audio.

Start a new game from the [quickstart](#quickstart) below, copy the
[Lantern Garden starter](#standalone-starter), try a
[single feature](#engine-api-and-examples), or play the
[included dungeon demo](#run-the-demo).

## Quickstart

Create a new Go module and pull the engine:

```sh
mkdir my-game && cd my-game
go mod init my-game
go get github.com/R-Mckenzie/go-engine/engine
```

Save this as `main.go` (no external asset files needed — default UI font and
skin are embedded):

```go
package main

import (
	"log"
	"runtime"

	"github.com/R-Mckenzie/go-engine/engine"
)

func init() { runtime.LockOSThread() }

func main() {
	game, err := engine.Open(engine.Config{
		Width:          960,
		Height:         640,
		Title:          "My Game",
		IntegerScaling: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
		s.Environment = engine.Dusk()
		s.OnHUD = func() {
			engine.UI.CenterLabelIn(s.Screen(), "Hello, world!", 32, engine.HexAlpha(0xf7f1db, 1))
		}
		return nil
	}))
	if err := game.RunE(); err != nil {
		log.Fatal(err)
	}
}
```

Run it with `go run .`. To tune lighting interactively in your own game, import
`github.com/R-Mckenzie/go-engine/engine/lightinspect` and call
`lightinspect.Open(s, lamp)` inside your scene setup.

### Prerequisites

Use **Go 1.27 or newer** with cgo enabled, a C compiler and an **OpenGL 4.1 core**
graphics context. Games using audio also require audio output.

- **macOS:** Install the Xcode Command Line Tools:
  ```sh
  xcode-select --install
  ```
- **Windows:** Install a MinGW-w64 C compiler on `PATH` (for example via [MSYS2](https://www.msys2.org/) with `pacman -S mingw-w64-ucrt-x86_64-gcc`).
- **Linux (Debian / Ubuntu):**
  ```sh
  sudo apt-get install -y pkg-config libgl1-mesa-dev libasound2-dev \
    libx11-dev libxcursor-dev libxinerama-dev libxi-dev libxrandr-dev libxxf86vm-dev
  ```
- **Linux (Fedora):**
  ```sh
  sudo dnf install -y pkgconf-pkg-config mesa-libGL-devel alsa-lib-devel \
    libX11-devel libXcursor-devel libXinerama-devel libXi-devel libXrandr-devel libXxf86vm-devel
  ```
- **Linux (Arch):**
  ```sh
  sudo pacman -S --needed pkgconf mesa alsa-lib \
    libx11 libxcursor libxinerama libxi libxrandr libxxf86vm
  ```

## Standalone starter

Run `go run ./starter -inspect-light` to guide a traveller through
[Lantern Garden](starter/main.go). Use WASD or the arrows to move,
adjust the light with the panel and press G to print the Go settings.
The [starter guide](starter/README.md) shows where to paste them.

The starter uses the public [`engine/lightinspect`](engine/lightinspect/inspector.go)
package, so you can also import `github.com/R-Mckenzie/go-engine/engine/lightinspect`
directly in any external game.

For a separate copyable project, unpack `lantern-garden.zip` from a release or
CI artifact, or build it with Python 3.9+ from the repository root:

```sh
python3 scripts/package_starter.py --render
```

The script builds a temporary copy of the unpacked project and checks
that the scene and panel render from an empty directory. Omit `--render`
without a display. Extract `dist/lantern-garden.zip` into a new folder,
then run `go run . -watch-assets -inspect-light` there. The archive
includes the engine source, shaders, module files, `LICENSE` and the starter's
[own assets and licences](starter/ASSETS.md). No dungeon files are required.

## Engine API and examples

Run these scenes from the repository root. Each reads files from `res/`.
Press Escape to quit. Add `-profile` before the scene name to measure 120
frames and exit automatically.

| Command | What to try |
| --- | --- |
| `go run ./examples combat` | [Sword practice](examples/combat.go). Space strikes, P pauses, M toggles motion, F toggles flashes and T changes lighting. |
| `go run ./examples showcase` | Walk through the [managed hall](examples/showcase.go) with WASD, arrow keys, the D-pad or left stick. Space switches between dusk and neutral lighting. |
| `go run ./examples -inspect-light showcase` | [Tune the lantern](docs/guide.md#lighting-inspector) and press G to print the Go settings. |
| `go run ./examples lighting` | Hold Space to remove the [moving point light](examples/lighting.go) and compare ambient lighting. |
| `go run ./examples maps` | Press Space to zoom in on the [Tiled spawn point](examples/maps.go). The marker stays the same size. |
| `go run ./examples emission` | Compare [animated torches](examples/emission.go) with emission off, at 40% and at 100%. Press Space to remove ambient light and isolate the [flame map](res/torch_e.png). Press B to toggle bloom. |
| `go run ./examples animation` | Press Space to freeze the [six-frame run cycle](examples/animation.go). Press again to restart it. |

The [engine guide](docs/guide.md) covers [scene setup](docs/guide.md#scene-setup),
[characters](docs/guide.md#movement-and-camera-tracking),
[Tiled maps](docs/guide.md#tiled-gameplay-objects) and
[lighting](docs/guide.md#lighting-and-live-shader-editing).
Run `go doc -all ./engine` for the full API reference.

## Project layout

| Location | What lives here |
| --- | --- |
| [engine/](engine/) | Reusable Go package, built-in shaders and embedded default UI assets |
| [engine/lightinspect/](engine/lightinspect/) | Optional lighting inspector panel for `Scene2D` games |
| [main.go](main.go) | Dungeon launcher, command-line flags and embedded files |
| [internal/dungeon/](internal/dungeon/) | Room lifecycle, player, combat, UI, saves and settings |
| [res/](res/) and [shaders/](shaders/) | Dungeon assets, shared example resources and custom shaders |
| [examples/](examples/) | Runnable scenes and [reference frames](examples/baseline/README.md) |
| [starter/](starter/) | Self-contained Lantern Garden game with its own assets |
| [docs/](docs/) | Engine guide, profiling notes and development plans |
| [scripts/](scripts/) | Release and starter packaging |
| [LICENSE](LICENSE) | MIT License covering the engine source code |

Read the [engine guide](docs/guide.md) for API examples and the
[architecture walkthrough](ARCHITECTURE.md) for how the pieces fit together.
See the [roadmap](docs/roadmap.md) for project status.

## Run the demo

Run these commands from the repository root (see [prerequisites](#prerequisites)
for OS packages).

```sh
go mod download
go run .
```

To build a standalone executable, run `go build -o go-engine .`. The binary
includes the game assets and shaders and runs from any directory. Rebuild
after editing assets. For [live editing](docs/guide.md#live-asset-editing), launch from the repository
root with `-watch-assets`.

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

## Release builds

With the build dependencies above and Python 3.9 or newer, run the following
from the repository root on the target platform.

```sh
python3 scripts/package.py --render
```

On Windows use `python` with a MinGW-w64 C compiler on PATH. Omit
`--render` on machines without a display. The script builds the native
executable, bundles it with `LICENSE`, the font licence, README and guides, and runs the unpacked binary
from an empty directory. Every build runs `-check-assets` to load all four
maps, check spawn points and asset references, validate the torch prefab,
decode PNGs, fonts and audio, and check for empty files. With `--render`, both the
hall and crypt must also finish their 120-frame profiles.

Look in `dist/` for a Windows ZIP or a Linux/macOS tar.gz and its SHA-256
checksum. For example, on Linux run `sha256sum -c *.sha256` inside `dist/`.
Extract the archive and launch `go-engine` or `go-engine.exe`.

The [Test and package workflow](.github/workflows/ci.yml) runs on pushes,
pull requests and manual dispatches. Each successful platform job uploads
its archive and checksum as a workflow artifact. Linux also runs the race
detector, runs the opt-in tests with an ALSA null device and profiles all six
examples under Xvfb with Mesa. Pushing a `v*` tag triggers the
[Release workflow](.github/workflows/release.yml) to publish a GitHub Release
with the packaged binaries and `lantern-garden.zip`. Verify graphics on Windows
and macOS by running the unpacked executable with `-profile-hall` and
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
GO_ENGINE_DEMO=1 go test -run '^(TestStarterGPU|TestInspectorGPU|TestDemo|TestAssetGPU|TestDebugGPU)$' -count=1 -timeout 45s -p 1 -v ./...
```

See [profiling the dungeon](docs/performance.md) for the hall and crypt
benchmarks, and the [API plan](docs/api-plan.md) for milestone checks.

## License

The engine source code is licensed under the [MIT License](LICENSE).

- The embedded Proggy Clean UI font is distributed under its [MIT notice](engine/assets/ProggyClean-LICENSE.txt).
- The Lantern Garden starter assets have their own credits and licences in [starter/ASSETS.md](starter/ASSETS.md).
- Assets under `res/` belong to the included dungeon demo and examples.

[Lighting demo video](https://github.com/R-Mckenzie/go-engine/assets/37301641/d0d26c15-14c0-4441-8297-9f6f11df8da3)
