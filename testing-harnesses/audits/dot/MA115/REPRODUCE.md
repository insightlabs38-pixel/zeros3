# Reproduce MA115

Go 1.27.0 on Linux amd64. Audited input: closed DF42 and the preferred audit stack through MA114, SHA-256 203a861986bb67fbd8174fd283af2a4a9059200e373297622fa4eb5e40a49cd7. Selected source after dead-helper cleanup: bf7a8e68343c784afc36d7bd595d296f316c7f866933295a2cb3e7a27e332970. All patch files here are **independent against the MA114 input**, not a sequential series.

Construct the official 13 LR64 raw DLLs from its receipts. Use MA100's three local fixture DLLs and two earlier NuGet assets to reach 18 CLR sources. Whole native wire comparison additionally includes the 11 DEX inputs through LR61. None of the acquired executables is run.

    A=/path/to/audit/dot/MA115
    P=$(mktemp -d)
    INPUT=/path/to/MA114-preferred-zeros3.go
    mkdir -p "$P/tools"
    python3 "$A/code/design115.py" "$INPUT" "$P"
    for v in strpart keypart; do
      mkdir -p "$P/$v"
      python3 "$A/code/row115.py" "$v" "$INPUT" "$P/$v/zeros3.go"
    done
    mkdir -p "$P/final"
    python3 "$A/code/compose115.py" "$P" "$P/selection.go" batch istream keypart base
    python3 "$A/code/clean115.py" "$P/selection.go" "$P/final/zeros3.go"
    for v in base candidate reserve direct batch body prefix icap istream iscratch strpart keypart final; do
      cp "$A/code/audit115_test.go" "$P/tools/reference115_test.go" "$P/$v/"
      (cd "$P/$v" && gofmt -w *.go && go test -c -o "$P/$v.test" zeros3.go *_test.go)
    done
    export MA115_DLL='/path/to/LR64/artifacts/*.dll/raw:/path/to/fixtures/*.dll:/path/to/early/*.dll'
    "$P/base.test" -test.v -test.run '^TestMA115$|^TestMA115'
    "$P/final.test" -test.v -test.run '^TestMA115$|^TestMA115'

For stage timing use the four latest release families (Newtonsoft, System.Text.Json, Collections.Immutable, DependencyInjection) plus fixture-body. Swap allowed idle CPU for 8.

    bash "$A/code/bench115.sh" "$P" 8
    python3 "$A/code/summarize115.py" "$P/bench"
    bash "$A/code/bench-keys115.sh" "$P" 8
    python3 "$A/code/summarize115.py" "$P/bench-keys" > "$P/keys.tsv"
    python3 "$A/code/select115.py" "$P/keys.tsv" "$P/selection.tsv"

For wire qualification copy native100_test.go and sinks101_test.go into the final and baseline directories, then recompile. Set MA100_MANAGED to the 29-source matrix and capture TestMA100NativeManaged with verbose logging. Compare to MA114 preferred native receipt via compare-wire.py parent.native.log child.native.log 174. For the cleaned whole-native timing, put baseline and final binaries at native-base.test and native-selected.test inside the run directory; set MA100_MANAGED to the five timing DLLs; run native115.sh and summarize-native115.py on that directory's bench-native folder. Final CPU sidecars contain Bash user seconds, system seconds and real seconds for an entire benchmark process including setup.

For scoped qualification compile the final engine with all added tests, run go vet and the single-file standard-library (CGO_ENABLED=0) build. Run MA115 plus the affected native Managed, and scope race to the fixture/control combination recorded in raw. For historical root managed and DF42 cache tests use the same root overlay as MA114 with the final engine and MA115 stage tests. Section benchmark arrays are new owned slices; neither the legacy sort's tie choices nor the original cutter coordinates change.
