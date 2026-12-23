// Package engine runs 2D games with fixed updates, OpenGL rendering and audio.
//
// # Starting a game
//
// Call [Open] on the main thread with a [Config] specifying logical dimensions,
// optional window title, scaling, live reloading and filesystem (defaulting to
// the working directory). Built-in UI font and skin assets are embedded as
// defaults and can be overridden via [Config.UIFont] and [Config.UISkin] or by
// providing res/ProggyClean.ttf and res/ui9slice.png. [CreateGame] and
// [CreateGameFS] remain available as convenience wrappers that panic on error.
// Use one game at a time. The game initializes [Game.Renderer], [Game.Input]
// and [Game.UI] (also mirrored in package variables [Renderer], [Input], [UI]).
//
// For a managed scene, pass [NewScene2D] a setup function and give the
// result to [Game.SetScene]. Call [Game.RunE] to receive setup errors.
// Use [Scene2D.AnimatedSprite] or [Scene2D.SpawnClip] for animated sheets and
// [ManagedSprite.Play], [ManagedSprite.PlayClip] or [ManagedSprite.PlayClipOnce]
// to start playback. Load additional clips, sounds, music and prefabs with
// [Scene2D.LoadClip], [Scene2D.Sound], [Scene2D.Music] and [Scene2D.LoadPrefab].
// Managed objects belong to that entry and expire when the scene exits.
//
// Use [Scene2D.Character] or [Scene2D.LoadCharacter] for an actor with idle
// and run clips. Call [Character.Walk] from OnUpdate with [DefaultMoveActions]
// or your own direction. [Scene2D.Track] and [ManagedLight.AttachTo] accept
// either a [*ManagedSprite] or a [*Character]. Enable [Config.IntegerScaling]
// and Camera2D.PixelSnap for pixel art. Use [Scene2D.AddInput], [Scene2D.AddUpdate],
// [Scene2D.AddAfterUpdate] and [Scene2D.AddHUD] for composable hooks, and
// [Scene2D.Bloom] or [Scene2D.ShowDebug] for built-in bloom and debug outlines.
//
// For a manual scene, pass a [Scene] to [Game.SetScene] before calling [Game.Run]. Update
// receives a fixed 1/60 second step. A draw can follow zero or multiple
// updates. Read one-shot input and advance animations in Update.
//
// Escape quits unless [Config.KeepEscape] or [Game.SetEscapeToQuit](false) is
// set, or a text field has keyboard focus. [Game.RunSnapshot] and
// [Game.RunFrameProfile] also close the game when they finish.
// Enable [Config.WatchAssets] or [Game.WatchAssets] before loading definitions
// for live editing, and [Assets.WatchFile] to reload your own files. Use [Scene2D.SpawnLayer] for object factories and
// [DebugOverlay] for collision outlines. For live lighting tuning, import
// github.com/R-Mckenzie/go-engine/engine/lightinspect.
//
// # Assets and scenes
//
// Load shared images through Game.Assets. For resources needed only while
// a scene is active, load through Game.SceneAssets in Enter. The game
// unloads that cache after Exit. Close tilemaps when their owning scene or
// level is destroyed. [LoadTilemap] owns its atlas images, while maps from
// [Assets.LoadTilemap] share images owned by that cache.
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
