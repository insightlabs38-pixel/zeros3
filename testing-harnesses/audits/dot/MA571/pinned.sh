#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma571"; orig="$d/lr277/input"
exec 9>"$d/.small-native-compiler.lock";flock 9
(cd "$o/raw";sha256sum -c binaries.sha256)
c="$o/inputs";mkdir -p "$c/net462" "$c/net6.0" "$c/net8.0"
for f in net462 net6.0;do
 unzip -p "$orig/system.text.json.8.0.5.nupkg" "lib/$f/System.Text.Json.dll" >"$c/$f/System.Text.Json.dll"
 unzip -p "$orig/microsoft.extensions.dependencyinjection.8.0.1.nupkg" "lib/$f/Microsoft.Extensions.DependencyInjection.dll" >"$c/$f/Microsoft.Extensions.DependencyInjection.dll"
done
cp "$orig/System.Text.Json.dll" "$orig/Microsoft.Extensions.DependencyInjection.dll" "$c/net8.0/"
(cd "$c";sha256sum */*.dll) >"$o/raw/qualification-files.sha256"
(cd "$orig";sha256sum *.nupkg) >"$o/raw/qualification-sources.sha256"
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for tf in net8.0 net462 net6.0;do
 export LR277_INPUT="$c/$tf"
 for i in 0 1;do
  raw="$o/raw/$tf-pin-${cpus[i]}";mkdir -p "$raw"
  order=(base native alias alias native base)
  if test "$i" = 1;then order=(alias native base base native alias);fi
  for k in "${order[@]}";do
   v="$k";test "$k" != alias || v=base
   cd "$o/$v"
   GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/$v.test" -test.run '^TestMA571ActualCLRHashing$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
  done
  python3 "$o/code/summarize.py" "$raw" >"$raw/summary.tsv"
 done
done
