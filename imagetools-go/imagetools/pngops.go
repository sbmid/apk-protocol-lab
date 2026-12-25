package imagetools

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

func transformPNG(input []byte, fn func(color.NRGBA) color.NRGBA) ([]byte, error) {
	img, err := png.Decode(bytes.NewReader(input))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	dst := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dst.SetNRGBA(x, y, fn(color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)))
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func Grayscale(input []byte) ([]byte, error) {
	return transformPNG(input, func(c color.NRGBA) color.NRGBA {
		g := uint8(0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B))
		return color.NRGBA{g, g, g, c.A}
	})
}

func Negate(input []byte) ([]byte, error) {
	return transformPNG(input, func(c color.NRGBA) color.NRGBA {
		return color.NRGBA{255 - c.R, 255 - c.G, 255 - c.B, c.A}
	})
}

func Sepia(input []byte) ([]byte, error) {
	clamp := func(v float64) uint8 {
		if v > 255 {
			return 255
		}
		if v < 0 {
			return 0
		}
		return uint8(v)
	}
	return transformPNG(input, func(c color.NRGBA) color.NRGBA {
		r, g, b := float64(c.R), float64(c.G), float64(c.B)
		return color.NRGBA{
			R: clamp(0.393*r + 0.769*g + 0.189*b),
			G: clamp(0.349*r + 0.686*g + 0.168*b),
			B: clamp(0.272*r + 0.534*g + 0.131*b),
			A: c.A,
		}
	})
}

func Threshold(input []byte, level uint8) ([]byte, error) {
	return transformPNG(input, func(c color.NRGBA) color.NRGBA {
		g := uint8(0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B))
		if g >= level {
			return color.NRGBA{255, 255, 255, c.A}
		}
		return color.NRGBA{0, 0, 0, c.A}
	})
}

func CompressPNG(input []byte) ([]byte, error) {
	img, err := png.Decode(bytes.NewReader(input))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
