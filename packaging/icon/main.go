// Command icon gera o ícone do aplicativo (PNG 512x512) e o escreve em stdout.
// Uso: go run ./packaging/icon > icon.png
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
)

const size = 512

func main() {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	blue := color.RGBA{0x25, 0x63, 0xeb, 0xff}
	white := color.RGBA{0xff, 0xff, 0xff, 0xff}
	line := color.RGBA{0x1d, 0x4e, 0xd8, 0xff}

	// fundo azul
	draw.Draw(img, img.Bounds(), &image.Uniform{blue}, image.Point{}, draw.Src)

	// pasta branca: corpo + aba
	draw.Draw(img, image.Rect(112, 168, 400, 360), &image.Uniform{white}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(120, 144, 292, 200), &image.Uniform{white}, image.Point{}, draw.Src)

	// "arquivos ordenados" dentro da pasta
	draw.Draw(img, image.Rect(168, 264, 344, 280), &image.Uniform{line}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(168, 304, 344, 320), &image.Uniform{line}, image.Point{}, draw.Src)

	if err := png.Encode(os.Stdout, img); err != nil {
		os.Exit(1)
	}
}
