from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) authFiles(')
b=s.index('func (s *Store) authLegacyFiles(',a)
x=s[a:b]
k='	live, decided, err := s.agLive()'
assert x.count(k)==1
v='''	if mode:=ma2926Mode.Load();mode!=0 {
		if err:=s.agRefresh();err!=nil{return nil,err}
		x:=&s.auth.ag
		x.mu.RLock()
		out:=slices.DeleteFunc(files,func(sha [32]byte)bool{_,has:=x.get(sha);return has})
		if mode==2 {
			count:=0
			for _,l:=range x.win {if l.kind==agRecordFrame{count++}}
			for _,l:=range x.wide {if l.kind==agRecordFrame{count++}}
			out=slices.Grow(out,count)
		}
		for sha,l:=range x.win {if l.kind==agRecordFrame{out=append(out,sha)}}
		for sha,l:=range x.wide {if l.kind==agRecordFrame{out=append(out,sha)}}
		x.mu.RUnlock()
		slices.SortFunc(out, func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
		return out,nil
	}
'''
assert x.count(k)==1
Path(sys.argv[2]).write_text(s[:a]+'var ma2926Mode atomic.Uint32\n\n'+x.replace(k,v+k,1)+s[b:])
