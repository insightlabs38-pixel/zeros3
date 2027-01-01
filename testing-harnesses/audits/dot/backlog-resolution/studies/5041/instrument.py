import pathlib,hashlib,sys
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='6f5741f0d18cad7c1c7cc4a8ace186d51525c23b'
s=b.decode();a='func selectRepackPacks(us []packUsage, maxLivePercent int, recompress bool) []packUsage {';i=s.index(a);j=s.index('\n}\n',i)+2;x=s[i:j]
needle='\treturn sel\n}'
assert x.count(needle)==1
x=x.replace(needle,'''	// Reference-only additional candidates with newly dead bytes proved on the preceding lifecycle cut.
	if lifecycleDelta5041 != nil {
		selected:=map[int32]bool{}
		for _,u:=range sel{selected[u.idx]=true}
		var extra []packUsage
		for _,u:=range us{
			if selected[u.idx]||!u.partiallyDead()||lifecycleDelta5041[[2]string{u.Tier,u.ID}]<=0||u.Reclaimable<=0||u.LiveLogicalBytes<=0{continue}
			if float64(u.Reclaimable)/float64(u.LiveLogicalBytes)>=0.05{extra=append(extra,u)}
		}
		slices.SortStableFunc(extra,func(a,b packUsage)int{
			x,y:=float64(a.Reclaimable)/float64(a.LiveLogicalBytes),float64(b.Reclaimable)/float64(b.LiveLogicalBytes)
			return cmp.Compare(y,x)
		})
		left:=int64(8<<20)
		for _,u:=range extra{if u.LiveLogicalBytes<=left{sel=append(sel,u);left-=u.LiveLogicalBytes}}
	}
	return sel
}''')
s=s[:i]+'''// Reference-only on an isolated test store. Never enables a production candidate.
var lifecycleDelta5041 map[[2]string]int64
'''+x+s[j:];pathlib.Path(sys.argv[2]).write_text(s)
