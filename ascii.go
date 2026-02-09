package main

import (
	"fmt"
	"math"
	"strings"
)

var (
	AsciiChars = "`^\",:;Il!i~+_-?][}{1)(|\\/tfjrxnuvczXYUJCLQ0OZmwqpdbkhao*#MW&8%B@$"
	Colors     = 255
)

func convertToAscii(brightness []float64, width int, invert bool) string {
	var sb strings.Builder
	for i, br := range brightness {
		var char string
		switch invert {
		case true:
			char = numToAscii(math.Abs(255 - br))
		case false:
			char = numToAscii(br)
		}
		fmt.Fprintf(&sb, "%v%v%v", char, char, char)
		if (i % width) == 0 {
			fmt.Fprintf(&sb, "%v", "\n")
		}
	}
	return sb.String()
}

func numToAscii(b float64) string {
	colorsLen := Colors
	charsLen := len(AsciiChars) - 1
	idx := (float64(charsLen) * b) / float64(colorsLen)
	return string(AsciiChars[int(math.Round(idx))])
}
