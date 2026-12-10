from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func repSeekRead(');b=s.index('type repClip struct',a);z=s[a:b]
needle='''	workers := min(runtime.GOMAXPROCS(0), 4)
	restarts, minPiece := sk.restarts()'''
new='''	workers := min(runtime.GOMAXPROCS(0), 4)
	z,compact := sk.(*zsSeek)
	compact=compact&&ma825Mode!=0
	var restarts []int64
	minPiece:=int64(512<<10)
	if !compact{restarts,minPiece=sk.restarts()}'''
assert z.count(needle)==1;z=z.replace(needle,new)
old='''		i, _ := slices.BinarySearch(restarts, next)
		if i == len(restarts) || restarts[i] >= off+n-minPiece/2 {
			break
		}
		cuts, next = append(cuts, restarts[i]), restarts[i]+target'''
new='''		var at int64
		if compact {
			i:=sort.Search(len(z.segs),func(i int)bool{return z.segs[i].off>=next})
			for i<len(z.segs)&&z.segs[i].block<0{i++}
			if i==len(z.segs){break}
			at=z.segs[i].off
		}else{
			i,_:=slices.BinarySearch(restarts,next)
			if i==len(restarts){break}
			at=restarts[i]
		}
		if at >= off+n-minPiece/2 {break}
		cuts,next=append(cuts,at),at+target'''
assert z.count(old)==1;z=z.replace(old,new)
z=z.replace('cuts = append(cuts, off+n)','cuts = append(cuts, off+n)\n if ma825Cuts!=nil{ma825Cuts(cuts)}',1)
s=s[:a]+'var ma825Mode int\nvar ma825Cuts func([]int64)\n\n'+z+s[b:]
a=s.index('func newZsSeek(');b=s.index('func boolInt',a);z=s[a:b]
old='''	for _, sg := range segs {
		if sg.block >= 0 {
			z.rs = append(z.rs, sg.off)
		}
	}'''
new='''	if ma825Mode==0{
		for _, sg := range segs {
			if sg.block >= 0 {
				z.rs = append(z.rs, sg.off)
			}
		}
	}'''
assert z.count(old)==1;z=z.replace(old,new)
p.unlink();p.write_text(s[:a]+z+s[b:])
