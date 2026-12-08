#!/usr/bin/env bash
set -euo pipefail
# Usage: refresh-source.sh pinned-stock.go private-candidate.go
test "$#" = 2
s=$1
target=$2
tmp=$(mktemp -d)
trap 'rm -f "$tmp/refresh.go" "$tmp/refresh"; rmdir "$tmp"' EXIT
{
 printf 'package main\nimport("bytes";"crypto/sha256";"encoding/binary";"fmt";"go/scanner";"go/token";"os";"slices")\n'
 awk '/^func rgSourceDigest\(/{on=1} on{print} on&&/^}$/ {exit}' "$s"
 cat <<'GO'
func main(){
 s,e:=os.ReadFile(os.Args[1]);if e!=nil{panic(e)}
 const begin="// BEGIN rgProducerSource\n"
 const end="\n// END rgProducerSource"
 i,j:=bytes.Index(s,[]byte(begin)),bytes.Index(s,[]byte(end))
 if i<0||j<i {panic("missing original markers")}
 d:=rgSourceDigest(s);if d==([32]byte{}){panic("no digest")}
 first:=append([]byte(nil),s[:i+len(begin)]...)
 out:=append(first,[]byte(fmt.Sprintf("const rgProducerSource = %q\n",fmt.Sprintf("%x",d)))...)
 out=append(out,s[j:]...)
 if rgSourceDigest(out)!=d{panic("unexpected token impact")}
 if e:=os.WriteFile(os.Args[1],out,0644);e!=nil{panic(e)}
 fmt.Printf("source_token_fingerprint=%x\n",d)
}
GO
} >"$tmp/refresh.go"
go build -o "$tmp/refresh" "$tmp/refresh.go"
"$tmp/refresh" "$target"
