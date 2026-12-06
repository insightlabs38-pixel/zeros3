# Reproduce LR63

Go 1.27.0, Python 3, Zstandard CLI 1.5.7. The measured source SHA-256 is d265557a625d57f1bc51d57725ca66a97b7f1466cb311ede3b8b01c6f6c50c76, closed DF41 plus the preferred audit stack through MA108. Do not apply the MA109 experimental patch.

    C=/absolute/path/to/LR63
    P=$(mktemp -d)
    mkdir -p "$P"/{capture,delta,artifacts}
    python "$C/code/acquire63.py" "$C/raw/sources.tsv" "$P/holdout"
    for x in capture delta; do cp /path/to/matching/zeros3.go "$P/$x/"; done
    cp "$C/code/"{capture63_test.go,native100_test.go} "$P/capture/"
    cp "$C/code/"{delta63_test.go,store63_test.go} "$P/delta/"
    export MA100_MANAGED="$P/holdout/*.dll" LR63_OUTPUT="$P/artifacts"
    (cd "$P/capture" && go test -v -run '^TestLR63Capture$' zeros3.go *_test.go)
    python "$C/code/price63.py" "$P"
    python "$C/code/retention63.py" "$P"
    (cd "$P/delta" && GOMAXPROCS=1 GOGC=100 go test -v -run '^TestLR63(NativeDelta|StorePrice)$' zeros3.go *_test.go)
    (cd "$P/delta" && go test -race -v -run '^TestLR63NativeDelta$' zeros3.go *_test.go)

Restrict comparative timing to one idle available CPU, previously CPU 8. Python CLI timing includes process starts; it is not the end-to-end gate. Test helper emits real native v3 envelope files under artifacts; compare raw/envelopes.sha256. Native frames' achieved max target span and per-frame basis reads are reported separately. Recover original DLLs via the existing CLR decoder, never execute release binaries.
