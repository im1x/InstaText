package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"

	"os"
	"path/filepath"
	"strings"
)

var (
	//go:embed Play-Regular.ttf
	fontBytes []byte

	//go:embed instagram-logo-65.png
	instImgBytes []byte

	instImg image.Image

	fontF font.Face
)

func main() {
	args := os.Args[1:]

	f, err := truetype.Parse(fontBytes)
	if err != nil {
		fmt.Println(err)
	}

	fontF = truetype.NewFace(f, &truetype.Options{Size: 65})

	instImg, _, err = image.Decode(bytes.NewReader(instImgBytes))
	if err != nil {
		panic(err)
	}

	for _, s := range args {
		dir, file := filepath.Split(s)
		fmt.Println(file)

		var instaText = ""
		if strings.Contains(file, "=") {
			instaText = file[:strings.Index(file, "=")]
		} else {
			instaText = strings.TrimSuffix(file, filepath.Ext(file))
		}

		if img, err := TextOnImg(file, instaText); err != nil {
			fmt.Println(err)
		} else {
			if err := Save(img, dir+"!"+file); err != nil {
				fmt.Println(err)
			}
		}

	}
}

func TextOnImg(img, text string) (image.Image, error) {
	bgImage, err := gg.LoadImage(img)
	if err != nil {
		return nil, err
	}
	imgWidth := bgImage.Bounds().Dx()
	imgHeight := bgImage.Bounds().Dy()

	dc := gg.NewContext(imgWidth, imgHeight)
	dc.DrawImage(bgImage, 0, 0)
	dc.SetRGBA(0, 0, 0, 0.3)

	imgW := float64(imgWidth)
	imgH := float64(imgHeight)

	dc.SetFontFace(fontF)
	dc.DrawStringAnchored(text, imgW-10, imgH-10, 1, 0)

	dc.SetRGBA(1, 1, 1, 0.3)
	dc.DrawStringAnchored(text, imgW-15, imgH-15, 1, 0)

	dc.DrawImageAnchored(instImg, imgWidth-(getStringWidthInPixels(text)+22), imgHeight-70, 1, 0)

	return dc.Image(), nil
}

func Save(img image.Image, path string) error {
	if err := gg.SaveJPG(path, img, 90); err != nil {
		return err
	}
	return nil
}

func getStringWidthInPixels(text string) int {
	var width int

	for _, x := range text {
		awidth, ok := fontF.GlyphAdvance(rune(x))
		if !ok {
			fmt.Println(ok)
			return 0
		}
		iwidthf := int(float64(awidth) / 64)
		width += iwidthf
	}

	return width
}
