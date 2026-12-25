package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math/rand/v2"
	"runtime"
	"testing"

	xdraw "golang.org/x/image/draw"
)

// noise は、隣どうしの画素が大きく違う画像（縮小の端の丸め・切り詰めの違いが出やすい）。アルファも変わる。
func noise(w, h int) *image.NRGBA {
	rnd := rand.New(rand.NewPCG(1, 2))
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range im.Pix {
		im.Pix[i] = uint8(rnd.UintN(256))
	}
	return im
}

// 帯で縮めても、画素は x/image の CatmullRom（全体を一度に縮める）と 1 つも違わない。
func TestScaleDownMatchesCatmullRom(t *testing.T) {
	src := noise(701, 523)
	convert := func(dst draw.Image) image.Image {
		draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Src)
		return dst
	}
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, src, nil); err != nil {
		t.Fatal(err)
	}
	ycc, err := jpeg.Decode(&jpg)
	if err != nil {
		t.Fatal(err)
	}
	r := src.Bounds()
	palette := color.Palette{color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 90, 255, 128}, color.NRGBA{}, color.NRGBA{250, 250, 250, 255}}
	for name, im := range map[string]image.Image{
		"NRGBA": src, "RGBA": convert(image.NewRGBA(r)), "NRGBA64": convert(image.NewNRGBA64(r)), "Gray": convert(image.NewGray(r)), "Gray16": convert(image.NewGray16(r)),
		"CMYK": convert(image.NewCMYK(r)), "Paletted": convert(image.NewPaletted(r, palette)), "YCbCr": ycc,
		"左上が 0 でない": src.SubImage(image.Rect(13, 7, 690, 500)),
	} {
		b := im.Bounds()
		for _, size := range []image.Point{{240, 179}, {b.Dx() - 1, b.Dy() - 1}, {97, 2}} {
			want, got := image.NewNRGBA(image.Rectangle{Max: size}), image.NewNRGBA(image.Rectangle{Max: size})
			xdraw.CatmullRom.Scale(want, want.Bounds(), im, b, xdraw.Src, nil)
			scaleDown(got, im)
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Errorf("%s を %v に縮めた画素が違います", name, size)
			}
		}
	}
}

// 大きい写真でも、縮小の作業用に、入力の高さに比例する大きなバッファーを取らない（1 枚で API のメモリーを使い切らないように）。
func TestProcessImageMemoryStaysBounded(t *testing.T) {
	raw := encodeJPEG(t, gradient(2401, 2000))
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if _, err := processImage(raw, 10<<20); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	if mb := (after.TotalAlloc - before.TotalAlloc) >> 20; mb > 100 { // 復号と出力の数十 MB を含む。全体を一度に縮めると、これに 146MB が加わる
		t.Errorf("2401×2000 の JPEG 1 枚で %dMB を確保しました（上限 100MB）", mb)
	}
}
