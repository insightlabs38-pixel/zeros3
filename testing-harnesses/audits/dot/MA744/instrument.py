from pathlib import Path
p=Path("ma744/source/zeros3.go")
src=p.read_text()
old="type nsGen struct {"
assert src.count(old)==1
src=src.replace(old,old+"\n ma744VerifiedVersionsPlusOne int")
a=src.index("func (g *nsGen) check() error")
b=src.index("// nsPage is a parsed page:",a)
chunk=src[a:b]
chunk=chunk.replace("make([][2]int, workers)","make([][3]int, workers)")
chunk=chunk.replace("var buf, scratch []byte","var buf, scratch []byte\n var versionCount int\n var counted *int\n if ma744Count { counted = &versionCount }")
chunk=chunk.replace("nsCheckRows(buf, j.t.hist, g.strs, &scratch, buckets[w])","nsCheckRowsCounted(buf, j.t.hist, g.strs, &scratch, buckets[w], counted)")
end="rows[w][btoi(j.t.hist)] += n\n\t\t\t}\n\t\t})"
assert chunk.count(end)==1
chunk=chunk.replace(end,end.replace("\n\t\t})","\n\t\t\trows[w][2]=versionCount\n\t\t})"))

pin='\tif len(count) != 0 {\n\t\treturn errors.New("namespace generation: rows for an unknown bucket")\n\t}\n'
assert chunk.count(pin)==1
chunk=chunk.replace(pin,pin+'''	if ma744Count {
		totalVersions:=0
		for _,rs:=range rows { totalVersions+=rs[2] }
		g.ma744VerifiedVersionsPlusOne=totalVersions+1
	}
''')
head="func nsCheckRows(b []byte, hist bool, strs []string, scratch *[]byte, buckets map[string]int) (int, error) {"
assert chunk.count(head)==1
chunk=chunk.replace(head,head+"\n return nsCheckRowsCounted(b,hist,strs,scratch,buckets,nil)\n}\n\n"+head.replace("nsCheckRows(", "nsCheckRowsCounted(").replace("buckets map[string]int)","buckets map[string]int,counted *int)"))
pin='*scratch, err = historyRoots(payload, *scratch, strs, func([]byte, [32]byte) {})'
assert chunk.count(pin)==1
chunk=chunk.replace(pin,'''if counted==nil {
				*scratch, err = historyRoots(payload, *scratch, strs, func([]byte, [32]byte) {})
			} else {
				*scratch, err = historyRoots(payload, *scratch, strs, func([]byte, [32]byte) { *counted = *counted + 1 })
			}''')
src=src[:a]+chunk+src[b:]
test=Path("ma742/source/ma742_test.go").read_text()
a=test.index("type ma742Ref struct");b=test.index("func TestMA742ProjectedHistory",a)
project=test[a:b].replace("ma742","ma744").replace("var ma744Sink []ma744Ref\n\n","")
a=src.index("func (s *Store) reachabilityScanOpts")
src=src[:a]+'''var ma744Count,ma744Enabled bool
var ma744Projected int

'''+project+src[a:]
a=src.index("\tvar histObjs []historyNamespaceObject",src.index("func (s *Store) reachabilityScanOpts"))
b=src.index("\n\t// Stage 2:",a)
stock=src[a:b]
c=stock.index("\tif err != nil")
d=stock.index("\tfor _, o := range histObjs")
prefix=stock[:c]
assert prefix.endswith("\t}\n")
prefix=prefix.replace("if o.mark != nil {",'''projected:=false
	if ma744Enabled && obs==nil && o.mark==nil {
		s.mu.Lock()
		v,release,e:=s.nsHistoryView("")
		s.mu.Unlock()
		if e!=nil {return reachabilityResult{},e}
		err=func()error{
			defer release()
			t:=v.base.t
			if t==nil || t.g.ma744VerifiedVersionsPlusOne<=1 || len(v.layers)!=1 || v.layers[0].valid() {
				var e error
				histObjs,e=s.collectHistory(v)
				return e
			}
			projected=true
			ma744Projected++
			want:=t.g.ma744VerifiedVersionsPlusOne-1
			before:=len(steps)
			steps=slices.Grow(steps,want)
			var tmp [8]ma744Ref
			buf:=tmp[:0]
			for v.next(){
				if v.from>=0 {return errors.New("projection admitted an overlay unexpectedly")}
				var e error
				buf,e=ma744Project(v.payload,t.g.strs,buf[:0])
				if e!=nil {return s.nsFailed(e)}
				bucket,key,_:=strings.Cut(string(v.key), "\\x00")
				for _,r:=range buf{steps=append(steps,reachStep{kind:stepManifest,scope:scopeHistory,bucket:bucket,key:key,key2:r.version,uuid:r.id,sha:r.sum})}
			}
			if v.err!=nil {return s.nsFailed(v.err)}
			if len(steps)-before!=want { return errors.New("verified count disagrees with projected count") }
			return nil
		}()
	} else if o.mark != nil {''',1)
suffix=stock[c:d]+'\tif !projected {\n\tsteps = slices.Grow(steps,len(histObjs))\n'+stock[d:]+'\t}\n'
p.write_text(src[:a]+prefix+suffix+src[b:])
