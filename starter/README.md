# Lantern Garden

Guide a traveller through a moonlit garden and tune the lantern he carries.
The game embeds the map, textures, character definition, UI skin and font.
See [asset credits and licences](ASSETS.md).

## Run the game

Use Go 1.27 or newer, cgo, a C compiler and an OpenGL 4.1 core graphics
session. On Linux install pkg-config and development files for OpenGL, ALSA,
X11, Xcursor, Xinerama, XInput, Xxf86vm and XRandR.

Run the game from the folder containing this README and [main.go](main.go).

```sh
go run . -inspect-light
```

Move with WASD or the arrows. Use F2 to hide or show the panel and Escape
to quit. Run `go run .` for the game alone.

## Keep a lighting edit

1. Click the plus button by Radius or press `=` to widen the light. Use
   Tab to select another row and `-` to decrease a value. Space switches
   ambient lighting. R resets the preview.
2. With the panel open, press G to print Go code to the terminal. Quit.
3. In `lighting` at the bottom of [main.go](main.go), replace everything
   from `s.Environment =` through `lamp.Offset(...)` with the printed
   statements. Keep `return lamp`.
4. Run `go run . -inspect-light` again. The new settings now apply at
   startup and when you press R.

## Edit the garden

In the unpacked project, run `go run . -watch-assets -inspect-light`.
Try changing `speed` in [traveller.json](res/traveller.json), or edit a PNG without
changing its dimensions. Save to preview the change. Restart to load
edits to [garden.tmx](res/garden.tmx), new image paths or changed dimensions.

The source archive includes the engine and shaders alongside the game.
Run `go build -o garden .` (`garden.exe` on Windows) to embed your edits.
The executable runs from any directory without the source tree.
