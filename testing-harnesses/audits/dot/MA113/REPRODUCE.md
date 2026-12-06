# Reproduce MA113

Go 1.27.0, actual base SHA-256 e1cef294cd73f3eff153d31e72ea59bbab83896167a9e4e1311d11a9973e06fa (closed DF42 plus the preferred stack through MA112). MA113_CLR is a colon-separated path/glob set. Direct getter timings use five CLR inputs: Newtonsoft 13.0.4, Immutable 10.0.4, System.Text.Json 10.0.4, DependencyInjection 10.0.4 and fixture-body.dll. Acquisition and hashes in MA100/LR63/LR64.

    C=/absolute/path/to/MA113/code
    P=$(mktemp -d)
    mkdir -p "$P"/{base,streams,layout,values,typed,capacity,all,full,preferred}
    cp /path/to/checked/zeros3.go "$P/base/zeros3.go"
    for v in base streams layout values typed capacity all full preferred; do
      if [ "$v" != base ]; then python "$C/decode113.py" "$P/base/zeros3.go" "$v" "$P/$v/zeros3.go"; fi
      cp "$C/"{decoder113_test.go,native100_test.go,sinks101_test.go} "$P/$v/"
      case "$v" in layout|all|full|preferred) cp "$C/layout113_test.go.txt" "$P/$v/layout113_test.go";; esac
      gofmt -w "$P/$v/"*.go
    done
    cp "$C/stage113_test.go" "$P/preferred/"
    bash "$C/build113.sh" "$P" base streams layout values typed capacity all full preferred
    bash "$C/bench113.sh" "$P" context base streams layout values typed capacity all full
    MA100_MANAGED="$MA113_CLR" bash "$C/bench113.sh" "$P" preferred base capacity preferred
    "$P/preferred.test" -test.run '^$' -test.bench BenchmarkMA113LayoutStages -test.benchtime=20x -test.benchmem
    python "$C/summarize111.py" "$P/bench-preferred"

Pin timing to an allowed idle CPU (used CPU 8). For the exact native suite use 18 CLR sources through LR64 plus 11 DEX sources from MA100–LR61 in MA100_MANAGED. Run the existing TestMA100NativeManaged with verbose output on base and contender, then compare-wire.py base.native.log candidate.native.log 174. Do not execute CLR binaries. Under a historical root plus DF42 overlay, run managed scoped tests, getter/layout controls and chosen DF42 smoke; race the native fidelity and stable layout controls, vet and single-file build. The direct layout stage benchmark intentionally prices stable source order and copies the same records before each sort.

The final chosen source is the capacity variant. It is independently checked with the 174-case oracle and standalone getter/layout race, vet and build. The directory named preferred is the optional reserve+ordered sorter benchmark and is not the selected deployment candidate. Its managed/DF42 historical root qualification is separately labeled in raw.
