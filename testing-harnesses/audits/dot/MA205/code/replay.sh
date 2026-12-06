#!/usr/bin/env bash
# Build stock/bounded binaries from MA204 checked baseline and selected.patch.
# Put cache_phase_test.go.txt into both modules as *_test.go. Native binaries
# additionally use native_graph_test.go.txt and the closed DF45 native fixtures.
set -euo pipefail
p=${1:?binary directory}; export MA205_ROOT=${2:?ext4 fixture directory}
export GOMAXPROCS=2 GOGC=73 MA205_TRUST=1
for width in 96 4096 65536;do
 f="$p/bounded-$width.log"; : > "$f"
 for order in 'stock bounded' 'bounded stock';do for v in $order;do
  MA205_VARIANT=$v MA205_WIDTH=$width taskset -c 6,7 "$p/$v.test" -test.run '^TestMA205Codec$' -test.v >>"$f" 2>&1
 done;done
done
f="$p/native-bounded-graph.log"; : > "$f"
ln -f "$p/native-stock.test" "$p/native-control.test"
export TMPDIR="$MA205_ROOT"
for order in 'stock bounded control' 'bounded control stock' 'control stock bounded';do for v in $order;do
  MA205_VARIANT=$v taskset -c 2,3 "$p/native-$v.test" -test.run '^TestMA205NativeGraph$' -test.v >>"$f" 2>&1
done;done
