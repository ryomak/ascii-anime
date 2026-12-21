# ascii-anime 仕様

この文書は、リポジトリの実装に基づく ascii-anime の仕様です。README の使い方説明を補い、何ができて、どう組み立てられているかをまとめます。ここに書いていない機能は実装されていません。

モジュールパスは `github.com/ryomak/ascii-anime`、言語は Go 1.27 です。CLI のバイナリ名は `ascii-anime` です。

## できること

ascii-anime は、色付きのアスキーアニメを扱う Go のライブラリと CLI です。

- 組み込みシーンを 24bit カラーでターミナル再生する
- シーンを `.mp4` / `.gif` / `.webm` / `.mov` / `.txt` / `.ans` に書き出す
- 動画や画像をアスキーアートに変換し、ターミナル再生またはファイル書き出しする
- 同じ処理をライブラリとして他の Go プログラムから呼ぶ
- 自作シーンを関数として渡し、再生や書き出しする

ターミナル再生、テキスト出力（`.txt` / `.ans`）、静止画ファイルの変換だけなら ffmpeg は不要です。動画の書き出しと動画ファイルの変換には `ffmpeg` が PATH にある必要があり、動画の読み込みには `ffprobe` も必要です。無いときは `ffmpeg is not installed` を含むエラーを返します。

## ビルドと実行

```sh
go test ./...
go build -o ascii-anime ./cmd/ascii-anime
go install github.com/ryomak/ascii-anime/cmd/ascii-anime@latest
```

`ffmpeg` が無い環境では、動画を扱うテストはスキップされます。ビルドと、再生・テキスト・静止画のテストは ffmpeg なしで通ります。CI は ffmpeg をインストールしません。

CLI:

```text
ascii-anime list
ascii-anime play <scene> [flags]
ascii-anime render <scene> -o FILE [flags]
ascii-anime convert <input> [-o FILE] [flags]
```

引数なし、`help`、`-h`、`--help` は使い方を出します。未知のコマンドはエラーです。`play` / `render` / `convert` はフラグを位置引数の前後どちらにも置けます。位置引数はちょうど 1 つ必要です。Ctrl-C と SIGTERM でコンテキストがキャンセルされます。

## CLI の既定値と範囲

### play / render

| 項目 | play | render | 範囲 |
|------|------|--------|------|
| 幅 `-w` | 端末の桁数。端末でなければ 80 | 120 | 0〜1000。0 は既定値 |
| 高さ `-h` | 端末の行数から 1 を引いた値。端末でなければ 24 | 40 | 0〜500。0 は既定値 |
| `-fps` | 20 | 20 | 1〜120 |
| `-d` | 0（キャンセルまで） | 10s | 0〜3600 秒。render では 0 不可 |
| `-o` | なし | 必須 | 拡張子で形式が決まる |
| `-scale` | なし | 1 | 1〜8。動画出力のみ |

端末サイズを取るときは、最終行を空けて画面がスクロールしないようにします。

### convert

| 項目 | 既定値 | 範囲 |
|------|--------|------|
| `-o` | なし（端末表示） | 指定時はファイル出力 |
| `-mode` | `shape` | `shape` / `ascii` / `block` / `braille` |
| `-cols` | 端末再生は端末幅、ファイル出力は 120 | 0〜1000 |
| `-rows` | 端末再生は端末高さ、ファイル出力は縦横比から計算 | 0〜500 |
| `-fps` | 元の fps。取れなければ 24。上限 30 | 0〜120。0 は既定の決め方 |
| `-scale` | 1 | 1〜8 |
| `-charset` | `standard` | `standard`、`detailed`、または暗い順の任意文字列 |
| `-bg-level` | 0.5 | 0〜1。`block` では無視 |
| `-mono` / `-invert` / `-no-audio` | オフ | 真偽フラグ |

静止画として扱う拡張子は `.png` `.jpg` `.jpeg` `.bmp` `.webp` `.tif` `.tiff` です。入力と出力が同じファイルなら変換を拒否し、入力を切り詰めません。

