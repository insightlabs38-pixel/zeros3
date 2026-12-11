from pathlib import Path
r=Path(__file__).resolve().parent;g=r.parent/'ma1612'/'generate.py'
exec(compile(g.read_text(),str(g),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
a=s.index('func (s *Store) ListMultipartUploads(')
b=s.index('// multipartETag implements',a)
t=s[a:b]
x='''	slices.SortFunc(out,func(a,b *multipartUpload)int{
		if c:=cmp.Compare(a.key,b.key);c!=0{return c}
		return cmp.Compare(a.uploadID,b.uploadID)
	})'''
assert t.count(x)==1
t=t.replace(x,'''	if ma1613Top && delimiter=="" && maxUploads<len(out)/4 {
		out=ma1613Keep(out,maxUploads+1)
	}
	slices.SortFunc(out,ma1613Compare)''')
helper='''
var ma1613Top bool

func ma1613Compare(a,b *multipartUpload)int{
	if c:=cmp.Compare(a.key,b.key);c!=0{return c}
	return cmp.Compare(a.uploadID,b.uploadID)
}

// Keep k smallest actual rows, plus the caller's sentinel. All
// grouping stays on the full sort path. The selected prefix is
// still sorted before emitting it.
func ma1613Keep(out []*multipartUpload,k int)[]*multipartUpload{
	keep:=out[:k]
	down:=func(root int){
		for {
			i:=2*root+1
			if i>=k{return}
			if i+1<k&&ma1613Compare(keep[i],keep[i+1])<0{i++}
			if ma1613Compare(keep[root],keep[i])>=0{return}
			keep[root],keep[i]=keep[i],keep[root]
			root=i
		}
	}
	for i:=k/2-1;i>=0;i--{down(i)}
	for _,u:=range out[k:]{
		if ma1613Compare(u,keep[0])<0{keep[0]=u;down(0)}
	}
	return keep
}

'''
p.write_text(s[:a]+t+helper+s[b:])
s=p.read_text()
x='var ma1613Top bool'
assert s.count(x)==1
s=s.replace(x,'var ma1613Top bool\nvar ma1615Ratio int\nvar ma1615Hits atomic.Int64')
x='''if ma1613Top && delimiter=="" && maxUploads<len(out)/4 {
		out=ma1613Keep'''
assert s.count(x)==1
s=s.replace(x,'''if ma1613Top && delimiter=="" && maxUploads<len(out)/ma1615Ratio {
		ma1615Hits.Add(1)
		out=ma1613Keep''')
p.write_text(s)
