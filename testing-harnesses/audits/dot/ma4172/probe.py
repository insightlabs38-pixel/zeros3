from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("4156","4172")
def put(x,y):
    global s
    assert s.count(x)==1,(x,s.count(x))
    s=s.replace(x,y)
put('"io/fs"','"fmt"\n"io"\n"io/fs"')
i=s.index("func TestMA4172Warm(")
j=s.index("func ma4172RealHistory",i)
s=s[:i]+s[j:]
put('''for _, mode := range []string{"cdc", "stock-no-zn7", "stock"} {''',
'''containers:=map[int]string{}
            for _,mode:=range []string{"stock","piece8","piece16","window16","both"} {''')
put('''t.Run(mode, func(t *testing.T) {''',
'''t.Run(mode, func(t *testing.T) {
                  var sz,win int32
                  switch mode{
                  case "piece8","both":sz=8<<10
                  case "piece16":sz=16<<10
                  }
                  if mode=="window16"||mode=="both"{win=16<<10}
                  ma4172Piece.Store(sz);ma4172Window.Store(win)
                  defer ma4172Piece.Store(0);defer ma4172Window.Store(0)''')
put('''for _, width := range []int{4096, 128 << 10, 512 << 10, len(v)} {''',
'''componentIDs:=map[[32]byte]bool{}
                    if zn{
                       c:=l.s.newAuthBgCtx()
                       ps:=newPieceSeq(c,rec.Pieces)
                       h:=sha256.New()
                       _,err:=io.Copy(h,io.NewSectionReader(ps,0,pieceTotal(rec.Pieces)))
                       c.close()
                       mustOK(t,err)
                       digest:=fmt.Sprintf("%x",h.Sum(nil))
                       if mode=="stock"{containers[i]=digest}
                       if (mode=="piece8"||mode=="piece16")&&containers[i]!=digest {
                          t.Fatal("changing physical pieces changed container bytes",mode,family,i)
                       }
                       for _,p:=range rec.Pieces{
                          if sz>0&&p.Len>int64(sz){t.Fatalf("requested native piece cap not reached: %d",p.Len)}
                          componentIDs[p.SHA]=true
                       }
                       t.Logf("MA4172 container family=%s mode=%s index=%d sha=%s pieces=%d encoded=%d",family,mode,i,digest,len(rec.Pieces),pieceTotal(rec.Pieces))
                    } else if (mode=="piece8"||mode=="piece16")&&containers[i]!="" {
                       t.Fatal("piece-only trial changed representation selection",mode,family,i)
                    }
                    for _, width := range []int{4096, 128 << 10, 512 << 10, len(v)} {''')
put('var acc ma4172Reads','acc := ma4172Reads{container:componentIDs}')
put('loose_calls=%d cache_hits=%d','loose_calls=%d cache_hits=%d container_payload=%d container_records=%d other_payload=%d')
put('acc.looseCalls.Load(), hitDelta)','acc.looseCalls.Load(), hitDelta,acc.containerPacked.Load(),acc.containerCalls.Load(),acc.otherPacked.Load())')
put('packBytes, packCalls, looseBytes, looseCalls atomic.Int64','packBytes, packCalls, looseBytes, looseCalls atomic.Int64\n containerPacked,containerCalls,otherPacked atomic.Int64\n container map[[32]byte]bool')
put('if mode != "stock" && (opts != 0 || containers != 0) {\n\t\t\t\t\t\tt.Fatal("negative control had ZN7")\n\t\t\t\t\t}','if family=="smol"&&containers!=0{t.Fatal("Smol holdout unexpectedly selected ZN7")}\n                    if family!="smol"&&(mode=="stock"||mode=="piece8"||mode=="piece16")&&containers==0{\n                        t.Fatal("missing required same-container physical control")\n                    }')
s+='\nvar ma4172Piece,ma4172Window atomic.Int32\n'
b.write_text(s)
