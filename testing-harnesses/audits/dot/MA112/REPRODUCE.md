# Reproduce MA112

Go 1.27.0. Measured base is closed DF42 cc44a306319c09426a898e357ee615a8e99308fa plus preferred MA111 and predecessor patches, SHA-256 543541a4f4b8bafa16c957352ffc78db0c80fbb74b003f6c0e0bb6f839daa380. Obtain the historical five CLR inputs plus LR63 seven official releases and LR64 six official releases. Set MA112_CLR to those colon-separated path globs.

    C=/absolute/path/to/MA112/code
    P=$(mktemp -d)
    mkdir -p "$P"/{base,count,slab,page,rank,all,safe}
    cp /path/to/verified-base.go "$P/base/zeros3.go"
    for v in count slab page rank all; do python "$C/heap112.py" "$P/base/zeros3.go" "$v" "$P/$v/zeros3.go"; done
    python "$C/safe112.py" "$P/all/zeros3.go" "$P/safe/zeros3.go"
    for v in base count slab page rank all safe; do
      cp "$C/"{heap112_test.go,native100_test.go,sinks101_test.go} "$P/$v/"
      case "$v" in page|rank|all|safe)
        cp "$C/compact112_test.go.txt" "$P/$v/lookup112_test.go"
        cp "$C/idx112_test.go.txt" "$P/$v/idx112_test.go" ;;
      *) cp "$C/map112_test.go.txt" "$P/$v/lookup112_test.go" ;; esac
      gofmt -w "$P/$v/"*.go
    done
    bash "$C/build112.sh" "$P" base count slab page rank all safe
    bash "$C/bench112.sh" "$P" context base count slab page rank all
    bash "$C/bench112.sh" "$P" native base count slab page rank all
    bash "$C/benchsafe112.sh" "$P" context-safe base safe
    bash "$C/bench112.sh" "$P" safe base safe

Timing panel: Newtonsoft 13.0.4, System.Text.Json 10.0.4, Immutable 10.0.4, DependencyInjection 10.0.4 and fixture-body.dll. Use these for MA112_CLR and MA100_MANAGED in timed runs; set MA112_CPU to a permitted idle core. For acceptance restore all 18 CLR and 11 DEX paths in MA100_MANAGED, run TestMA100NativeManaged with -test.v on base and safe, then compare-wire.py base.native.log safe.native.log 174. Run scoped managed and closed DF42 execution-cache tests on a matching root checkout with the candidate source and dense index tests. Read raw logs for precise scope. Fixtures are inert bytes.
