package main

// Run natively:
//   go run examples/tinytui_mandelbrot.go
//
// Transpile to a shell script:
//   go run . examples/tinytui/tinytui.go examples/tinytui_mandelbrot.go > tinytui_mandelbrot.sh
//
// Run the generated script:
//   bash tinytui_mandelbrot.sh

import "github.com/binzume/gotosh/examples/tinytui"

const mandelbrotScale = 1000

func mandelbrotIterations(cReal, cImag, limit int) int {
	zReal := 0
	zImag := 0
	for iteration := 0; iteration < limit; iteration++ {
		realSquared := zReal * zReal / mandelbrotScale
		imagSquared := zImag * zImag / mandelbrotScale
		if realSquared+imagSquared > 4*mandelbrotScale {
			return iteration
		}
		nextImag := 2*zReal*zImag/mandelbrotScale + cImag
		zReal = realSquared - imagSquared + cReal
		zImag = nextImag
	}
	return limit
}

func mandelbrotColor(iteration, limit int) int {
	if iteration >= limit {
		return tinytui.Default
	}
	band := iteration / 2 % 7
	if band == 0 {
		return tinytui.Red
	} else if band == 1 {
		return tinytui.Yellow
	} else if band == 2 {
		return tinytui.Green
	} else if band == 3 {
		return tinytui.Cyan
	} else if band == 4 {
		return tinytui.Blue
	} else if band == 5 {
		return tinytui.Magenta
	}
	return tinytui.White
}

func main() {
	width, height := tinytui.ConsoleSize()
	if width < 2 || height < 1 {
		return
	}

	const maxIterations = 48
	const imagMin = -1100
	const imagSpan = 2200
	pixelHeight := height * 2
	realSpan := imagSpan * width / pixelHeight
	realCenter := -750
	realMin := realCenter - realSpan/2

	tinytui.ResetColor()
	tinytui.Clear()
	for row := 0; row < height; row++ {
		tinytui.MoveTo(1, row+1)
		upperY := row * 2
		lowerY := upperY + 1
		upperImag := imagMin + upperY*imagSpan/(pixelHeight-1)
		lowerImag := imagMin + lowerY*imagSpan/(pixelHeight-1)
		for column := 0; column < width; column++ {
			real := realMin + column*realSpan/(width-1)
			upperIterations := mandelbrotIterations(real, upperImag, maxIterations)
			lowerIterations := mandelbrotIterations(real, lowerImag, maxIterations)
			upperColor := mandelbrotColor(upperIterations, maxIterations)
			lowerColor := mandelbrotColor(lowerIterations, maxIterations)
			tinytui.PrintHalfBlock(upperColor, lowerColor)
		}
	}
	tinytui.ResetColor()
}
