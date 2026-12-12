from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('var late []tieredChunk',s.index('func (s *Store) maintainPass'))
b=s.index('fireTestHook(hookMaintCondemned)',a)
x=s[a:b]
o='''_, entries, err := loadPackFile(carry.paths[u.idx])
			if err != nil {
				return rep, fmt.Errorf("maintenance: rereading pack %s: %w", u.label(), err)
			}
			for _, e := range entries {
				if live.has(e.sha) {
					continue
				}
				if _, dup := tierOf[e.sha]; dup {
					continue
				}
				if ep.pins.condemn(e.sha) {
					condemned = append(condemned, e.sha)
					tierOf[e.sha] = u.tier
				} else {
					late = append(late, tieredChunk{compactCandidate{sum: e.sha, size: int64(e.logical)}, u.tier})
				}
			}'''
assert x.count(o)==1
x=x.replace(o,'''see:=func(sha [32]byte,logical uint32){
    if _,dup:=tierOf[sha];dup{return}
    if ep.pins.condemn(sha){
     condemned=append(condemned,sha)
     tierOf[sha]=u.tier
    }else{
     late=append(late,tieredChunk{compactCandidate{sum:sha,size:int64(logical)},u.tier})
    }
   }
   if ma1805Projection&&u.Records>=4096&&u.DeadRecords>0&&u.DeadRecords<=u.Records/16{
    rows,err:=ma1804CondemnRows(carry.paths[u.idx],live)
    if err!=nil{return rep,fmt.Errorf("maintenance: rereading pack %s: %w",u.label(),err)}
    for _,e:=range rows.dead{see(rows.sums[e.row],e.logical)}
   }else{
    _,entries,err:=loadPackFile(carry.paths[u.idx])
    if err!=nil{return rep,fmt.Errorf("maintenance: rereading pack %s: %w",u.label(),err)}
    for _,e:=range entries{if !live.has(e.sha){see(e.sha,e.logical)}}
   }''')
s=s[:a]+x+s[b:]
s+='\nvar ma1805Projection bool\n'
p.write_text(s)
