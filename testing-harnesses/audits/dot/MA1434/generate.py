from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
(p/'src/zeros3.go').write_text((q/'ma1425/src/zeros3.go').read_text())
t=(q/'ma1426/src/ma1426_duplicate_memo_test.go').read_text().replace('MA1426','MA1434')
a='before, m0 := df49Mark(t, s, true)'
assert t.count(a)==1
t=t.replace(a,'''_, bootstrap:=df49Mark(t,s,true)
 if !strings.HasPrefix(bootstrap.GraphMark,"rebuild:"){t.Fatalf("unexpected bootstrap: %s",bootstrap.GraphMark)}
 before,m0 := df49Mark(t,s,true)
 if m0.GraphMark!="delta"||s.usage==nil{t.Fatalf("the second mark failed to prime incremental usage: %s",m0.GraphMark)}''')
t=t.replace('"slices"','"slices"\n"strings"')
(p/'src/ma1434_duplicate_test.go').write_text(t)
h=(q/'ma1425/src/ma1425_graph_raw_invalidation_test.go').read_text().replace('MA1425','MA1434').replace('TestMA1434RawHistory','TestMA1434WarmPrune')
a='for _, graph := range []bool{false, true}'
assert h.count(a)==1
h=h.replace(a,'for _, graph := range []bool{true}')
a='id := before.packs[0].id'
# Keep the initial first-sample assertion and add one stationary graph-mark prime before mutation.
b='for i, dead := range lose {'
assert h.count(b)==1
h=h.replace(b,'''warm,e:=s.maintainOnline(ctx,opt);mustOK(t,e)
                      if warm.GraphMark!="delta"||s.usage==nil||warm.PacksWritten!=0||warm.RawProbeBytes!=0{
                          t.Fatalf("stationary mark did not prime usage safely: %+v",warm)
                      }
                      '''+b)
(p/'src/ma1434_warm_prune_test.go').write_text(h)
