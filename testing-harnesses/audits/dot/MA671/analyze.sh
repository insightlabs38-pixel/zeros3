#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
raw=df55/zeros3_df45_test.go
{
  printf 'package main\nimport("crypto/sha256";"encoding/hex";"fmt";"go/ast";"go/importer";"go/parser";"go/scanner";"go/token";"go/types";"maps";"os";"slices";"sort";"strconv";"strings")\n'
  sed -n '37,123p;204,998p' "$raw"
  cat <<'GO'
func main(){
 a,err:=os.ReadFile(os.Args[1]);if err!=nil {panic(err)}
 b,err:=os.ReadFile(os.Args[2]);if err!=nil {panic(err)}
 pa,ca,err:=df45ProducerSums(a);if err!=nil {panic(err)}
 pb,cb,err:=df45ProducerSums(b);if err!=nil {panic(err)}
 for _,k:=range slices.Sorted(maps.Keys(pa)){
    if pa[k]==pb[k] && ca[k].Sum==cb[k].Sum {continue}
    fmt.Printf("kind=%c fingerprint_changed=%t before=%s after=%s\n",k,pa[k]!=pb[k],pa[k],pb[k])
    ac,bc:=map[string]string{},map[string]string{}
    for _,d:=range ca[k].Decls {x,y,_:=strings.Cut(d," ");ac[x]=y}
    for _,d:=range cb[k].Decls {x,y,_:=strings.Cut(d," ");bc[x]=y}
    for _,n:=range slices.Sorted(maps.Keys(bc)){if ac[n]!=bc[n]{fmt.Printf("  %s %s -> %s\n",n,ac[n],bc[n])}}
    for _,n:=range slices.Sorted(maps.Keys(ac)){if bc[n]==""{fmt.Printf("  %s removed\n",n)}}
 }
}
GO
} > ma671/analyze.go
go build -o ma671/closure-scope ma671/analyze.go
ma671/closure-scope "$@"
