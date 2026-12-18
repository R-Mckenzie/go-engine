package main

import (
	"embed"
	"flag"
	"log"
	"os"
	"runtime"
	"runtime/pprof"

	"github.com/R-Mckenzie/go-engine/engine"
)

//go:embed res/*.tmx res/atlas.tsx res/*.png res/ProggyClean.ttf res/*.mp3 shaders/*.glsl
//go:embed "res/3 Dude_Monster/Dude_Monster_Run_6.png" "res/3 Dude_Monster/Dude_Monster_Idle_4.png" "res/3 Dude_Monster/Dude_Monster_Attack1_4.png"
var gameFiles embed.FS

const width, height = 32.0 * 30, 32.0 * 20

var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to `file`")
var memprofile = flag.String("memprofile", "", "write memory profile to `file`")

func main() {
	// Profiling -- only happens if we supply the data
	profileFrames := flag.Bool("profile-crypt", false, "measure 120 frames in the crypt and exit")
	profileHall := flag.Bool("profile-hall", false, "measure 120 frames in the starting hall and exit")
	zoom := flag.Float64("profile-zoom", 1, "camera zoom for the hall profile")
	unculled := flag.Bool("profile-unculled", false, "submit the whole hall for a comparison profile")
	watch := flag.Bool("watch-shaders", false, "reload changed GLSL files during play")
	check := flag.Bool("check-assets", false, "check embedded files without a display and exit")
	flag.Parse()
	if *check {
		if err := checkAssets(); err != nil {
			log.Fatal(err)
		}
		log.Print("Embedded assets OK")
		return
	}
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal("could not create CPU profile: ", err)
		}
		defer f.Close() // error handling omitted for example
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal("could not start CPU profile: ", err)
		}
		defer pprof.StopCPUProfile()
	}

	// ==================================
	// Code for actually running the game
	game := engine.CreateGameFS(width, height, gameFiles)
	if *watch {
		game.WatchShaders()
	}
	rooms := newRooms(game)
	if *profileHall {
		hall := rooms["hall"].(*testScene)
		hall.camera.SetZoom(float32(*zoom))
		game.SetScene(hall)
		log.Printf("Hall zoom %gx, culling %t", hall.camera.Zoom(), !*unculled)
		game.RunFrameProfileWithCulling(!*unculled)
	} else if *profileFrames {
		game.SetScene(rooms["crypt"])
		game.RunFrameProfile()
	} else {
		hall := rooms["hall"].(*testScene)
		hall.restoreSettings()
		game.SetScene(hall)
		game.Run()
	}

	// ==================================

	// profiling
	if *memprofile != "" {
		f, err := os.Create(*memprofile)
		if err != nil {
			log.Fatal("could not create memory profile: ", err)
		}
		defer f.Close() // error handling omitted for example
		runtime.GC()    // get up-to-date statistics
		if err := pprof.WriteHeapProfile(f); err != nil {
			log.Fatal("could not write memory profile: ", err)
		}
	}

}
