#!/bin/bash
# Same signed paced workload against X and FQ. Rehydrate the trial with
# verify-trial.sh FQ DIR in the repository root.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 01be1ec879cfad2cbe9329d0d890301d85d01a5c ]]
lab=$PWD/$D/code/pace.go.txt
[[ $(git hash-object "$lab") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
name=zeros3_astra_fair_test.go
case "$1" in
 X)
  git hash-object zeros3.go "$lab"
  printf '{"Replace":{"%s/zeros3_astra_lab_test.go":"%s"}}\n' "$PWD" "$lab" > "$3.json";;
 FQ)
  d=$(realpath "$2")
  [[ $(git hash-object "$d/zeros3.go") == 02bb47a4ba62b83d2b9a4bcd21c4e473f12c6b9d ]]
  git hash-object "$d/zeros3.go" "$d/$name" "$lab"
  printf '{"Replace":{"%s/zeros3_astra_lab_test.go":"%s","%s/zeros3.go":"%s/zeros3.go","%s/%s":"%s/%s"}}\n' "$PWD" "$lab" "$PWD" "$d" "$PWD" "$name" "$d" "$name" > "$3.json";;
 *) exit 2;;
esac
go test -vet=off ${4:-} -overlay "$3.json" -c -o "$3" .
"$3" -test.list '^TestAstraLab$'
