# Reproduce MA114

Go 1.27.0, Linux amd64. The pinned audited input is SHA-256 2d73ea4efbaaf4a0784bc7f3b82fd0e64e05506e8b23bb09acb738d8b5845799 (closed DF42 plus preferred audit stack through MA113 capacity). The integrated candidate is 203a861986bb67fbd8174fd283af2a4a9059200e373297622fa4eb5e40a49cd7. Apply patches in the archived audit order. Patch files here are **each against the same MA113 input**, not sequential. Do not apply the alternatives atop preferred.

Use LR64's receipts and extraction instructions to acquire the thirteen official release DLLs. The preferred qualification adds MA100's three CLR test fixtures and two early NuGet assets. The complete native wire suite also includes eleven DEX sources through LR61. Verify SHA against each acquisition receipt and never execute the fixtures.

    A=/path/to/audit/dot/MA114
    P=$(mktemp -d)
    CURRENT=/path/to/ma113-capacity-zeros3.go
    mkdir -p "$P/tools"
    cp "$A/code/"* "$P/tools/"
    python3 "$A/code/design114.py" "$CURRENT" "$P"
    mkdir -p "$P"/{ablate,native-base,rowonly,preferred,pre-token}
    cp "$CURRENT" "$P/ablate/zeros3.go"
    cp "$CURRENT" "$P/native-base/zeros3.go"
    python3 "$A/code/combine114.py" collect,sig "$P/both/zeros3.go" "$A/code/extra114_test.go" "$P/pre-token/zeros3.go"
    python3 "$A/code/token114.py" "$P/pre-token/zeros3.go" "$P/preferred/zeros3.go" "$P/tools/row114_reference_test.go"
    python3 "$A/code/token114.py" "$P/base/zeros3.go" "$P/rowonly/zeros3.go" "$P/tools/row114_reference_test.go"
    for v in base names layout scratch parse typed body both ablate rowonly native-base preferred; do
      cp "$A/code/parser114_test.go" "$P/tools/reference114_test.go" "$P/$v/"
      case "$v" in
      ablate) cp "$A/code/"{extra114_test.go,stages114_test.go} "$P/$v/";;
      rowonly|native-base|preferred) cp "$A/code/"{extra114_test.go,integrated114_reference_test.go,integrated114_stages_test.go,tokens114_test.go,native100_test.go,sinks101_test.go} "$P/$v/"
         cp "$P/tools/row114_reference_test.go" "$P/$v/";;
      esac
      (cd "$P/$v" && gofmt -w *.go && go test -c -o "$P/$v.test" zeros3.go *_test.go)
    done
    export MA114_DLL='/path/to/release.dll/raw:/glob/for/all/*.dll'
    "$P/preferred.test" -test.v -test.run '^TestMA114'
    bash "$A/code/bench114.sh" "$P" 8
    python3 "$A/code/summarize114.py" "$P/bench"
    MA100_MANAGED='/path/to/four/official-latest.dll:/path/to/fixture-body.dll' bash "$A/code/confirm114.sh" "$P" 8
    python3 "$A/code/summarize114.py" "$P/bench-body-final"
    python3 "$A/code/summarize-native114.py" "$P/bench-native"

Pin to an allowed idle CPU in place of 8. Stage timings price in-process calls, not whole served operations. Body loops make the same shallow input copy in each mode, reusing its allocation. Timing uses five rotated repetitions and a separate base-repeat. Native encode and decode time the complete managed representation code, not S3 requests.

For wire proof set MA100_MANAGED to the 29-file matrix and run `preferred.test -test.v -test.run '^TestMA100NativeManaged$'`. Compare the resulting ordered digests to the MA113 capacity run with `compare-wire.py base.native.log preferred.native.log 174`. In the final source directory run `go test -race -v -run '^Test(MA114|MA100NativeManaged$)' zeros3.go *_test.go`, `go vet zeros3.go *_test.go` and the standard-library single-file build. For the integration receipts, take the historical root used by MA113 and overlay the final standalone engine and the DF42 test file at the pinned closure, then run the scoped managed and DF42 suite as recorded in raw. Omit MA113’s experimental layout113_test.go, which explicitly requires its nonpreferred ordered-layout routine; the actual MA113 capacity patch remains present.

Optional attribution profile: set MA114_DLL to the Newtonsoft 13.0.4 fixture only and pass `-test.memprofile body.mem -test.memprofilerate=1` to the isolated body benchmark (120 iterations). Inspect `go tool pprof -top -sample_index alloc_objects TEST_BINARY body.mem`. Fully sampled allocation profiles are for source attribution only; do not compare their elapsed time.

The scratch boundary control requires the preferred/scratch-backed read signature. Copy `code/scratch-boundary114_test.go.txt` into a preferred-source test directory as `scratch_boundary114_test.go`, along with the reference and parser harnesses, then run `go test -race -v -run '^TestMA114ReadScratchBoundary$' zeros3.go *_test.go`. This independently covers the 260-byte boundary, larger fallbacks through 3,840 bytes, and short reads after scratch reuse.

For the allocation-only forced fallback confirmation, copy fallback114_test.go into the preferred build, set MA114_DLL to the Newtonsoft and System.Text.Json latest-release raw fixtures, and run `-test.bench '^BenchmarkMA114Fallback$' -test.benchtime=12x -test.benchmem -test.count=3`. It uses the same real bodies with late, reverse, and shuffled ordering, not another workload timing claim.
