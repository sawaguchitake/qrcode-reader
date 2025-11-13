package main

import (
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"
	"path/filepath"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s <image-path> [more...]", filepath.Base(os.Args[0]))
	}
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		os.Exit(2)
	}

	for _, p := range args {
		info, err := os.Stat(p)
		if err != nil {
			log.Printf("パスを開けません: %s: %v", p, err)
			continue
		}

		if info.IsDir() {
			// ディレクトリ配下を再帰的に走査
			err := filepath.Walk(p, func(path string, fi os.FileInfo, err error) error {
				if err != nil {
					return nil
				}
				if fi.IsDir() {
					return nil
				}
				processFile(path)
				return nil
			})
			if err != nil {
				log.Printf("ディレクトリの走査中にエラー: %v", err)
			}
			continue
		}

		processFile(p)
	}
}

func processFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		log.Printf("画像を開けません: %s: %v", path, err)
		return
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		log.Printf("画像のデコードに失敗しました: %s: %v", path, err)
		return
	}

	codes, err := DecodeQRCodeFromImage(img)
	if err != nil {
		log.Printf("QR解析エラー: %s: %v", path, err)
		return
	}

	fmt.Printf("== %s ==\n", path)
	if len(codes) == 0 {
		fmt.Println("  QRコードが見つかりませんでした")
		return
	}
	for i, c := range codes {
		fmt.Printf("  [%d] %s\n", i+1, c)
	}
}
