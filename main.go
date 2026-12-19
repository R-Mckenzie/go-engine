package main

import (
	"embed"
	"flag"
	"log"
	"os"
	"runtime"
	"runtime/pprof"

	"github.com/R-Mckenzie/go-engine/internal/dungeon"
)

//go:embed res/*.tmx res/atlas.tsx res/*.png res/ProggyClean.ttf res/*.mp3 res/*.json res/*.wav shaders/*.glsl
var gameFiles embed.FS

func main() {
	var opts dungeon.Options
	flag.BoolVar(&opts.ProfileCrypt, "profile-crypt", false, "measure 120 frames in the crypt and exit")
	flag.BoolVar(&opts.ProfileHall, "profile-hall", false, "measure 120 frames in the starting hall and exit")
	flag.Float64Var(&opts.Zoom, "profile-zoom", 1, "camera zoom for the hall profile")
	flag.BoolVar(&opts.Unculled, "profile-unculled", false, "submit the whole hall for a comparison profile")
	flag.BoolVar(&opts.WatchShaders, "watch-shaders", false, "reload changed GLSL files during play")
	flag.BoolVar(&opts.WatchAssets, "watch-assets", false, "reload shaders, textures and JSON definitions during play")
	cpuprofile := flag.String("cpuprofile", "", "write CPU profile to `file`")
	memprofile := flag.String("memprofile", "", "write memory profile to `file`")
	check := flag.Bool("check-assets", false, "check embedded files without a display and exit")
	flag.Parse()
	if *check {
		if err := dungeon.CheckAssets(gameFiles); err != nil {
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
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal("could not start CPU profile: ", err)
		}
		defer pprof.StopCPUProfile()
	}

	dungeon.Run(gameFiles, opts)

	if *memprofile != "" {
		f, err := os.Create(*memprofile)
		if err != nil {
			log.Fatal("could not create memory profile: ", err)
		}
		defer f.Close()
		runtime.GC() // get up-to-date statistics
		if err := pprof.WriteHeapProfile(f); err != nil {
			log.Fatal("could not write memory profile: ", err)
		}
	}
}
