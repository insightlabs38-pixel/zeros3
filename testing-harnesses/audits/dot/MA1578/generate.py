from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (r *remoteStore) fill(')
b=s.index('// readAt reads p',a)
f=s[a:b]
f='var ma1578Bridge bool\n'+f
f=f.replace('name := r.diskName(key)','''name := r.diskName(key)
	var diskHits map[int64]bool
	if ma1578Bridge && name!="" && len(owned)>=8 {diskHits=make(map[int64]bool)}''')
f=f.replace('p.data = data\n\t\t\t\tr.settle','''p.data = data
				if diskHits!=nil{diskHits[idx]=true}
				r.settle''')
x='''		for hi < len(owned) && owned[hi] == owned[hi-1]+1 && int64(hi-lo) < maxPages {
			hi++
		}
		run := make([]*remotePage, 0, hi-lo)
		dst := make([][]byte, 0, hi-lo)
		for _, idx := range owned[lo:hi] {
			p := pages[idx-first]'''
y='''		gap:=int64(-1)
		for hi<len(owned)&&owned[hi]-owned[lo]<maxPages {
			prev,next:=owned[hi-1],owned[hi]
			if next!=prev+1{
				if gap>=0||next!=prev+2||!diskHits[prev+1]{break}
				gap=prev+1
			}
			hi++
		}
		run := make([]*remotePage, 0, owned[hi-1]-owned[lo]+1)
		dst := make([][]byte, 0, cap(run))
		for _, idx := range owned[lo:hi] {
			if idx==gap+1 && gap>=0 {
				run=append(run,nil)
				dst=append(dst,make([]byte,remotePageBytes))
			}
			p := pages[idx-first]'''
assert f.count(x)==1
f=f.replace(x,y)
f=f.replace('if name != "" {\n\t\t\t\t\tr.disk.put', 'if run[i]==nil {done=i+1;return}\n\t\t\t\tif name != "" {\n\t\t\t\t\tr.disk.put')
x='r.settle(run[done:], cmp.Or(err, errors.New("remote: range ended early")))'
assert f.count(x)==1
f=f.replace(x,'''pending:=run[done:]
				if gap>=0 {pending=slices.DeleteFunc(pending,func(p *remotePage)bool{return p==nil})}
				r.settle(pending, cmp.Or(err, errors.New("remote: range ended early")))''')
p.write_text(s[:a]+f+s[b:])
