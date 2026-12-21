# ascii-anime

ターミナルで動く、色付きのアスキーアニメを作る Go の CLI とライブラリです。

![christmas](docs/christmas.gif)

- クリスマスツリーやオーロラなどのシーンを、24bit カラーでターミナルに表示する
- シーンを mp4 / gif / webm / mov、テキスト（`.txt` / `.ans`）に書き出す
- mp4 や画像を渡すと、アスキーアートに変換してターミナルで再生したり、動画に書き出したりする（音声も引き継ぐ）
- 同じ処理を Go のライブラリとして組み込める

仕様の詳細は [docs/specification.md](docs/specification.md) にあります。

## 必要なもの

- Go 1.27 以上
- 動画ファイルの変換と、mp4 / gif / webm / mov への書き出しには `ffmpeg` / `ffprobe`（macOS なら `brew install ffmpeg`）。シーンのターミナル再生、テキスト出力、静止画の変換だけなら不要です。ffmpeg が無い環境で動画を扱うと、その旨のエラーを返します
- 24bit カラー対応のターミナル（iTerm2、WezTerm、Ghostty、Kitty、最近の Terminal.app など）

## インストール

```sh
go install github.com/ryomak/ascii-anime/cmd/ascii-anime@latest
```

ソースからビルドする場合:

```sh
git clone https://github.com/ryomak/ascii-anime.git
cd ascii-anime
go build -o ascii-anime ./cmd/ascii-anime
```

## 使い方

```sh
ascii-anime list                          # シーン一覧
ascii-anime play christmas                # ターミナルで再生（Ctrl-C で終了）
ascii-anime play aurora -fps 30 -d 20s    # 30fps で 20 秒
ascii-anime render moonsea -o moon.mp4 -w 160 -h 50 -d 15s -scale 2
ascii-anime render fireflies -o fireflies.gif -w 80 -h 24 -fps 12 -d 5s
ascii-anime convert input.mp4             # mp4 をアスキーにしてターミナルで再生
ascii-anime convert input.mp4 -o ascii.mp4 -cols 160   # アスキー動画として書き出す（音声付き）
ascii-anime convert input.mp4 -mode braille           # 点字でもっと細かく再生
ascii-anime convert photo.jpg             # 画像は一度だけ表示
```

ファイルに書き出す間は、ターミナルに進捗が出ます（スピナー、進捗バー、割合、経過時間、残り時間の目安、処理速度）。

```
⠸ converting mv.mp4 █████████████████████░░░░░░░  75%  181/240 frames  0:03  ETA 0:01  52.6 fps
```

### シーン

| 名前 | 内容 |
|------|------|
| `christmas` | 雪の降る夜のクリスマスツリー。オーナメントと電飾が点滅する |
| `aurora` | 揺れるオーロラと、それを映す湖と山並み |
| `fireflies` | 月夜の森を舞う蛍 |
| `moonsea` | 流れ星と、月光がきらめく海 |
| `warp` | 色とりどりの星の中をワープ |

### 主なフラグ

`play` / `render`

| フラグ | 既定値 | 意味 |
|--------|--------|------|
| `-w`, `-h` | play: 端末サイズ / render: 120x40 | 文字数での幅と高さ |
| `-fps` | 20 | フレームレート |
| `-d` | play: 無制限 / render: 10s | 長さ |
| `-o` | | 出力先（render のみ。拡張子で形式が決まる） |
| `-scale` | 1 | 動画で 1 文字を何倍に拡大するか |

`convert`

| フラグ | 既定値 | 意味 |
|--------|--------|------|
| `-o` | なし（端末に表示） | 出力先 |
| `-mode` | `shape` | 文字への変換方法（下の表） |
| `-cols` / `-rows` | 端末サイズ / ファイル出力は幅 120 | 文字数。縦横比は元の映像に合わせる |
| `-fps` | 元の fps（最大 30） | フレームレート |
| `-charset` | `standard` | `standard`、`detailed`、または暗い順に並べた任意の文字列 |
| `-bg-level` | 0.5 | 背景に敷く元の色の明るさ。0 で黒、1 で元の明るさ（block では無視） |
| `-mono` / `-invert` | | 白黒にする / 明暗を反転する |
| `-no-audio` | | 音声を引き継がない |

`-mode` の違い:

