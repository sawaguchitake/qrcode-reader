# QRコードリーダー (Go)

この小さな CLI は画像ファイルから QR コードを読み取り、内容を標準出力に表示します。

ビルドと実行

1. 依存解決

   Go モジュールを使っている場合は通常 `go mod tidy` を実行して依存を取得します。

2. ビルド

   go build -o qrcode-reader

3. 実行

   ./qrcode-reader path/to/image.png

複数のファイルやディレクトリを渡すこともできます。

テスト

   go test ./...
