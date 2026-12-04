#!/usr/bin/env bash
set -euo pipefail
go=$1
for spec in xbase:none filter:root-filter compact:root-compact guard:peer-guard cap:peer-cap serial:worker-serial heap:snapshot-uuid; do
    tag=$(cut -d: -f1 <<<"$spec")
    mode=$(cut -d: -f2 <<<"$spec")
    mkdir -p "$tag"
    python3 variants.py base.go.txt "$tag/zeros3.go" "$mode"
    "$(dirname "$go")/gofmt" -w "$tag/zeros3.go"
    cp ma22_test.go reference_test.go extra_test.go "$tag/"
    (cd "$tag"; "$go" test -c -o "../$tag.test" zeros3.go ma22_test.go reference_test.go extra_test.go) >"build-$tag.log" 2>&1
done
for r in 0 1 2 3 4; do
    for tag in $(if ((r%2==0));then echo 'xbase filter compact guard cap serial';else echo 'serial cap guard compact filter xbase';fi);do
        case "$tag" in
            xbase) re='Roots|PeerShaped|WorkerLoopback';;
            filter|compact) re=Roots;;
            guard|cap) re=PeerShaped;;
            *) re=WorkerLoopback;;
        esac
        ./"$tag.test" -test.run '^$' -test.bench "^BenchmarkMA22($re)" -test.benchmem -test.benchtime=95ms >"$tag.$r.bench"
    done
done
for tag in filter compact guard cap serial; do python3 summarize.py xbase "$tag" >"$tag.tsv";done
for tag in xbase heap; do
    ./"$tag.test" -test.run '^TestMA22RetainedSnapshot$' -test.v >"retain-$tag.log"
done
./guard.test -test.run '^TestMA22PeerReadParity$' -test.v >guard.log
