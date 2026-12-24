#!/bin/bash
# Overlay exactly one candidate and its test on V, use the same verified serving lab.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == b4bf927684b1a95ce41fdb2b4c62b3eb8182c17c ]]
[[ $(git hash-object "$D/code/serve.go.txt") == 3b0b3ceb376e51a8aec099b0335d905b8806dc71 ]]
case "$2" in
 ghost) target=116927c609ca7c6f7785fd577c65d5cfb3695e5c ;;
 direct) target=01be1ec879cfad2cbe9329d0d890301d85d01a5c ;;
 *) exit 2 ;;
esac
dir=$(realpath "$1")
testfile=zeros3_astra_${2}_test.go
[[ $(git hash-object "$dir/zeros3.go") == "$target" ]]
git hash-object "$dir/zeros3.go" "$dir/$testfile" "$D/code/serve.go.txt"
printf '{"Replace":{"%s/zeros3.go":"%s/zeros3.go","%s/%s":"%s/%s","%s/zeros3_astra_lab_test.go":"%s/%s/code/serve.go.txt"}}\n' "$PWD" "$dir" "$PWD" "$testfile" "$dir" "$testfile" "$PWD" "$PWD" "$D" > "$3.json"
go test -vet=off ${4:-} -overlay "$3.json" -c -o "$3" .
"$3" -test.list '^TestAstraLab$'