ファイル書き出し中、標準エラーが端末なら進捗を出します。スピナー、進捗バー、割合、フレーム数、経過時間、残り時間の目安、処理速度を表示します。端末でなければ進捗は出しません。成功すると `wrote <path>` を標準エラーに出します。

## 出力形式

`anim.Export` は拡張子で出力を選びます。

| 拡張子 | 内容 |
|--------|------|
| `.txt` | 色なしの文字。フレームの区切りはフォームフィードと改行（`\f\n`） |
| `.ans` | ANSI の 24bit カラー。区切りは `.txt` と同じ |
| `.mp4` | H.264（libx264）、yuv420p、CRF 18、`+faststart` |
| `.mov` | H.264（libx264）、yuv420p、CRF 18 |
| `.webm` | VP9（libvpx-vp9）、yuv420p、CRF 30 |
| `.gif` | パレット生成と Sierra ディザ |

動画フレームの画素サイズは、幅が文字数 × 7 × scale、高さが文字数 × 13 × scale です。上限は幅・高さとも 8192 画素です。yuv420p のため、奇数の幅・高さは末尾を切ります。失敗やキャンセルでは、途中まで書いたファイルを削除します。

変換のファイル出力では、入力が動画で `-no-audio` でなければ音声を AAC で引き継ぎます。静止画では音声を付けません。

## 再生

`anim.Play` は代替画面に切り替え、カーソルを隠し、変化したセルだけを差分描画します。終了時に画面を戻します。コンテキストのキャンセルは正常終了として扱い、エラーを返しません。fps は正の値である必要があります。

## フレーム

すべての描画結果は `frame.Frame` です。各セルは文字 `Ch`、前景色 `FG`、背景色 `BG` を持ちます。色は 8bit × 3 の `RGB` です。範囲外への書き込みは無視されます。

ラスタライズ時の 1 文字の大きさは 7×13 画素です。マスクは `glyph` が持ち、`▀` と点字はビットマップフォントに無いため自前で描きます。空白セルのマスクは無しです。

## 組み込みシーン

シーンは `Render(t, w, h)` が同じ引数なら同じフレームを返す純粋な描画です。`t` の単位は秒です。組み込みシーンが置く文字は ASCII の範囲です。

| 名前 | 説明（`list` の表示） | 描いているもの |
|------|----------------------|----------------|
| `aurora` | 湖に映るオーロラと山並み | 星空、3 本のオーロラ、山、水面への反射 |
| `christmas` | 雪の降る夜のクリスマスツリー | 星、雪の地面、段数が見た目の高さに合わせて増えるツリー、電飾、プレゼント、降る雪、`~ Merry Christmas ~` |
| `fireflies` | 月夜の森を舞う蛍 | 月、二重の森、草、蛍の群れ |
| `moonsea` | 流れ星と月光の海 | 月、周期的な流れ星、島影、月光の反射がある海 |
| `warp` | 色とりどりの星の中をワープ | 画面中央へ向かう色付きの星と軌跡 |

`scene.All` は名前順、`scene.Get` は名前で引きます。未知の名前は `unknown scene` を含むエラーです。CLI はこれに `run "ascii-anime list"` を足します。

自作シーンは `scene.Scene` を実装するか、`scene.Func`（ルートでは `asciianime.SceneFunc`）で関数を包み、`PlayScene` / `RenderScene` に渡します。

## 変換モード

元画像は、モードごとの 1 文字あたり画素数に合わせて縮小してからセルにします。文字セルは縦が横の約 2 倍として、行数を決めます。

| モード | 1 文字あたり | 動作 |
|--------|--------------|------|
| `shape` | 4×8 | 印刷可能 ASCII（U+0021〜U+007E）の形と照合し、文字色と背景色の 2 色を当てる。平坦なセルは ` .:-=+*#%@` で明るさを出す。既定 |
| `braille` | 2×4 | Unicode 点字。Bayer の順序ディザ。色はセル平均 |
| `block` | 1×2 | `▀`。前景が上の画素、背景が下の画素 |
| `ascii` | 1×1 | 明るさだけで文字セットから選ぶ古典的な表現 |

