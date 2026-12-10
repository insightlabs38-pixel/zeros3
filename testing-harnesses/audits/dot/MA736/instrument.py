from pathlib import Path
f=Path("ma736/source/zeros3.go")
s=f.read_text()
a=s.index("func (s *Store) collectHistory(")
b=s.index("// nsFailed",a)
src=Path("ma733/source/zeros3.go").read_text()
x=src.index("func (s *Store) collectHistory(")
y=src.index("// nsFailed",x)
candidate=src[x:y].replace("collectHistory(", "ma736DirectHistory(",1)
s=s[:a]+'''var ma736Mode int
var ma736Meter *[2]uint64

func (s *Store) ma736StreamHistory(v *nsView[[]*historyVersionEntry], f func(string, string, *historyVersionEntry)) error {
	for v.next() {
		list, err := v.value()
		if err != nil {
			return s.nsFailed(err)
		}
		bucket,key,_:=strings.Cut(string(v.key), "\\x00")
		for _,v:=range list { f(bucket,key,v) }
	}
	return s.nsFailed(v.err)
}

'''+candidate+s[a:]
needle='func (s *Store) collectHistory(v *nsView[[]*historyVersionEntry]) ([]historyNamespaceObject, error) {\n'
assert s.count(needle)==1
s=s.replace(needle,needle+'''	if ma736Mode==1 { return s.ma736DirectHistory(v) }
''')
a=s.index("\tvar histObjs []historyNamespaceObject",s.index('func (s *Store) reachabilityScanOpts('))
b=s.index("\n\t// Stage 2:",a)
stock=s[a:b]
s=s[:a]+'''	var ma736Before runtime.MemStats
	if ma736Meter!=nil { runtime.ReadMemStats(&ma736Before) }
	if ma736Mode==2 && obs==nil {
		appendStep:=func(bucket,key string, e *historyVersionEntry){
			steps=append(steps,reachStep{kind:stepManifest,scope:scopeHistory,bucket:bucket,key:key,key2:e.versionID,uuid:e.manifestUUID,sha:e.manifestSHA256})
		}
		if o.mark!=nil {
			err=s.ma736StreamHistory(o.mark.ep.hist,appendStep)
		} else {
			s.mu.Lock()
			v,release,e:=s.nsHistoryView("")
			s.mu.Unlock()
			if e!=nil{return reachabilityResult{},e}
			err=s.ma736StreamHistory(v,appendStep)
			release()
		}
		if err!=nil { return reachabilityResult{},err }
	} else {
'''+stock+'''	}
	if ma736Meter!=nil {
		var after runtime.MemStats
		runtime.ReadMemStats(&after)
		ma736Meter[0]=after.TotalAlloc-ma736Before.TotalAlloc
		ma736Meter[1]=after.Mallocs-ma736Before.Mallocs
	}
'''+s[b:]
f.write_text(s)
