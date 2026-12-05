# Reproduce LR54

Use Go 1.27; Go prototype and file tests are standard library only. Python preprocessing and strong Zstd comparators use PyArrow 21.0.0 and NumPy 2.3.5. Fetch NYC TLC Yellow 2024-02 and Green 2025-01 Parquets (same objects as LR52), and the pre-existing tiny GPT-2 Safetensors from MA84; input SHA receipts are in raw/acquisitions.tsv. Supply those paths to corpus.py. Record-slice hashes exclude upstream NOAA dates outside 1900–2024. Not all upstream sample binaries are redistributed.

    mkdir -p work && cp code/* work/ && cd work
    sh acquire.sh assets
    python corpus.py /path/to/tlc /path/to/gpt2.safetensors assets corpus
    go vet floatblocks.go floatblocks_test.go file_test.go
    go build -o floatblocks floatblocks.go
    GOMAXPROCS=1 GOGC=100 ./floatblocks corpus > go.tsv
    python zstd_baseline.py corpus > zstd.tsv
    python compare.py go.tsv zstd.tsv
    go test -race -count=1 floatblocks.go floatblocks_test.go file_test.go
    go test -run TestWordExtraction -fuzz=FuzzExact -fuzztime=20s floatblocks.go floatblocks_test.go
    GOMAXPROCS=1 go test -count=1 -v -run TestFileReopenRanges floatblocks.go file_test.go
    GOMAXPROCS=1 GOGC=100 go test -run '^$' -bench WriteAndRead -benchtime=25ms -count=3 -cpu=1 floatblocks.go floatblocks_test.go

For host isolation, pin each independent measurement to a distinct allowed core; for A/B comparison run back-to-back with fixed affinity. ReadAt counters are exact logical file bytes; the resident p50 values are local process observations, not actual cold disk, network or authenticated S3 latency. Python Zstd tests supply byte baselines and wrapper-dependent timing, not a matched Go/Rust codec throughput comparison.
