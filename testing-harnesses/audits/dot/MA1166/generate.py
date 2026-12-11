from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'ma1159/src/zeros3.go').read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('ma1159Fix   bool','ma1166Mode int32') if 'ma1159Fix   bool' in s else None
if 'ma1159Fix' in s and 'ma1166Mode int32' not in s:
 import re
 s,n=re.subn(r'(?m)^\s*ma1159Fix\s+bool$', '\n ma1166Mode int32',s)
 assert n==1
one('ma1159Fix: ma1159Toggle.Load(),','ma1166Mode:ma1166Mode.Load(),')
one('c.cc.getForRead(&p.SHA, !c.ma1159Fix)','c.cc.getForRead(&p.SHA,c.ma1166Mode==0)')
one('c.readPieceSpanVia(p, lo, hi-lo, c.ma1159Fix)','c.readPieceSpanVia(p,lo,hi-lo,c.ma1166Mode==1)')
one('c.readPieceVia(p, c.ma1159Fix)','c.readPieceVia(p,c.ma1166Mode==1)')
one('''if recordMiss && sh.misses.Add(1)+sh.hits.Load() >= sh.snapLooks.Load()+chunkAdaptEvery {
			sh.adapt()
		}''','if recordMiss{sh.noteReadMiss()}')
tag='// repeat records a sighting of sum'
one(tag,'''func(c *chunkCache) notePrefetchMiss(sum *[32]byte){if c.enabled(){c.shard(sum).noteReadMiss()}}
func(sh *chunkCacheShard) noteReadMiss(){
 if sh.misses.Add(1)+sh.hits.Load()>=sh.snapLooks.Load()+chunkAdaptEvery{sh.adapt()}
}
'''+tag)
one('if probe {\n\t\tdata, shared = c.cc.get(&p.SHA)\n\t}','if probe{data,shared=c.cc.get(&p.SHA)}else if c.ma1166Mode==2 {c.cc.notePrefetchMiss(&p.SHA)}')
a=s.index('func (c *authCtx) readPieceSpanVia(');b=s.index('\n}',a)+2
f=s[a:b]
old='''if probe {
		if data, shared := c.cc.get(&p.SHA); shared && int64(len(data)) == p.Len {
			c.st.sharedHits.Add(1)
			return c.keepPiece(p, data, true), 0, nil
		}
	}'''
assert f.count(old)==1
s=s[:a]+f.replace(old,old+' else if c.ma1166Mode==2{c.cc.notePrefetchMiss(&p.SHA)}',1)+s[b:]
assert 'ma1159Toggle' not in s and 'ma1159Fix' not in s
(p/'src/zeros3.go').write_text(s)
t=(r/'lr435/src/lr435_test.go').read_text().replace('TestLR435FeedbackUnderPressure','TestMA1166OwnerWithoutSecondLookup')
a=t.index('func lr435Throttles(')
t=t[:a]+'''var ma1166Mode atomic.Int32
var ma1159Workers atomic.Int64

func ma1159CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
'''+t[a:]
t=t.replace('"runtime"','"runtime"\n "sync/atomic"\n "syscall"')
t=t.replace('ma1159Toggle.Store(false)','ma1166Mode.Store(0)').replace('ma1159Toggle.Store(fixed)','ma1166Mode.Store(fixed)')
t=t.replace('[4][2]bool{{false, true}, {true, false}, {false, true}, {true, false}}','[6][3]int32{{0,1,2},{1,2,0},{2,0,1},{0,2,1},{2,1,0},{1,0,2}}').replace('variant=%v','variant=%d')
assert 'ma1159Toggle' not in t and '[4][2]' not in t
(p/'src/ma1166_test.go').write_text(t)
