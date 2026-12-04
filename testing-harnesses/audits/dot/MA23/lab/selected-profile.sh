#!/usr/bin/env bash
set -euo pipefail
go=$1
mkdir -p selected-profile
cp selected/zeros3.go ma23_test.go reference_test.go followup_test.go selected-profile/
(cd selected-profile; "$go" test -c -o ../selected-profile.test zeros3.go ma23_test.go reference_test.go followup_test.go)
printf 'arm\tgc\trep\tp50_ns\tp95_ns\tgc_cycles\tpause_ns\tbytes_allocated\tallocations\tidle_bytes\n' >selected-fixed.tsv
for rep in 0 1 2;do
    for a in $(if ((rep%2));then echo 'selected-profile f-base';else echo 'f-base selected-profile';fi);do
        GOGC=100 ./"$a.test" -test.run '^TestMA23FixedRelayProfile$' -test.v >"selected-profile-$a-$rep.log"
        awk -F, -v a="$a" -v rep="$rep" '/^PROFILE,/{print a "\t100\t" rep "\t" $2 "\t" $3 "\t" $4 "\t" $5 "\t" $6 "\t" $7 "\t" $8}' "selected-profile-$a-$rep.log" >>selected-fixed.tsv
    done
done
python3 fixed_summary.py selected-fixed.tsv >selected-fixed-median.tsv
