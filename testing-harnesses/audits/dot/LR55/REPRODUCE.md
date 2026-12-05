# LR55 reproduction

Use DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 for the native header extraction test (single-file Go 1.27). Corpus input file hashes and original byte/location hashes are in raw/physical-headers.tsv. Use input files from LR52/LR53 and the fixture generators in MA91–MA93; source binary files themselves are not republished here. Python 3 and zstandard 0.25.0. Native FSST and OptFSST are pinned in raw/toolchain.tsv; use the official source with licenses, not the two shared objects from my machine.

    export LR55_OUT=/tmp/headers LD_LIBRARY_PATH=.
    export LR52_ASSETS=/path/LR52 LR53_ASSETS=/path/LR53 MA91_ASSETS=/path/MA91
    export MA92_ASSETS=/path/MA92 MA93_ASSETS=/path/MA93
    mkdir -p "$LR55_OUT"
    # In a separate directory containing DF41 zeros3.go and headers_test.go:
    go test -v -run '^TestLR55Headers$' zeros3.go headers_test.go
    git clone https://github.com/cwida/fsst.git fsst
    git -C fsst checkout e638d4cf8c26129d73c242a4127b42b975de5b63
    git clone https://github.com/Hedi-Chehaidar/optfsst.git optfsst
    git -C optfsst checkout be06199760288005e2ebdc11fbd0f087903c0476
    for src in fsst optfsst; do
      define=
      if [ "$src" = optfsst ]; then define=-DOPTFSST_RESEARCH; fi
      c++ -std=c++17 -O3 -fPIC $define -I "$src" -c fsst_wrapper.cpp -o "$src-wrap.o"
      c++ -std=c++17 -O3 -fPIC -I "$src" -c "$src/libfsst.cpp" -o "$src-lib.o"
      c++ -std=c++17 -O1 -fPIC -I "$src" -c "$src/fsst_avx512.cpp" -o "$src-avx.o"
      c++ -shared -o "$src-h55.so" "$src-wrap.o" "$src-lib.o" "$src-avx.o"
      python test_h55.py --lib "./$src-h55.so" -v
    done
    python h55.py "$LR55_OUT" /tmp/lr55-native --fsst ./fsst-h55.so --train > native.tsv
    python h55.py "$LR55_OUT" /tmp/lr55-opt --fsst ./optfsst-h55.so --modes fsst,fsst-point --geometry 64,256 > opt.tsv
    python summarize.py native.tsv native.tsv opt.tsv

Native control directly re-reads every extracted header at each original physical offset before saving. Container verification compares every decoded block to the input sequence, then point access to the matching header for 48 queries per workload. SHA-256 receipts identify source, value and location; CRC for test files detects interrupted writes but is not production authenticity. Data fetches are real local pread operations with instrumented logical amounts. "Cold" means auxiliary payload not cached inside the reader, not physical cache eviction or a cloud network benchmark. Global header and paged dictionary index are loaded on open and priced separately. A truly cold lookup of an unopened file adds that index's bytes and reads; warm pages cap dictionary cache to four pages. Whole-object Zstd is a storage-only comparator and is not credited with one indexed point lookup. Paged unique dictionaries are built over full input on purpose, as the fully charged object codec. Fitted Zstd dictionary tests use only leading third for training and report subsequent headers separately, including entire stored trained table. It is not a cross-file generalization trial.  
