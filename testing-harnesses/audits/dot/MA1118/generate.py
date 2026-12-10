from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'ma1117/src/zeros3.go').read_text()
q=(r/'ma1114/src/zeros3.go').read_text()
for start in ['func repSCReadSSTRange(', 'type repSSRecipe struct']:
    a=s.index(start); b=s.index('\n}',a)+2
    x=q.index(start); y=q.index('\n}',x)+2
    s=s[:a]+q[x:y]+s[b:]
start='func lr416SparseRange('
x=q.index(start); y=q.index('\n}',x)+2
a=s.index('func repSSDecodeRange(')
s=s[:a]+q[x:y]+'\n'+s[a:]
start='func repSCparseSSTRecipe('
x=q.index(start);y=q.index('\n}',x)+2
a=s.index('func repSCsstRecipe(')
s=s[:a]+q[x:y]+'\n'+s[a:]
for start,old,new in [
 ('func repSCParquetRangePlan(', 'cache != nil && !c.env.noVerify {', 'cache != nil && !c.env.noVerify && ma1118Mode.Load()&1 != 0 {'),
 ('func repCachedObjectCharge(', 'rep.Kind != repKindParquet ||', '((rep.Kind != repKindParquet || ma1118Mode.Load()&1 == 0) && (rep.Kind != repKindSST || ma1118Mode.Load()&4 == 0)) ||'),
]:
    a=s.index(start);b=s.index('\n}',a)+2;t=s[a:b]
    assert t.count(old)==1, (start,t[:400])
    s=s[:a]+t.replace(old,new)+s[b:]
(p/'src/zeros3.go').write_text(s)
lab=(r/'ma1114/receipt_test.go').read_text()
a=lab.index('var ma1114Mode');b=lab.index('func ma1114CPU(',a)
lab=lab[a:b].replace('mode:=ma1114Mode.Load()', 'mode:=ma1118Mode.Load()&2')
lab=lab.replace('rc:=c.env.Cache','rc:=c.env.Cache\n if c.env.noVerify{rc=nil}')
(Path(p)/'src/ma1118_sst_test.go').write_text('package main\nimport "sync/atomic"\n'+lab)
m=(r/'ma1113/receipt_test.go').read_text()
m=m.replace('ma1113','ma1118').replace('MA1113','MA1118')
m=m.replace('[][]int64{{0,1,2,3,0},{3,0,2,0,1},{0,3,2,1,0}}','[][]int64{{0,1,2,3,4,7,0},{7,3,0,2,0,1,4},{0,4,3,2,7,1,0}}')
m=m.replace('total:=cache.cost;cache.mu.Unlock()', 'var wrapper,root int64;for _,e:=range cache.reps{wrapper+=e.cost};for _,e:=range cache.roots{root+=e.cost};total:=cache.cost;cache.mu.Unlock();if wrapper+root+cp+cs!=total{t.Fatal("cache accounting not explained")}')
m=m.replace('total=%d cpu=', 'total=%d wrapper=%d root=%d cpu=').replace('cp,cs,total,cpu','cp,cs,total,wrapper,root,cpu')
m=m.replace('[]int64{4<<20,8<<20,12<<20}','[]int64{3<<20,4<<20,8<<20}')
m=m.replace('case *repSSRecipe:nsst++;cs+=e.cost','case *ma1114Plan:nsst++;cs+=e.cost')
(Path(p)/'src/ma1118_test.go').write_text(m)
