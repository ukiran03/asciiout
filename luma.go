package main

import (
	"image"

	"github.com/disintegration/imaging"
)

func luminate(src image.Image, dst []float64, width, height int) {
	// imaging.Clone ensures a contiguous NRGBA memory layout (4 bytes per pixel).
	img := imaging.Clone(src)

	// Stride is the byte-distance between the start of row Y and row Y+1.
	// This may include extra padding bytes for memory alignment.
	stride := img.Stride
	pix := img.Pix // The raw underlying byte buffer (R, G, B, A, R, G, B, A...)

	for y := range height {
		for x := range width {
			// Source Index: (y * stride) finds the row, (x * 4) finds the pixel.
			// We read 3 consecutive bytes for R, G, and B.
			srcIdx := y*stride + x*4
			R := float64(pix[srcIdx])
			G := float64(pix[srcIdx+1])
			B := float64(pix[srcIdx+2])

			// Destination Index: Row-major order (y * width + x).
			// Unlike 'pix', this has no alpha bytes or stride padding.
			dst[y*width+x] = calcLuma(R, G, B)
		}
	}
}

// calcLuma calculates the luminance of a color
func calcLuma(R, G, B float64) float64 {
	// calculate luminance (Wikipedia: Rec. 601)
	return (0.299 * R) + (0.587 * G) + (0.114 * B)
}
