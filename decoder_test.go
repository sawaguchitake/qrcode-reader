package main

import (
	"image"
	"image/color"
	"testing"
)

func TestDecodeEmptyImage(t *testing.T) {
	// 単色の空画像（QRなし）を作ってデコードが空配列を返すことを確認
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	// 塗りつぶし
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.White)
		}
	}

	codes, err := DecodeQRCodeFromImage(img)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	if len(codes) != 0 {
		t.Fatalf("期待: 0, 実際: %d", len(codes))
	}
}
