//go:build !js

package main

import (
	"flag"
	"image"
	"image/png"
	"log"
	"os"
	"runtime"
	"sync"
)

func main() {
	out := flag.String("out", "trace.png", "output PNG")
	scene := flag.String("scene", "room", "room or lighting")
	width := flag.Int("width", 640, "width in pixels")
	samples := flag.Int("samples", 64, "samples per pixel")
	flag.Parse()
	if *width < 16 || *width > 4096 || *samples < 1 || (*scene != "room" && *scene != "lighting") {
		log.Fatal("invalid scene, width or sample count")
	}
	f := newFilm(makeScene(*scene == "room", 0, .09), *width, *width*9/16, 4)
	var wg sync.WaitGroup
	workers := runtime.GOMAXPROCS(0)
	for i := range workers {
		wg.Go(func() {
			stripe := *f
			for range *samples {
				stripe.samples++
				stripe.rows(i*f.height/workers, (i+1)*f.height/workers)
			}
		})
	}
	wg.Wait()
	f.samples = *samples
	f.resolve()
	file, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	if err = png.Encode(file, &image.RGBA{Pix: f.pixels, Stride: f.width * 4, Rect: image.Rect(0, 0, f.width, f.height)}); err != nil {
		log.Fatal(err)
	}
	if err = file.Close(); err != nil {
		log.Fatal(err)
	}
}
