from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1103/src/zeros3.go').read_text()
o='type repReadCache struct {'
assert s.count(o)==1
s=s.replace(o,o+'\n parquetRecent *repPQRecentAdmission',1)
o='''	c.reps, c.derived, c.roots, c.order, c.cost = map[[32]byte]repCacheRep{}, map[[32]byte]repCacheDerived{}, map[string]repCacheRoot{}, nil, 0'''
assert s.count(o)==1
s=s.replace(o,o+'\n c.parquetRecent=nil',1)
o='rc.putDerived(c.ID, r, repPQRetainedCharge(r, raw)+4096)'
assert s.count(o)==1
s=s.replace(o,'''charge:=repPQRetainedCharge(r,raw)+4096
            if rc.parquetRepeated(c.ID,charge){
               rc.putDerived(c.ID,r,charge)
            }''',1)
i=s.index('func (c *repReadCache) getDerived(')
q='''type repPQRecentAdmission struct {
    sequence uint64
    slots [128]struct{ id [32]byte; sequence uint64 }
}

// parquetRepeated uses a small, per-store observation ring. A collision can
// lose a repeat observation but cannot match a different verified digest.
func (c *repReadCache) parquetRepeated(id [32]byte,charge int64)bool{
    c.mu.Lock()
    defer c.mu.Unlock()
    if charge>c.max/4{return false}
    if c.parquetRecent==nil{c.parquetRecent=&repPQRecentAdmission{}}
    r:=c.parquetRecent
    r.sequence++
    s:=&r.slots[id[0]&127]
    repeat:=s.sequence!=0&&s.id==id&&r.sequence-s.sequence<=48
    s.id,s.sequence=id,r.sequence
    return repeat
}

'''
(p/'src'/'zeros3.go').write_text(s[:i]+q+s[i:])
