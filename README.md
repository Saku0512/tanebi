# Tanebi

Tanebiは、コンパイラの仕組みを理解するための小さな静的型付きプログラミング言語です。Goでフロントエンドを実装し、LLVM IRとClangを用いてLinux x86-64 / macOS（Apple Silicon・Intel）向けのネイティブ実行可能ファイルを生成します。

## 言語仕様

- ソースファイルの拡張子: `.tbi`
- 型: `int`（符号付き32ビット整数）、`bool`、`void`（関数の戻り値）
- 変数、四則演算、比較、条件分岐、ループ、関数、標準入出力
- コンパイル先: 実行環境のネイティブ形式（Linux x86-64: ELF64、macOS arm64/x86-64: Mach-O 64-bit）

## 第14章: 診断とCLI

Linux x86-64またはmacOS、Go 1.27.1以上、Clang 15以上を用意し、リポジトリのルートで実行します。

```sh
go build -o ./tanebi ./cmd/tanebi
./tanebi examples/chapter-14/sample.tbi -o ./program
./program
```

テスト:

```sh
export LC_ALL=C
go test ./...
```
