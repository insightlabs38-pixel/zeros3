#!/bin/bash
# defects.sh TESTBIN DIR: the tests of DF260 (without the command's) once per defect, four at a time; first without any, where all have to pass
bin=$1; dir=$2; cd "$dir"
export T='DF260(Model|Rules|Evolution|Admission|Lifecycle|Transaction|Relation|Cut|Files|Server|Workspace)' bin
GPH_DEFECT=0 "$bin" -test.run "$T" > /tmp/gphdef.0 2>&1 || { echo "FAILS WITHOUT A DEFECT"; cut -c1-300 /tmp/gphdef.0 | head; exit 1; }
echo "without a defect: pass"
one() { n=$1; if GPH_DEFECT=$n timeout 60 "$bin" -test.run "$T" -test.timeout 50s > /tmp/gphdef.$n 2>&1; then r=MISSED; else r="caught by $(grep -oE -- '^--- FAIL: \w+|^panic' /tmp/gphdef.$n | sed 's/--- FAIL: TestDF260//' | sort -u | tr '\n' ' ')"; fi; echo "$(sed -n ${n}p defects.list): $r"; rm -f /tmp/gphdef.$n; }
export -f one
seq 1 $(wc -l < defects.list) | xargs -P 4 -I{} bash -c 'one {}' | sort -n