`standard` の文字セットは ` .:-=+*#%@`、`detailed` はより長い暗い順の文字列です。カラー時は元の色相を残し、モノクロ時は白（または輝度）にします。背景の明るさの既定は 0.5 です。行単位で並列に変換します。

画像ファイルの端末表示は、代替画面に入らず 1 フレームだけ ANSI 出力します。動画の端末表示はシーン再生と同じく再生ループです。

ライブラリの `ConvertImage` はメモリ上の `image.Image` をフレームにします。静止画ファイルは Go の画像デコーダ（png / jpeg / bmp / webp / tiff）で読みます。動画ファイルのデコードには ffmpeg を使います。

ブラウザでは `capture` が canvas の画素を読み、`display.Show` が `*frame.Frame` を canvas に描きます。文字配列と色だけを渡すときは `display.ShowGrid(rows, colors)` です。`display.Grid` は同じ配列からフレームを作ります。詳細は `examples/browser-grid` にあります。毎フレーム `ConvertImage` するライブ経路では `WithMode(convert.ModeASCII)` または `ModeBlock` を推奨します（既定の `ModeShape` は品質向きで重いです）。

## ライブラリ入口

ルートパッケージ `asciianime` が入口です。

| 関数 | 役割 |
|------|------|
| `Scenes` | 組み込みシーン一覧 |
| `Play` / `PlayScene` | ターミナル再生 |
| `Render` / `RenderScene` | ファイル書き出し。既定 120×40、20fps、10 秒 |
| `Convert` | 動画または画像の変換 |
| `ConvertImage` | メモリ上の画像をフレームへ |
| `IsStill` | 静止画拡張子かどうか |

オプションは `WithSize`、`WithFPS`、`WithDuration`、`WithScale`、`WithCharset`、`WithMode`、`WithMono`、`WithInvert`、`WithBackgroundLevel`、`WithoutAudio`、`WithOutput`、`WithProgress` です。

## パッケージ構成

| パッケージ | 役割 |
|------------|------|
| `asciianime`（ルート） | `Play` / `Render` / `Convert` と Option |
| `cmd/ascii-anime` | CLI |
| `frame` | 色付き文字グリッドと色演算 |
| `scene` | 組み込みシーンと `Scene` |
| `anim` | フレーム列を端末またはファイルへ流す |
| `render` | ANSI、差分描画、プレーンテキスト、画像ラスタライズ |
| `convert` | 画像・動画からアスキーへの変換 |
| `capture` | ブラウザの canvas から画素を読む |
| `display` | 文字グリッドと色をブラウザの canvas に描く |
| `glyph` | 文字の被覆マスク |
| `ffmpeg` | 任意。`ffmpeg` / `ffprobe` の起動。表示サイズは回転メタデータと非正方画素を反映する。バイナリが無いときは `ErrNotFound` |
| `seq` | `iter.Seq2[T, error]` の `Map` / `Take` / `WithContext` / `Collect` |

依存モジュールは `golang.org/x/image` と `golang.org/x/term` です。

## テスト

```sh
go test ./...
go test -run x -bench . ./scene
go test -bench . ./convert
```

シーンは決定性、時間変化、極小・極大サイズ、ASCII のみを確認します。動画テストは ffmpeg が無いとスキップします。ffmpeg が無いこと自体を確かめるテストは PATH から外して実行します。ベンチマークはシーン描画と変換モードにあります。

## このリポジトリに無いもの

- 汎用の GUI、Web UI、ネットワークサーバー（ブラウザでは canvas へのグリッド描画のみ）
- 音声の再生（変換時の音声コピーのみ）
- シーンの対話操作や設定ファイル
- 公式のパッケージマネージャ配布（インストールは `go install`）
