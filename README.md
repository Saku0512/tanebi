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
