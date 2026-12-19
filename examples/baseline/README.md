# Milestone 1 reference frames

From the repository root, use a 960 × 640 framebuffer at 1× display scale.
Each capture starts a new game, advances one 16,666,666 ns tick without
hardware input and reads the back buffer after UI rendering. All three
cameras start at (0, 0) with zoom 1. Keep the scene name last.

```sh
go run ./examples -snapshot /tmp/lighting.png lighting
go run ./examples -snapshot /tmp/animation.png animation
go run ./examples -snapshot /tmp/maps.png maps
```

| Frame | What the original scene does manually |
| --- | --- |
| [Lighting](lighting.png) | Load the hall with diffuse and normal atlases. Update tile animations and the sweep angle. Begin a dark scene, submit the map and place the warm light near (739.96, 322.83) at height 70. Close the map on exit. |
| [Animation](animation.png) | Load the run sheet, specify six 32 × 32 cells at 8 FPS, start playback and create a 192 × 192 sprite. Update playback and copy changed frames to the sprite. Begin a lit scene and submit frame 0 at (480, 320). The game cache owns the sheet. |
| [Maps](maps.png) | Load the hall with an explicit atlas and look up the start spawn. Update tiles and handle zoom input. Begin a lit scene, submit the map, project the spawn and draw the label inside a UI pass. Close the map on exit. |

The launcher owns the shared cache in these examples. The managed
[showcase](../showcase.go) delegates atlas and material lookup, map updates,
sprite submission, rendering and cleanup to Scene2D.
Before the sprite was added, its first frame matched the maps reference
outside the 73 × 11 pixel area of the omitted start label at (251, 106).

## Dungeon profiles

Recorded on 2026-12-19 on Apple M1 Pro, Linux arm64, Go 1.27.5,
OpenGL 4.6 Core Mesa 26.3.0-devel (2ca4e495d9), 960 × 640, culling
enabled, vsync requested. Each run used 30 warmup frames and 120 measured
frames with one fixed update per frame. Timing includes presentation.

```sh
go run . -profile-hall
go run . -profile-hall -profile-zoom 2
go run . -profile-crypt
```

| Room | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Hall | 1× | 17.919 | 31.817 | 32.263 | 25.00 | 346.61 | 39079.7 |
| Hall | 2× | 18.479 | 31.525 | 34.633 | 19.00 | 244.57 | 33120.5 |
| Crypt | 1× | 18.223 | 31.186 | 32.337 | 29.38 | 392.34 | 25716.4 |

### Section 4 lighting check

Repeated on 2026-12-19 with the same hardware, software, framebuffer and
profile commands as above. The dungeon uses the legacy falloff path.
All three original example snapshots matched byte for byte.

| Room | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Hall | 1× | 19.037 | 31.440 | 32.756 | 25.00 | 321.23 | 36650.1 |
| Hall | 2× | 17.364 | 19.780 | 32.942 | 19.00 | 244.56 | 33168.7 |
| Crypt | 1× | 17.920 | 30.587 | 32.843 | 29.38 | 405.15 | 26996.1 |
| Hall repeat | 1× | 18.317 | 31.571 | 36.003 | 25.00 | 335.08 | 37981.2 |
| Crypt repeat | 1× | 18.338 | 31.920 | 33.307 | 29.38 | 373.14 | 23923.1 |

Draw counts matched the baseline. The 1× hall mean stayed 0.40–1.12 ms
above baseline across two runs, with similar p95 times. Crypt allocations
varied on either side of baseline. These short runs include presentation
and do not isolate shader cost.

### Managed animation and showcase

On 2026-12-19 the same desktop and settings produced the following results
after adding managed animation. Profile the animated hero under its lantern
with `go run ./examples -profile showcase`. The showcase runs a different
scene from the dungeon profiles and has no pre-migration timing baseline.

| Scene | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Showcase | 1× | 16.671 | 17.404 | 17.878 | 10.00 | 95.73 | 39881.7 |
| Hall | 1× | 18.060 | 31.441 | 32.966 | 25.00 | 316.43 | 36188.3 |
| Hall | 2× | 17.342 | 19.736 | 32.267 | 19.00 | 244.57 | 33170.3 |
| Crypt | 1× | 19.168 | 32.607 | 35.084 | 29.38 | 376.33 | 24229.5 |

All three manual snapshots matched byte for byte. Dungeon draw counts were
unchanged. Relative to the original profiles, mean times changed by +0.141 ms
in the hall, −1.137 ms at 2× and +0.945 ms in the crypt. The dungeon still
uses manual animation. These timings include presentation.

### Milestone 2 viewport checks

On 2026-12-19 the same M1 Pro desktop, Mesa build and 960 × 640 settings
produced the following dungeon profiles with default stretching. All three
manual snapshots matched byte for byte. Draw counts stayed unchanged.

