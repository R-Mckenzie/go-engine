// Package engine runs 2D games with fixed updates, OpenGL rendering and audio.
//
// # Starting a game
//
// Call [CreateGame] on the main thread for files relative to the working
// directory, or [CreateGameFS] for an embedded filesystem. Both require
// res/ProggyClean.ttf and res/ui9slice.png for the built-in UI.
// Use one game at a time. The game initializes [Renderer], [Input] and [UI].
//
// For a managed scene, pass [NewScene2D] a setup function and give the
// result to [Game.SetScene]. Call [Game.RunE] to receive setup errors.
// Use [Scene2D.AnimatedSprite] for a sheet and [ManagedSprite.Play] to
// start it. The scene updates and draws registered sprites and lights.
// Load additional clips with [Scene2D.LoadClip] during setup. Clips and
// managed objects belong to that entry and expire when the scene exits.
//
// Use [Scene2D.Character] for an actor with idle and run clips. Call
// [Character.Walk] from OnUpdate with [MoveActions.Direction] or your own
// direction. [Scene2D.Track] follows a sprite within the map bounds.
// Enable [Game.SetIntegerScaling] and Camera2D.PixelSnap for pixel art.
//
// For a manual scene, pass a [Scene] to [Game.SetScene] before calling [Game.Run]. Update
// receives a fixed 1/60 second step. A draw can follow zero or multiple
// updates. Read one-shot input and advance animations in Update.
//
// # Assets and scenes
//
// Load shared images through Game.Assets. For resources needed only while
// a scene is active, load through Game.SceneAssets in Enter. The game
// unloads that cache after Exit. Close tilemaps when their owning scene or
// level is destroyed; their atlas images remain owned by the asset cache.
// Keep graphics calls on the game thread.
//
// # Drawing
//
// Start each Draw with Renderer.BeginScene and submit the visible world
// with Renderer.PushItem and Renderer.PushLight. Use a [Sprite] for a single
// image or animation frame and a pointer to a [Tilemap] for a Tiled map.
// World coordinates use pixels with positive Y pointing down. [Camera2D]
// converts between world and logical screen coordinates. Draw screen-space
// labels and controls between UI.Begin and UI.End.
package engine
