//go:build linux

package main

import (
 "archive/tar"
 "bytes"
 "compress/gzip"
 "fmt"
 "io"
 "math/rand/v2"
 "os"
 "path/filepath"
 "testing"
)

func TestMA2305PackedCoverExact(t *testing.T){
 var cohorts [][][]byte
 for _,seed:=range []uint64{2305,2306}{
  ops:=df83Workload(t,"json",seed)
  var rows [][]byte
  for _,o:=range ops[:256]{rows=append(rows,o.body)}
  cohorts=append(cohorts,rows)
 }
 for _,archive:=range []string{"nginx-1.28.3.tar.gz","curl-8.17.0.tar.gz"}{
  f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),archive));mustOK(t,e)
  r,e:=gzip.NewReader(f);mustOK(t,e);raw:=tar.NewReader(r)
  var entries [][]byte
  for len(entries)<128{
   h,e:=raw.Next();if e==io.EOF{break};mustOK(t,e)
   if h.Typeflag!=tar.TypeReg||h.Size<96||h.Size>1024{continue}
   b,e:=io.ReadAll(raw);mustOK(t,e);entries=append(entries,b)
  }
  mustOK(t,r.Close());mustOK(t,f.Close())
  if len(entries)<64{t.Fatal("release archive did not supply real small files",archive,len(entries))}
  cohorts=append(cohorts,entries)
 }
 cc:=make([][]byte,129)
 rng:=rand.New(rand.NewPCG(2305,211))
 for i:=range cc{
  cc[i]=make([]byte,1024)
  for j:=range cc[i]{cc[i][j]=byte(rng.Uint64())}
 }
 cohorts=append(cohorts,cc)
 qualified:=0
 for i,rows:=range cohorts{
  for _,n:=range []int{0,1,19,64,128,129,256}{
   n=min(n,len(rows))
   want:=coverPackDict(rows[:n],smallContextBytes)
   got:=coverSmallPackDict(rows[:n],smallContextBytes)
   if !bytes.Equal(got,want){t.Fatal(fmt.Sprintf("dictionary differs at cohort %d count %d",i,n))}
   if len(got)>0{qualified++}
  }
 }
 t.Logf("exact pre-pricing dictionaries with non-empty output: %d",qualified)
 if qualified<20{t.Fatal("too few exact real dictionaries",qualified)}
}
