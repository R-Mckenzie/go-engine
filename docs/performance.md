# Profiling the dungeon

Run these commands from the repository root after installing the
[demo dependencies](../README.md#run-the-demo). See the
[example profiles](../examples/baseline/README.md) for additional workloads.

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
