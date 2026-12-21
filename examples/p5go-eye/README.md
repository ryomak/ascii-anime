# p5go WASM で目のスケッチをアスキーにする

p5go のスケッチは `GOOS=js GOARCH=wasm` でビルドし、`wasm_exec.js` と p5.js を載せた HTML から実行します。この例は、画面いっぱいの目がカーソルを追い、そのフレームを ascii-anime がアスキーにします。

```sh
cd examples/p5go-eye
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
GOOS=js GOARCH=wasm go build -o main.wasm .
python3 -m http.server 8080
```

ブラウザで `http://localhost:8080` を開きます。

スケッチからの呼び方:

1. `p5go` の `Draw` で目を描く
2. `capture.Query("canvas")` で今のキャンバスを `image.RGBA` にする
3. `asciianime.ConvertImage(img, cols, asciianime.WithMode(convert.ModeASCII))` で `*frame.Frame` にする（ライブでは `ModeASCII` / `ModeBlock` を推奨。既定の `ModeShape` は品質向きで重い）
4. `display.Show(f)` でフレームの文字と色を canvas に描く。文字配列と色だけなら `display.ShowGrid(rows, colors)`

`capture` はブラウザ専用です。動画の変換（ffmpeg）と端末再生は WASM では使えません。シーン描画と、メモリ上の画像の変換は使えます。

p5go Editor が同梱しているのは p5go と Go 1.22 だけです。ascii-anime は Go 1.27 を要求するので、この例は手元の `go build` で動かします。
