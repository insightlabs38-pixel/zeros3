# Reproduce LR66

Linux amd64 and Go 1.27.0. The pinned engine is closed DF42 cc44a306319c09426a898e357ee615a8e99308fa plus the preferred audit stack through MA114, SHA-256 203a861986bb67fbd8174fd283af2a4a9059200e373297622fa4eb5e40a49cd7. The experiment changes only a local test copy of the served raw XD cache. It does not patch the persistent format, planner/checker, or ZW compile path. The one shared instrumentation wrapper preserves the normal charged size in test stock mode; alternate mode pays the separate conservative outer-wrapper charge. Process memory also includes fixture verification bytes, store and HTTP caches.

Get the CLR raw fixtures using LR64's instructions; LR65's reproduction gives the checked jq, Terser, and ZeroS3 ELF text pair. Fetch the amd64 and arm64 release-tool pairs through the official Go checksum manifest, never executing any acquired corpus files.

    A=/path/to/audit/dot/LR66
    OLD=/path/to/audit/dot/LR65/code/v4
    ROOT=/path/to/local/copy/of/df42/repository
    ENGINE=/path/to/preferred-MA114-zeros3.go
    P=$(mktemp -d)
    mkdir -p "$P"/{v2,v3,v4,inputs}
    bash "$A/code/acquire_go66.sh" "$A/raw/go-sources.tsv" "$A/code/extract_elf65.py" "$P/inputs"
    for v in v2 v3 v4; do
      git -C "$ROOT" archive cc44a306319c09426a898e357ee615a8e99308fa | tar -x -C "$P/$v"
      python3 "$A/code/install66.py" "$ENGINE" "$P/$v/zeros3.go"
      cp "$OLD/"*_test.go "$P/$v/"
      cp "$A/code/"{service66_test.go,instrument66_test.go} "$P/$v/"
    done
    for v in v3 v4; do
      cp "$A/code/direct66_test.go" "$P/$v/"
      cp "$A/code/v3/"*_test.go "$P/$v/"
    done
    python3 "$A/code/attribution66.py" "$P/v4"
    cp "$A/code/v4/"*_test.go "$P/v4/"
    for v in v2 v3 v4; do
      (cd "$P/$v" && gofmt -w zeros3.go *65_test.go *66_test.go)
      (cd "$P/$v" && go test -c -o "$P/lr66-$v.test" .)
    done
    export LR65_RAW=/path/to/LR64/artifacts LR65_FRESH=/path/to/LR65/fresh
    LR66_STORE="$P/store-v2" LR66_PREP_MANAGED=1 LR66_PREP_GO="$P/inputs" "$P/lr66-v2.test" -test.v -test.run '^TestLR66Prepare$'

Use one allowed idle CPU instead of 8. The original proof/screens use the same V2 test-instrumented daemon in all modes. The store is a dedicated local scratch fixture; do not point experiments at an existing store, production service, or external credentials. The independent proof run validates every signed 206 response, Content-Range and returned bytes. Changes in read geometry due to compiled vs ordinary execution are recorded and are not silently called exact.

    bash "$A/code/bench66.sh" "$P" 8 proof
    bash "$A/code/bench66.sh" "$P" 8 screen
    python3 "$A/code/summarize66.py" "$P/screen"
    bash "$A/code/pressure66.sh" "$P" 8 primary
    python3 "$A/code/summarize66.py" "$P/primary"
    python3 "$A/code/cpu66.py" "$P/primary"

To reproduce the default pressure attribution, set LR66_STORE to that store, LR66_GROUP=all, LR66_PHASE=pressure, LR66_REQUESTS=2300, LR66_BASIS=1 and LR66_PROOF_LIMIT=2300. Run V4 once for each of stock, packed, flat, direct-lite and guard-direct at 4 and 16 MiB. Name logs `all-16-pressure-stock-1.log` etc., then run `compare66.py` for the per-request difference table and `summarize-v4-66.py` for cache and decode attribution. Pressure pairs reuse the same frame twice, intentionally driving admissions; this is a synthetic request schedule on real content and real HTTP, not a production trace. CPU totals include the local signing and serving process; attributed elapsed sections are not CPU counters.

The concurrent qualification is V4 `go test -race -v -run '^Test(LR66ConcurrentSigned|LR65(Synthetic|PartialRead)|DF42(Admission|Flight))$' .` with the local fixture, LR66_BASIS=0, LR66_POLICY=direct-lite, and 4 MiB cache. The tests never execute the input binaries.

The paired confirmation uses the same executable and OS/fixture caches in one process, reopens a fresh program cache per mode and rotates stock, A/A and candidates. GC is run before each mode; request-window process CPU excludes store open and input loading. Run `bash code/paired66.sh "$P" 8`, then `python3 code/paired66.py "$P/paired"`. The raw V3 per-process triples at the end of each row are Bash measured user seconds, system seconds and wall seconds; RSS was not measured by Bash.

In the interleaved check, use the V4 source and files except that the two files in code/dual replace/add the instrumentation and comparison tests. Build another test executable; run TestLR66Interleaved with LR66_DUAL set to stock, packed, or direct-lite, for LR66_GROUP=all (16 MiB) and stock (4 MiB). It opens two independent read-only Store instances over the same verified files, alternates which signs/serves each identical request first, and does not share program-cache entries between sides. Per-request CPU sampling adds equal observer work; exclude it from comparisons with V4 absolute CPU or p95. The dual66.py script compares metrics within a process and requires exact successful signed request checks.
