# Tanebi

Tanebiは、コンパイラの仕組みを理解するための小さな静的型付きプログラミング言語です。Goでフロントエンドを実装し、LLVM IRとClangを用いてLinux x86-64 / macOS（Apple Silicon・Intel）向けのネイティブ実行可能ファイルを生成します。

## コンパイルの仕組み

まず小さなCプログラムから、LLVM IR・アセンブリ・オブジェクトファイル・実行可能ファイルへの変換を観察します。

```sh
clang -S -emit-llvm examples/chapter-02/answer.c -o answer.ll
clang -S examples/chapter-02/answer.c -o answer.s
clang -c examples/chapter-02/answer.c -o answer.o
clang examples/chapter-02/answer.c -o answer
./answer
echo $?
```

終了ステータスは42です。

## 言語仕様

- ソースファイルの拡張子: `.tbi`
- 型: `int`（符号付き32ビット整数）、`bool`、`void`（関数の戻り値）
- 変数、四則演算、比較、条件分岐、ループ、関数、標準入出力
- コンパイル先: 実行環境のネイティブ形式（Linux x86-64: ELF64、macOS arm64/x86-64: Mach-O 64-bit）

言語仕様を決め、次の段階からコンパイラを実装します。
