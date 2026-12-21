# ブラウザで文字グリッドを描く

呼び出し側は文字の配列と色だけを渡します。ページ上の canvas 描画は `display` が行います。

```sh
cd examples/browser-grid
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
GOOS=js GOARCH=wasm go build -o main.wasm .
python3 -m http.server 8080
```

ブラウザで `http://localhost:8080` を開きます。

## 呼び方

配列と色だけを渡す場合:

```go
rows := []string{
	"ASCII",
	"GRID ",
}
colors := [][]frame.RGB{
	{frame.Hex(0x33ddff), frame.Hex(0x33ddff), frame.Hex(0x33ddff), frame.Hex(0x33ddff), frame.Hex(0x33ddff)},
	{frame.Hex(0xffcc33), frame.Hex(0xffcc33), frame.Hex(0xffcc33), frame.Hex(0xffcc33), frame.Hex(0xffffff)},
}
err := display.ShowGrid(rows, colors)
```

- `rows[y]` は 1 行分の文字列です。各行のルーン数は揃えます
- `colors[y][x]` はそのマスの前景色です。`colors` が `nil` なら文字は白です
- 背景は黒です

すでに `*frame.Frame` がある場合（`ConvertImage` の結果など）は、文字と前景色・背景色をそのまま渡せます。

```go
f, err := asciianime.ConvertImage(img, 96, asciianime.WithMode(convert.ModeASCII))
err = display.Show(f)
```

毎フレーム変換するときは `ModeASCII` または `ModeBlock` を使います（既定の `ModeShape` は形照合で重いです）。

ページに `canvas` が無ければ、`display` がグリッドの大きさの canvas を作ります。すでにある canvas には、その大きさに合わせて描きます。

`display.Show` と `display.ShowGrid` はブラウザ専用です。ネイティブでは `display.ErrUnsupported` を返します。配列からフレームを作る `display.Grid` はネイティブでも使えます。

同じ呼び方は `examples/p5go-eye` でも使います。目を描いたあと `capture` と `ConvertImage` でフレームにし、`display.Show(f)` で重ねます。
