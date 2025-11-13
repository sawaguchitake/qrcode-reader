package main

import (
	"image"
	"strings"

	"github.com/liyue201/goqr"
)

// DecodeQRCodeFromImage は imaging.Image や image.Image から QR コードを抽出して
// ペイロード文字列のスライスを返します。
func DecodeQRCodeFromImage(img image.Image) ([]string, error) {
	codes, err := goqr.Recognize(img)
	if err != nil {
		// goqr は QR が見つからない時にエラーを返す実装になっているため
		// そのケースは空スライスとして扱う
		if strings.Contains(err.Error(), "no QR code") || strings.Contains(err.Error(), "no QR code in image") {
			return []string{}, nil
		}
		return nil, err
	}
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		out = append(out, string(c.Payload))
	}
	return out, nil
}
