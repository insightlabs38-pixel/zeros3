# LR57 reproduction

Use Go 1.27.0 Linux x86-64, Python 3, C toolchain and libzstd 1.5.7. Third-party dependencies are fixture/benchmark inputs only. Retrieve the exact DF41 source and apply MA96 qualified-df41.patch, verifying the resulting source SHA256 4c94b16f88ccddb400cf09ce2aada26b505cabb7a16ee4ed0fe9e059cab35aa4. Keep one disposable source copy for extraction. Provision the LR54 corpus, MA86 Go Snappy SST, and MA96 assets with those stages' instructions.

    export MA86_ASSETS=/tmp/ma86-assets MA96_ASSETS=/tmp/ma96-assets
    export LR57_S2=/tmp/lr57/raw-s2 LR57_PHYSICAL=/tmp/lr57/physical-s2
    export LR57_CORPUS=/tmp/lr57/corpus LR57_CORRECTIONS=/tmp/lr57/corrections
    mkdir -p "$LR57_S2" "$LR57_PHYSICAL" "$LR57_CORPUS" "$LR57_CORRECTIONS"
    cp /tmp/ma97-assets/s2*.snappy "$LR57_S2/"
    (cd code/holdout && go run . /tmp/lr54/corpus "$LR57_S2") > /tmp/lr57/holdout.tsv
    (cd code/parquet-producer && go run . /tmp/lr54/corpus "$LR57_PHYSICAL") > /tmp/lr57/physical-s2.tsv
    # Put code/extract/*_test.go next to verified MA96 source in disposable directory.
    go test -c -o /tmp/lr57/extract.test zeros3.go *_test.go
    /tmp/lr57/extract.test -test.v -test.run '^TestLR57Extract$' > /tmp/lr57/extract.log
    /tmp/lr57/extract.test -test.v -test.run '^TestLR57PhysicalS2$' > /tmp/lr57/physical.log
    /tmp/lr57/extract.test -test.v -test.run '^TestLR57Corrections$' > /tmp/lr57/corrections.log

Build in code/codec with the following files. Stock comparison, length-conditioned addendum and physical input were timed as separate runs; all rows can also be reproduced in a single union run for byte metrics. Set LR57_MODE_ONLY to a nonempty value only when reproducing just the two conditional-mode columns.

    files="main.go coding.go archive.go price.go zstd.go"
    go build -o /tmp/lr57/run $files
    go vet $files archive_test.go
    go test -v -race -run '^TestLR57Archive$' $files archive_test.go
    go test -run '^$' -fuzz '^FuzzLR57Exact$' -parallel 2 -fuzztime=18s $files archive_test.go
    GOMAXPROCS=1 GOGC=100 /tmp/lr57/run matrix "$LR57_CORPUS" > /tmp/lr57/matrix.tsv
    GOMAXPROCS=1 GOGC=100 /tmp/lr57/run reads "$LR57_CORPUS" /tmp/lr57/read-files > /tmp/lr57/reads.tsv
    GOMAXPROCS=1 GOGC=100 /tmp/lr57/run alloc "$LR57_CORPUS" > /tmp/lr57/alloc.tsv
    /tmp/lr57/run native "$LR57_CORPUS" /tmp/lr57/native

For native correction packing, put each corrections file FAMILY__NAME__ID.bin at native/FAMILY/NAME/correction-ID.bin; no additional wrapper is needed because predictor id and count are encoded. Run LR57_PRICE=/tmp/lr57/native /tmp/lr57/extract.test -test.v -test.run '^TestLR57NativePrice$' and save native-price.log. Run code/measure.py and code/packsummary.py with /tmp/lr57 as path. For replay CPU run extract.test -test.run '^$' -test.bench '^BenchmarkLR57Correction$' -test.benchmem -test.benchtime=70ms, three independent pinned-CPU processes. Each benchmark warms/reuses that process but not the predictor result. Whole body is supplied in memory. Never interpret raw research-coded records as deployable engine format.
