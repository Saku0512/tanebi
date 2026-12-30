# Tanebi

Tanebiは、コンパイラの仕組みを理解するための小さな静的型付きプログラミング言語です。Goでフロントエンドを実装し、LLVM IRとClangを用いてLinux x86-64 / macOS（Apple Silicon・Intel）向けのネイティブ実行可能ファイルを生成します。

## 言語仕様

- ソースファイルの拡張子: `.tbi`
- 型: `int`（符号付き32ビット整数）、`bool`、`void`（関数の戻り値）
- 変数、四則演算、比較、条件分岐、ループ、関数、標準入出力
- コンパイル先: 実行環境のネイティブ形式（Linux x86-64: ELF64、macOS arm64/x86-64: Mach-O 64-bit）

## 必要な環境

- Linux x86-64（Ubuntu 24.04 LTS以降、またはWSL2のUbuntu）、macOS 15以降（Apple Silicon・Intel）
- Go 1.27.1以上
- Clang 15以上（LLVMのopaque pointer対応）
- Git、Cコンパイラ・リンク用ツール、file、xxd、grep（Linux: binutils、macOS: Xcode Command Line Tools）

Ubuntuでの準備:

```sh
sudo apt update
sudo apt install -y clang build-essential git binutils file xxd
export LC_ALL=C
```

macOSでの準備（Apple Silicon / Intel 共通）:

```sh
xcode-select --install
```

インストール完了後、`clang --version`、`xcrun --find otool`、`xcrun --find nm`、`file`、`xxd -v` を確認します。macOS標準の `grep` を使用するため通常はHomebrew不要です。`xxd` が見つからない場合のみ [Homebrew](https://brew.sh/ja/) で `brew install vim` を実行し、`xxd -v` を再確認してください。Apple SiliconではRosettaではなくarm64のターミナル、Intel Macではx86_64のターミナルを使用します。

Goは[公式配布ページ](https://go.dev/dl/)からOSとCPUに合った版をインストールし、`go version` と `go env GOOS GOARCH` で確認してください。macOSでは `darwin/arm64` または `darwin/amd64`、Linuxでは `linux/amd64` です。LLVM IRではターゲットを固定せず、Clangがローカル環境に適したターゲットを選択します。

## ビルドと実行

```sh
git clone https://github.com/Saku0512/tanebi.git
cd tanebi
go build -o ./tanebi ./cmd/tanebi
./tanebi examples/chapter-16/sample.tbi -o ./factorial
printf '5\n' | ./factorial
```

実行結果:

```text
Enter a non-negative integer:
factorial:
120
```

## コンパイラの構成

```text
Tanebiソース (.tbi)
  → 字句解析 (Lexer)
  → 構文解析 (Parser / AST)
  → 意味解析・型検査
  → LLVM IR生成
  → LLVM / Clang
  → ネイティブ実行可能ファイル
```

Cランタイムが標準入出力と実行時エラーを担当します。LLVMが最適化と機械語生成を担当します。

## 生成物を観察する

```sh
artifact_dir=$(mktemp -d)
go run ./examples/chapter-16 examples/chapter-16/sample.tbi "$artifact_dir"
ls -1 "$artifact_dir"
printf '5\n' | "$artifact_dir/07-program"
```

トークン、AST、意味解析結果、LLVM IR、アセンブリ、オブジェクトファイル、ネイティブ実行可能ファイル、ELFまたはMach-Oヘッダ・セクション・シンボル・逆アセンブル・16進ダンプを確認できます。

## 章ごとの実装

コミットメッセージは章番号です。GitHubの[コミット履歴](https://github.com/Saku0512/tanebi/commits/main/)から各章の完成時点を確認できます。

| 章 | 内容 |
|---:|---|
| 1 | プログラムが実行される仕組み |
| 2 | コンパイルの工程 |
| 3 | 言語設計 |
| 4 | 最小のLLVM IR |
| 5 | 字句解析 |
| 6 | 構文解析 |
| 7 | 四則演算のコード生成 |
| 8 | 変数 |
| 9 | 意味解析と型検査 |
| 10 | 標準入出力 |
| 11 | 条件分岐 |
| 12 | ループ |
| 13 | 関数 |
| 14 | 診断とCLI |
| 15 | 最適化 |
| 16 | ネイティブ実行形式 |

## テスト

```sh
export LC_ALL=C
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
```