| Room | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Hall | 1× | 19.600 | 31.825 | 33.318 | 25.00 | 346.64 | 39128.9 |
| Hall repeat | 1× | 17.903 | 31.437 | 32.775 | 25.00 | 346.57 | 39080.8 |
| Hall | 2× | 17.887 | 31.287 | 32.651 | 19.00 | 276.57 | 36240.8 |
| Hall repeat | 2× | 16.812 | 17.701 | 31.852 | 19.00 | 276.62 | 36288.1 |
| Crypt | 1× | 18.605 | 31.517 | 32.613 | 29.38 | 405.20 | 27038.9 |
| Crypt repeat | 1× | 18.606 | 32.048 | 33.174 | 29.38 | 405.14 | 26992.9 |

The 2× hall used about 32 more allocations per frame than the recorded
milestone 1 baseline. A temporary build of the same working tree with the
previous viewport and input code measured 276.62 and 276.63 allocations
per frame, reproducing the increase. Its mean times were 18.340 and
18.330 ms. The source of the earlier allocation change remains open.

### Milestone 2 playable showcase

On 2026-12-19 the same desktop and 960 × 640 settings produced these
results. The showcase now starts at 2× zoom and the hero stays idle during
profiling. The smaller visible area changes the number of map chunks drawn.

| Scene | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Showcase | 2× | 17.364 | 19.264 | 33.383 | 4.00 | 73.95 | 20452.8 |
| Hall | 1× | 18.751 | 31.531 | 35.879 | 25.00 | 346.68 | 39175.6 |
| Hall | 2× | 17.780 | 31.308 | 32.665 | 19.00 | 276.62 | 36287.0 |
| Crypt | 1× | 17.366 | 18.580 | 32.488 | 29.38 | 405.21 | 27040.2 |

Dungeon draw counts matched the viewport checks and allocations stayed
within 0.12 per frame. All three manual snapshots matched byte for byte.

### Milestone 2 dungeon trial

On 2026-12-19, the same Apple M1 Pro desktop at 960 × 640 with Mesa
26.3.0-devel ran the dungeon with the shared sword clip and Torch preset.

| Room | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Hall | 1× | 17.091 | 18.060 | 31.293 | 25.00 | 314.61 | 36056.1 |
| Hall | 2× | 16.818 | 17.920 | 31.845 | 19.00 | 260.14 | 34746.9 |
| Crypt | 1× | 17.075 | 18.007 | 33.393 | 29.38 | 379.27 | 24510.4 |

Draw counts matched the previous runs. All three runs measured fewer
allocations per frame. These single runs cannot establish the cause.
Lighting, animation and maps reference PNGs matched byte for byte.
Those examples do not capture the dungeon's new torch lighting.

### Milestone 3 effects

Recorded on 2026-12-19 on the same Apple M1 Pro desktop with Mesa
26.3.0-devel at 960 × 640. The combat profile is idle at 4× zoom.

| Scene | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Hall | 1× | 17.920 | 31.434 | 32.482 | 25.00 | 194.36 | 35483.9 |
| Hall | 2× | 18.622 | 31.625 | 33.900 | 19.00 | 145.55 | 32134.8 |
| Crypt | 1× | 19.321 | 32.583 | 33.882 | 29.38 | 230.78 | 23192.8 |
| Combat | 4× | 19.876 | 32.949 | 34.277 | 9.00 | 64.08 | 28615.9 |

The first three profiles measured 351.56, 279.56 and 410.14 allocations
per frame before moving GL uniform name conversion to cache misses.
Dungeon draw counts matched milestone 2. All three original example PNGs
matched byte for byte.

The [GPU comparison](../../engine/postprocess_test.go) renders the same
fixed dusk hall with a lantern and measures each full-screen pass separately
using the median of 51 OpenGL elapsed-time queries. Changed pixels compare
RGB against the exposure-only output before UI rendering.

| Pass | GPU ms | Pixels changed out of 614,400 |
| --- | ---: | ---: |
| Exposure only | 0.037 | 0 |
| Warm colour grade | 0.038 | 614,400 |
| Vignette | 0.039 | 510,869 |
| 25-sample bloom | 0.151 | 15,870 |

The grade and vignette affect most of the frame, including unlit floor.
Bloom costs roughly four times the baseline pass in this implementation.
Keep all three experimental until a scene calls for them.

Frame times rose relative to the milestone 2 dungeon trial. A temporary
Go overlay removed the sprite effect uniform upload and fragment operations
while keeping the cache fix. Two 1× runs per build in control, current,
current, control order measured 18.895 and 19.305 ms in the crypt for the
control versus 18.900 and 18.475 ms with effects enabled. Hall means were
18.469 and 19.303 ms versus 17.372 and 18.623 ms. Both builds showed slow
frames. The comparison found no consistent slowdown from the sprite shader.

### Milestone 4 object layers

Recorded on 2026-12-19 on the Apple M1 Pro with Mesa 26.3.0-devel at
960 × 640. These scenes leave the new classes disabled. Draw counts
matched milestone 3 in all three runs.

| Scene | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Hall | 1× | 16.947 | 17.967 | 31.335 | 25.00 | 185.63 | 34686.5 |
| Hall | 2× | 17.236 | 19.396 | 31.291 | 19.00 | 151.68 | 32723.6 |
| Crypt | 1× | 17.650 | 30.469 | 33.524 | 29.38 | 222.28 | 22419.0 |

