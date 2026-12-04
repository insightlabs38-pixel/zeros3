#!/usr/bin/env bash
set -euo pipefail
go=$1
phase=$2
mkdir -p raw
if [[ "$phase" == build ]];then
    while read -r tag flags; do
        mkdir -p "$tag"
        python3 variants.py base.go.txt "$tag/zeros3.go" "$flags"
        "$(dirname "$go")/gofmt" -w "$tag/zeros3.go"
        cp lr13_test.go "$tag/"
        (cd "$tag"; GOMAXPROCS=4 "$go" test -c -o "../$tag.test" zeros3.go lr13_test.go) >"raw/build-$tag.log" 2>&1
    done <variants.tsv
    exit
fi
export GOGC=100 GOMEMLIMIT=off
[[ "$phase" == screen || "$phase" == holdout ]]
families='go-1 kube-1 python-1'
lanes='primary large'
if [[ "$phase" == screen ]];then families=dev; lanes=primary; fi
for fam in $families;do
    for lane in $lanes;do
        for topo in shared split;do
            steps=3; p=4
            if [[ "$lane" == large ]];then steps=2;fi
            if [[ "$phase" == screen ]];then steps=1;fi
            if [[ "$topo" == split ]];then p=2;fi
            for ((rep=0;rep<steps;rep++));do
                case "$rep" in
                  0) order='stock stock-small selected selected-small';;
                  1) order='selected-small selected stock-small stock';;
                  2) order='selected stock selected-small stock-small';;
                esac
                for arm in $order;do
                    LR13_FAMILY="$fam" LR13_TOPO="$topo" LR13_LANE="$lane" GOMAXPROCS="$p" \
                        ./"$arm.test" -test.run '^TestLR13Cell$' -test.v -test.timeout=90s >"raw/$fam.$lane.$topo.$rep.$arm.log"
                done
            done
        done
    done
done
