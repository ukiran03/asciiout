package main

import (
	"fmt"
	"log"

	"github.com/disintegration/imaging"
)

var ImageFile = "testdata/emacs-go.png"

func main() {
	src, err := imaging.Open(ImageFile)
	if err != nil {
		log.Fatalf("failed to laod image: %v", err)
	}
	rect := src.Bounds()
	width, height := rect.Dx(), rect.Dy()

	brightness := make([]float64, width*height)
	luminate(src, brightness, width, height)

	fmt.Println(convertToAscii(brightness, width, true))
}