### Milestone 4 torch prefab

The same 960 × 640 scenes on the Apple M1 Pro with Mesa 26.3.0-devel
on 2026-12-19 now include animated flames, embers and one audio loop.

| Scene | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Hall | 1× | 18.346 | 31.306 | 35.275 | 29.00 | 210.79 | 49792.8 |
| Hall | 2× | 16.943 | 18.235 | 32.531 | 21.00 | 160.56 | 45932.3 |
| Crypt | 1× | 18.898 | 32.008 | 33.676 | 35.38 | 259.58 | 38621.7 |

Each visible flame adds one sprite draw and one spark batch. Skipping
offscreen particles reduced hall draws at 2× from 22 to 21. A temporary
Go overlay disabled fire audio in the 1× hall while retaining the same
29 draws. It measured 17.111 ms mean, 18.287 ms p95, 207.62 allocations
and 35933.7 bytes per frame. The profiler counts all goroutines including
audio. A single comparison cannot establish a timing trend.

### Milestone 4 pause menu

On 2026-12-19 the Apple M1 Pro ran the same 960 × 640 profiles with Mesa
26.3.0-devel. Each run covers 120 frames of gameplay with the menu closed.

| Scene | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Hall | 1× | 18.325 | 31.622 | 35.248 | 29.00 | 218.50 | 50297.8 |
| Hall | 2× | 18.336 | 31.508 | 33.404 | 21.00 | 192.90 | 49931.3 |
| Hall repeat | 2× | 17.897 | 31.602 | 33.088 | 21.00 | 192.78 | 49537.9 |
| Crypt | 1× | 18.895 | 31.670 | 34.947 | 35.38 | 291.62 | 41725.2 |

Draw counts matched the torch baseline. Higher p95 frame times and
allocation counts at 2× persisted on repeat. These profiles skip the
pause menu drawing path, so the cause remains open.

### Milestone 5 asset watching

Apple M1 Pro, Mesa 26.3.0-devel, 960 × 640, 2026-12-19. Each 120-frame
profile ran with `-watch-assets` and no manual edits during the run. Dungeon
draw counts matched the previous profiles. These timings include polling
and the initial UI skin refresh. They exclude the cost of editing a definition
or replacing a large texture during play.

| Scene | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Hall | 1× | 18.332 | 32.953 | 34.006 | 29.00 | 218.92 | 51628.7 |
| Hall | 2× | 17.918 | 32.104 | 34.155 | 21.00 | 166.21 | 48344.4 |
| Crypt | 1× | 18.750 | 31.823 | 35.906 | 35.38 | 264.66 | 39779.3 |
| Showcase | 2× | 18.055 | 30.795 | 33.436 | 4.00 | 20.29 | 17865.5 |

### Milestone 5 lighting inspector

Apple M1 Pro, Mesa 26.3.0-devel, 960 × 640, 2026-12-19. The two 120-frame
showcase runs used the same starting light and camera without asset watching.

| Panel | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Disabled | 2× | 17.498 | 19.460 | 32.508 | 4.00 | 49.89 | 20070.2 |
| Visible | 2× | 18.339 | 31.613 | 34.195 | 77.00 | 694.80 | 64516.1 |

The optional panel submits text, button backgrounds and symbols through
the immediate-mode UI. Leave `-inspect-light` off for gameplay profiles.
The restart test hides the panel before comparing the exported lighting.

### Milestone 5 standalone starter

On 2026-12-19 the [unpacked starter](../../starter/README.md) built outside
the checkout with Go 1.27.5 on Linux arm64, Apple M1 Pro, Mesa 26.3.0-devel.
The [first frame](garden.png) shows a 960 × 640 framebuffer at 4× camera
zoom. Run `python3 scripts/package_starter.py --render` to build the ZIP
and [check both panel states](../../starter/main_test.go) with an empty
working directory.

For a separate restart check, a temporary test drove the inspector's key
handler in a fresh extraction with Go workspaces and module downloads
disabled. The preview used radius 95, intensity 0.95, flicker 0.02,
RGB (250, 183, 102) and offset (10, −3). After G and F2, the first fixed
tick differed from the default. Replacing the body above `return lamp`
with the printed statements and rebuilding reproduced the preview exactly.
Both RGBA buffers had SHA-256
`8b1453048655da4a7fa07d84d014ae4fd6668daeea35ee290d36a3352657446f`.

The same machine ran the usual 120-frame dungeon profiles at 960 × 640
with watching disabled. Draw counts matched the previous milestone.

| Scene | Zoom | Mean ms | p95 ms | Max ms | Draws/frame | Allocs/frame | Bytes/frame |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Hall | 1× | 17.777 | 31.634 | 33.872 | 29.00 | 210.64 | 49160.9 |
| Hall | 2× | 20.001 | 33.163 | 34.558 | 21.00 | 161.06 | 47834.7 |
| Crypt | 1× | 18.196 | 31.989 | 34.083 | 35.38 | 286.17 | 40898.6 |