| モード | 1文字あたり | 向いている場面 |
|--------|-------------|----------------|
| `shape` | 4x8 画素 | 既定。印刷可能な ASCII 文字から形が一番近いものを選び、文字色と背景色の2色を当てる。ファイル出力で `-cols` を大きくすると字幕まで読める。セルごとに字形照合するので、ブラウザの毎フレーム変換や長い動画では重い |
| `braille` | 2x4 点 | 点字で一番細かい。縦長動画をターミナルで見るときなど、文字数が少ないときに強い |
| `block` | 1x2 画素 | `▀` で色を一番忠実に出す（文字は出ない）。ライブ表示でも軽い |
| `ascii` | 1 画素 | 明るさだけで ` .:-=+*#%@` を選ぶ古典的な表現。WASM / リアルタイムではこちら（または `block`）を推奨 |

ターミナルでは画面の文字数が解像度になるので、文字を小さくする（Cmd + `-`）ほど細かくなります。

## ライブラリとして使う

```go
import asciianime "github.com/ryomak/ascii-anime"

ctx := context.Background()

// ターミナルで再生
asciianime.Play(ctx, "christmas")

// 動画に書き出す
asciianime.Render(ctx, "aurora", "aurora.mp4",
	asciianime.WithSize(160, 50), asciianime.WithDuration(15*time.Second))

// mp4 をアスキー動画に変換する
asciianime.Convert(ctx, "input.mp4", "ascii.mp4", asciianime.WithSize(160, 0))

// メモリ上の画像を変換する
f, _ := asciianime.ConvertImage(img, 100)
render.ANSI(os.Stdout, f)

// ブラウザでは文字グリッドと色を canvas に描く（examples/browser-grid）
display.Show(f)
display.ShowGrid(rows, colors)
```

ブラウザ表示の呼び方は [examples/browser-grid/README.md](examples/browser-grid/README.md) にあります。

### 自作のシーン

シーンは「時刻 `t`（秒）とサイズを受け取ってフレームを返す純粋な関数」です。同じ引数なら必ず同じ絵になるので、どの fps でも書き出せて、テストもしやすくなります。

```go
spinner := asciianime.SceneFunc{
	ID: "spinner",
	Fn: func(t float64, w, h int) *frame.Frame {
		f := frame.New(w, h, frame.Blank(frame.Hex(0x101020)))
		ch := []rune(`|/-\`)[int(t*8)%4]
		f.Put(w/2, h/2, ch, frame.HSV(t*120, 0.8, 1))
		return f
	},
}
asciianime.PlayScene(ctx, spinner)
asciianime.RenderScene(ctx, spinner, "spinner.gif", asciianime.WithDuration(3*time.Second))
```

### パッケージ構成

| パッケージ | 役割 |
|------------|------|
| `asciianime`（ルート） | 入口。`Play` / `Render` / `Convert` と Option |
| `frame` | 色付き文字のグリッド（`Frame`、`Cell`、`RGB`） |
| `scene` | 組み込みシーンと `Scene` インターフェース |
| `anim` | フレーム列（`iter.Seq2[*frame.Frame, error]`）を端末やファイルに流す |
| `render` | ANSI 出力（差分描画）、プレーンテキスト、画像へのラスタライズ |
| `convert` | 画像・動画からアスキーへの変換 |
| `capture` | ブラウザの canvas から画素を読む |
| `display` | 文字グリッドと色をブラウザの canvas に描く |
| `ffmpeg` | 任意。ffmpeg / ffprobe のラッパー。動画の変換と書き出しだけが使う |
| `glyph` | 文字の被覆マスク。動画のラスタライズと shape 変換が同じ見た目を使う |
| `seq` | `iter.Seq2[T, error]` 用の generic なヘルパー（`Map`、`Take`、`Collect`） |

## 開発

```sh
go test ./...                       # ffmpeg がなければ動画のテストはスキップされる。静止画・テキスト・再生のテストは走る
go test -run x -bench . ./scene     # シーン描画のベンチマーク
```

`main` への push と、`main` 向けのプルリクエストでは GitHub Actions が `go build ./...` と `go test ./...` を実行します。CI は ffmpeg を入れません。動画テストはランナーに ffmpeg があるときだけ走り、無いときはスキップされます。

脆弱性は公開 Issue ではなく [SECURITY.md](SECURITY.md) の手順で報告してください。

## ライセンス

[MIT License](LICENSE) です。Copyright (c) 2026 ryomak。
