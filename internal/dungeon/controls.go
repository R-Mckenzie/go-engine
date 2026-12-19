package dungeon

import "github.com/R-Mckenzie/go-engine/engine"

var movement = engine.MoveActions{
	Left: "moveLeft", Right: "moveRight", Up: "moveUp", Down: "moveDown",
}

func bindControls() {
	engine.Input.Bind(movement.Up, engine.KeyW, engine.KeyUp, engine.PadUp)
	engine.Input.Bind(movement.Left, engine.KeyA, engine.KeyLeft, engine.PadLeft)
	engine.Input.Bind(movement.Down, engine.KeyS, engine.KeyDown, engine.PadDown)
	engine.Input.Bind(movement.Right, engine.KeyD, engine.KeyRight, engine.PadRight)
	engine.Input.Bind("playMusic", engine.KeyP)
	engine.Input.Bind("pauseMusic", engine.KeyO)
	engine.Input.Bind("stopMusic", engine.KeyM)
	engine.Input.Bind("attack", engine.KeyV, engine.MouseRight, engine.PadX)
	engine.Input.Bind("menu", engine.KeyTab, engine.PadStart)
	engine.Input.Bind("save", engine.KeyF5, engine.PadLeftBumper)
	engine.Input.Bind("load", engine.KeyF9, engine.PadRightBumper)
	engine.Input.Bind("retry", engine.KeyR, engine.PadA)
	engine.Input.Bind("inventory", engine.KeyI, engine.PadY)
	engine.Input.Bind("toggleShader", engine.KeyC)
	engine.Input.Bind("interact", engine.KeyE, engine.PadA)
	engine.Input.Bind("clickDoor", engine.MouseLeft)
	engine.Input.Bind("confirm", engine.KeyEnter, engine.PadA)
	engine.Input.Bind("cancel", engine.PadB)
	engine.Input.Bind("debug", engine.KeyF3)
	engine.Input.Bind("zoomIn", engine.KeyEqual, engine.KeyKPAdd)
	engine.Input.Bind("zoomOut", engine.KeyMinus, engine.KeyKPSubtract)
	engine.Input.Bind("zoomReset", engine.Key0, engine.KeyKP0)
}
