package tui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	minimumInlineQRWidth = 16
	qrQuietZone          = 4
)

func validQRImage(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	_, err := png.Decode(bytes.NewReader(data))
	return err == nil
}

func renderQRCodeWithin(data []byte, maxWidth, maxRows int) string {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	if bounds, modules, ok := detectQRGrid(img); ok {
		width := modules + qrQuietZone*2
		if width > maxWidth || (width+1)/2 > maxRows {
			return ""
		}
		return renderQRGrid(img, bounds, modules)
	}

	width := min(maxWidth, maxRows*2)
	if width < minimumInlineQRWidth {
		return ""
	}
	return renderQRCode(data, width)
}

func renderQRCode(data []byte, width int) string {
	if len(data) == 0 || width <= 0 {
		return ""
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	bounds := img.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return ""
	}
	width = min(width, bounds.Dx())
	height := max(2, width*bounds.Dy()/bounds.Dx())
	if height%2 != 0 {
		height++
	}

	var out strings.Builder
	for y := 0; y < height; y += 2 {
		if y > 0 {
			out.WriteByte('\n')
		}
		for x := 0; x < width; x++ {
			top := darkPixel(img, bounds.Min.X+x*bounds.Dx()/width, bounds.Min.Y+y*bounds.Dy()/height)
			bottom := darkPixel(img, bounds.Min.X+x*bounds.Dx()/width, bounds.Min.Y+(y+1)*bounds.Dy()/height)
			switch {
			case top && bottom:
				out.WriteRune('█')
			case top:
				out.WriteRune('▀')
			case bottom:
				out.WriteRune('▄')
			default:
				out.WriteByte(' ')
			}
		}
	}
	return styleQRCode(out.String())
}

func detectQRGrid(img image.Image) (image.Rectangle, int, bool) {
	bounds := img.Bounds()
	darkBounds := image.Rectangle{Min: bounds.Max, Max: bounds.Min}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !darkPixel(img, x, y) {
				continue
			}
			darkBounds.Min.X = min(darkBounds.Min.X, x)
			darkBounds.Min.Y = min(darkBounds.Min.Y, y)
			darkBounds.Max.X = max(darkBounds.Max.X, x+1)
			darkBounds.Max.Y = max(darkBounds.Max.Y, y+1)
		}
	}
	if darkBounds.Empty() {
		return image.Rectangle{}, 0, false
	}

	bestModules, bestScore := 0, 0
	for modules := 21; modules <= 177; modules += 4 {
		if darkBounds.Dx()/modules < 2 || darkBounds.Dy()/modules < 2 {
			break
		}
		score := finderScore(img, darkBounds, modules)
		if score > bestScore {
			bestModules, bestScore = modules, score
		}
	}
	return darkBounds, bestModules, bestScore >= 120
}

func finderScore(img image.Image, bounds image.Rectangle, modules int) int {
	score := 0
	for _, origin := range [][2]int{{0, 0}, {modules - 7, 0}, {0, modules - 7}} {
		for row := 0; row < 7; row++ {
			for column := 0; column < 7; column++ {
				x := bounds.Min.X + int((float64(origin[0]+column)+0.5)*float64(bounds.Dx())/float64(modules))
				y := bounds.Min.Y + int((float64(origin[1]+row)+0.5)*float64(bounds.Dy())/float64(modules))
				expected := row == 0 || row == 6 || column == 0 || column == 6 || (row >= 2 && row <= 4 && column >= 2 && column <= 4)
				if darkPixel(img, x, y) == expected {
					score++
				}
			}
		}
	}
	return score
}

func renderQRGrid(img image.Image, bounds image.Rectangle, modules int) string {
	size := modules + qrQuietZone*2
	var out strings.Builder
	for row := 0; row < size; row += 2 {
		if row > 0 {
			out.WriteByte('\n')
		}
		for column := 0; column < size; column++ {
			top := qrModule(img, bounds, modules, column-qrQuietZone, row-qrQuietZone)
			bottom := qrModule(img, bounds, modules, column-qrQuietZone, row+1-qrQuietZone)
			switch {
			case top && bottom:
				out.WriteRune('█')
			case top:
				out.WriteRune('▀')
			case bottom:
				out.WriteRune('▄')
			default:
				out.WriteByte(' ')
			}
		}
	}
	return styleQRCode(out.String())
}

func qrModule(img image.Image, bounds image.Rectangle, modules, column, row int) bool {
	if column < 0 || column >= modules || row < 0 || row >= modules {
		return false
	}
	x := bounds.Min.X + int((float64(column)+0.5)*float64(bounds.Dx())/float64(modules))
	y := bounds.Min.Y + int((float64(row)+0.5)*float64(bounds.Dy())/float64(modules))
	return darkPixel(img, x, y)
}

func styleQRCode(qr string) string {
	return lipgloss.NewStyle().Foreground(color.Black).Background(color.White).Render(qr)
}

func darkPixel(img image.Image, x, y int) bool {
	r, g, b, a := img.At(x, y).RGBA()
	r += 0xffff - a
	g += 0xffff - a
	b += 0xffff - a
	return 299*r+587*g+114*b < 500*0xffff
}
