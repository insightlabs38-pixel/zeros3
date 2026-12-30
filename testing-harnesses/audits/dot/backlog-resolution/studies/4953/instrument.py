import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text();here=pathlib.Path(__file__).parent;old=(here.parent/'4952'/'stock.go.txt').read_text().strip();assert s.count(old)==1
stock=old.replace('func (c *verifiedBodyCache) putLocked(', 'func (c *verifiedBodyCache) putLockedStock4953(',1)
candidate=(here.parent/'4952'/'implementation.go.txt').read_text().strip().replace('func (c *verifiedBodyCache) putLocked(', 'func (c *verifiedBodyCache) putLockedCandidate4953(',1)
hook='''var replay4953UseStock bool
var replay4953Calls,replay4953NS atomic.Uint64
func (c *verifiedBodyCache) putLocked(key verifiedReplayRevision,data []byte,elapsed int64,price func(verifiedReplayRevision,int64,int)float64){
 start:=time.Now();defer func(){replay4953Calls.Add(1);replay4953NS.Add(uint64(time.Since(start).Nanoseconds()))}()
 if replay4953UseStock{c.putLockedStock4953(key,data,elapsed,price)}else{c.putLockedCandidate4953(key,data,elapsed,price)}
}
'''
p.write_text(s.replace(old,stock+'\n'+candidate+'\n'+hook))
