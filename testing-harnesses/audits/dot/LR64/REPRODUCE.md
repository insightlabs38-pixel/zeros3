# Reproduce LR64

Go 1.27.0, Python 3. Exact closed DF42 cc44a306319c09426a898e357ee615a8e99308fa plus preferred audit patches through MA111, active SHA-256 543541a4f4b8bafa16c957352ffc78db0c80fbb74b003f6c0e0bb6f839daa380. Applying upstream to the audited tree and applying the cumulative audit diff to upstream gave identical bytes with fuzz zero. No engine edits in LR64.

Prepare the thirteen official CLR DLL assets. Seven are the LR63 inputs; the six new receipts are raw/sources.tsv. The LR63 acquisition script accepts either receipt manifest and uses the official NuGet flat container. No binaries need execution.

    C=/absolute/path/to/LR64/code
    P=$(mktemp -d)
    mkdir -p "$P"/{base,trial2,trial3,capture,artifacts,confirm,confirm-tile}
    for v in base trial2 trial3; do
      cp /path/to/active-zeros3.go "$P/$v/zeros3.go"
      cp "$C/"{native100_test.go,sinks101_test.go,capture63_test.go} "$P/$v/"
    done
    cp "$C/patch64_test.go" "$P/base/"
    python "$C/extend64.py" "$C/patch64_test.go" "$P/trial2/patch64_test.go"
    python "$C/tile64.py" "$P/trial2/patch64_test.go" "$P/trial3/patch64_test.go"
    for v in base trial2 trial3; do
      (cd "$P/$v" && gofmt -w *_test.go && go test -c -o "$P/$v.test" zeros3.go *_test.go)
    done
    MA100_MANAGED='/absolute/path/to/inputs/*.dll' LR63_OUTPUT="$P/capture" "$P/trial2.test" -test.v -test.run '^TestLR63Capture$'
    python "$C/mask64.py" "$P/capture" "$P/artifacts"
    export LR64_ARTIFACTS="$P/artifacts" GOGC=100 GOMAXPROCS=1
    "$P/base.test" -test.v -test.run '^TestLR64NativeFrames$'
    LR64_FRESH=1 "$P/trial2.test" -test.v -test.run '^TestLR64NativeFrames$'
    for i in 1 2 3 4 5; do
      LR64_FRESH=1 LR64_64_ONLY=1 "$P/trial2.test" -test.v -test.run '^TestLR64NativeFrames$' > "$P/confirm/$i.log"
    done
    for i in 1 2 3; do
      LR64_FRESH=1 LR64_64_ONLY=1 "$P/trial3.test" -test.v -test.run '^TestLR64NativeFrames$' > "$P/confirm-tile/$i.log"
    done
    python "$C/summarize64.py" "$P/confirm/"*.log
    python "$C/summarize64.py" "$P/confirm-tile/"*.log

Pin the timing commands to one allowed idle CPU (used CPU 8). "Compiled" means precompiled immutable DF42 frame programs with in-process raw-memory reads, not a signed HTTP run or identical store-cache admission. "Uncompiled" includes frame decode and direct in-process range replay with equivalent byte checks. Full asset orig SHA, exact original raw basis SHA, frame sizes and stock decoder all checked. Measured envelope bytes include the native header and directories; the one retained raw basis is identical across paired modes. No separate normalized basis is stored. Normalization encode cost is separate. V2 used fixed per-frame and raw stock controls; v3's tile selection was exploratory after the first receipts, not a replacement of the preregistered gate.
