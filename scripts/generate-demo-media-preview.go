package main

import (
	"flag"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"
	"path/filepath"
)

func main() {
	output := flag.String("output", "internal/service/media/demo/adas-forward-collision-preview.jpg", "output JPEG path")
	flag.Parse()

	const width, height = 640, 360
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := 0; y < 210; y++ {
		t := float64(y) / 210
		fillRect(img, image.Rect(0, y, width, y+1), color.RGBA{
			R: uint8(65 + 80*t),
			G: uint8(135 + 65*t),
			B: uint8(185 + 35*t),
			A: 255,
		})
	}
	fillRect(img, image.Rect(0, 190, width, 225), color.RGBA{R: 93, G: 119, B: 126, A: 255})
	for x := 0; x < width; x += 42 {
		buildingHeight := 18 + (x/42%4)*8
		fillRect(img, image.Rect(x, 190-buildingHeight, x+32, 210), color.RGBA{R: 58, G: 76, B: 82, A: 255})
	}

	fillTrapezoid(img, 270, 370, 165, 360, color.RGBA{R: 55, G: 61, B: 66, A: 255})
	fillTrapezoid(img, 0, 270, 205, 360, color.RGBA{R: 70, G: 105, B: 70, A: 255})
	fillTrapezoid(img, 370, 640, 205, 360, color.RGBA{R: 70, G: 105, B: 70, A: 255})

	fillTrapezoid(img, 316, 324, 205, 255, color.RGBA{R: 242, G: 242, B: 222, A: 255})
	fillTrapezoid(img, 311, 329, 278, 350, color.RGBA{R: 242, G: 242, B: 222, A: 255})

	fillRect(img, image.Rect(275, 210, 365, 260), color.RGBA{R: 42, G: 52, B: 63, A: 255})
	fillRect(img, image.Rect(286, 198, 354, 220), color.RGBA{R: 69, G: 86, B: 102, A: 255})
	fillRect(img, image.Rect(287, 226, 353, 247), color.RGBA{R: 186, G: 196, B: 198, A: 255})
	fillCircle(img, 291, 260, 12, color.RGBA{R: 25, G: 28, B: 31, A: 255})
	fillCircle(img, 349, 260, 12, color.RGBA{R: 25, G: 28, B: 31, A: 255})
	fillCircle(img, 291, 260, 5, color.RGBA{R: 135, G: 140, B: 142, A: 255})
	fillCircle(img, 349, 260, 5, color.RGBA{R: 135, G: 140, B: 142, A: 255})

	drawFrame(img, image.Rect(252, 181, 388, 282), 4, color.RGBA{R: 220, G: 45, B: 45, A: 255})
	fillRect(img, image.Rect(18, 18, 188, 48), color.RGBA{R: 18, G: 27, B: 33, A: 210})
	fillRect(img, image.Rect(26, 27, 40, 41), color.RGBA{R: 220, G: 45, B: 45, A: 255})
	fillRect(img, image.Rect(48, 29, 176, 39), color.RGBA{R: 220, G: 230, B: 232, A: 255})

	if err := os.MkdirAll(filepath.Dir(*output), 0o755); err != nil {
		panic(err)
	}
	file, err := os.Create(*output)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	if err := jpeg.Encode(file, img, &jpeg.Options{Quality: 90}); err != nil {
		panic(err)
	}
}

func fillRect(img *image.RGBA, rect image.Rectangle, c color.RGBA) {
	draw.Draw(img, rect, &image.Uniform{C: c}, image.Point{}, draw.Src)
}

func fillTrapezoid(img *image.RGBA, topLeft, topRight, topY, bottomY int, c color.RGBA) {
	bottomLeft := 0
	bottomRight := img.Bounds().Dx()
	if topLeft == 0 {
		bottomRight = topRight
	}
	if topRight == img.Bounds().Dx() {
		bottomLeft = topLeft
	}
	for y := topY; y < bottomY; y++ {
		t := float64(y-topY) / float64(bottomY-topY)
		left := int(float64(topLeft) + float64(bottomLeft-topLeft)*t)
		right := int(float64(topRight) + float64(bottomRight-topRight)*t)
		fillRect(img, image.Rect(left, y, right, y+1), c)
	}
}

func fillCircle(img *image.RGBA, cx, cy, radius int, c color.RGBA) {
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				img.SetRGBA(cx+x, cy+y, c)
			}
		}
	}
}

func drawFrame(img *image.RGBA, rect image.Rectangle, thickness int, c color.RGBA) {
	fillRect(img, image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+thickness), c)
	fillRect(img, image.Rect(rect.Min.X, rect.Max.Y-thickness, rect.Max.X, rect.Max.Y), c)
	fillRect(img, image.Rect(rect.Min.X, rect.Min.Y, rect.Min.X+thickness, rect.Max.Y), c)
	fillRect(img, image.Rect(rect.Max.X-thickness, rect.Min.Y, rect.Max.X, rect.Max.Y), c)
}
