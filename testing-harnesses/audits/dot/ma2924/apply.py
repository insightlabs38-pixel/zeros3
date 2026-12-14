from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agRegroupLocked(')
b=s.index('// agUngroup writes',a)
x=s[a:b]
k='''	_, decided, err := s.agLive()
	if err != nil {
		return err
	}'''
assert x.count(k)==1
v='''	var decided map[[32]byte]bool
	if ma2924Selective.Load() {
		// The enclosing compaction still runs its own refresh even with no legacy files.
		if len(files)==0 {return nil}
		if err=s.agRefresh();err!=nil {return err}
		groups:=&s.auth.ag
		groups.mu.RLock()
		if len(files)<=groups.decided()/4 {
			decided=make(map[[32]byte]bool,len(files))
			for _,sha:=range files {
				if _,known:=groups.get(sha);known {decided[sha]=true}
			}
		}else{
			decided=make(map[[32]byte]bool,groups.decided())
			for sha:=range groups.win {decided[sha]=true}
			for sha:=range groups.wide {decided[sha]=true}
		}
		groups.mu.RUnlock()
	}else{
		_,decided,err=s.agLive()
		if err!=nil{return err}
	}'''
Path(sys.argv[2]).write_text(s[:a]+'var ma2924Selective atomic.Bool\n\n'+x.replace(k,v,1)+s[b:])
