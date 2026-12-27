from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
a='''	for _, name := range names {
		if isRecallJob(name) {'''
b='''	for _, name := range names {
		if byName[name] != nil {
			return sets, nil, nil, fmt.Errorf("archive: %s is given twice", name)
		}
		if isRecallJob(name) {'''
assert a in s;s=s.replace(a,b,1)
a='''			if bySet[m.info.Set] != nil {
				m.Close()
				return sets, nil, nil, fmt.Errorf("archive: %s: a recall of a set that is given otherwise too", name)
			}
			bySet[m.info.Set], byName[name] = m, m
			sets = append(sets, m)'''
b='''			if prior := bySet[m.info.Set]; prior != nil {
				if err := prior.addRecall(m); err != nil {
					m.Close()
					return sets, nil, nil, err
				}
				byName[name] = prior
				continue
			}
			bySet[m.info.Set], byName[name] = m, m
			sets = append(sets, m)'''
assert a in s;s=s.replace(a,b,1)
anchor='// addMedium adds a medium\'s piece as a source of its column;'
i=s.index(anchor)
s=s[:i]+'''// addRecall combines already recorded sources of one immutable set. Their
// recorded digests must agree; if actual media were given, their column
// commitments have already authenticated the target directory.
func (m *mediaSet) addRecall(other *mediaSet) error {
	if m.info.Set != other.info.Set || m.info.Archive != other.info.Archive ||
		m.g != other.g || m.info.BootstrapSHA != other.info.BootstrapSHA ||
		!slices.Equal(m.info.Bootstrap, other.info.Bootstrap) || len(m.sums) != len(other.sums) {
		return errors.New("archive: recall sources disagree on set metadata")
	}
	for j := range m.sums {
		if !slices.Equal(m.sums[j],other.sums[j]) || m.cols != nil && protColumnDigest(other.sums[j]) != m.cols[j] {
			return errors.New("archive: recall sources disagree on slice digests")
		}
	}
	for j := range m.src { m.src[j] = append(m.src[j],other.src[j]...) }
	m.files=append(m.files,other.files...)
	other.files=nil // ownership transferred; the other sources remain readable
	other.Close()
	return nil
}

'''+s[i:]
a='''		m.sums = sums
	}
	if m.boot == nil {'''
b='''		m.sums = sums
	} else {
		// A recall given before this medium has only a recorded digest
		// directory. Bind it to the original column commitments now.
		for j := range m.sums {
			if protColumnDigest(m.sums[j]) != m.cols[j] {
				return bad("recall slice digests disagree with column %d",j)
			}
		}
	}
	if m.boot == nil {'''
assert a in s;s=s.replace(a,b,1)
a='''		info.BootstrapSHA != m.info.BootstrapSHA || info.Slice != m.info.Slice {'''
b='''		info.BootstrapSHA != m.info.BootstrapSHA || info.Slice != m.info.Slice ||
		!slices.Equal(info.Bootstrap,m.info.Bootstrap) {'''
assert a in s;s=s.replace(a,b,1)
# Keep current local recall metadata contract, but length must be exact.
a='''	for j := range m.sums {
		for range m.g.slices(j) {'''
b=a
# only openRecallSet ends with the loop followed by 'for j := range m.g.k + m.g.m'
a='''			m.sums[j], sb = append(m.sums[j], [32]byte(sb[:32])), sb[32:]
		}
	}
	for j := range m.g.k + m.g.m {'''
b='''			m.sums[j], sb = append(m.sums[j], [32]byte(sb[:32])), sb[32:]
		}
	}
	if len(sb)!=0 { return nil, fmt.Errorf("archive: %s: slices.bin has trailing bytes",dir) }
	for j := range m.g.k + m.g.m {'''
assert a in s;s=s.replace(a,b,1)
a='''	Rebuilt  int            `json:"slices_rebuilt,omitempty"`'''
b=a+'''
	ReusedBytes int64 `json:"bytes_reused_from_recall,omitempty"`'''
assert a in s;s=s.replace(a,b,1)
a='''	sets, rest, err := openMedia(media)
	if err != nil {
		return st, err
	}'''
b='''	// A recall cannot stage from itself, including an alias of its directory.
	if dir!="" {
		if fi,e:=os.Stat(dir);e==nil {
			for _,name:=range media { if mi,e:=os.Stat(name);e==nil&&os.SameFile(fi,mi){return st,errors.New("archive: a recall cannot be its own source")} }
		}
	}
	sets, rest, err := openMedia(media)
	if err != nil {
		return st, err
	}'''
# Scope to runRecall rather than any preceding function.
i=s.index('func runRecall(');j=s.index('\n}\n',i)+2;f=s[i:j];assert a in f;f=f.replace(a,b,1)
a='''	want := recallWant(&job, g, func(j, s int) bool { return done[j][s] }, func(j, s int) bool { return len(src(j)) > 0 })'''
b='''	available := func(j,s int)bool{
		for _,x:=range src(j) { if x.done==nil || s<len(x.done)&&x.done[s] { return true } }
		return false
	}
	recalled:=func(j,s int)bool{
		for _,x:=range src(j) { if x.done!=nil&&s<len(x.done)&&x.done[s]{return true} }
		return false
	}
	want := recallWant(&job, g, func(j, s int) bool { return done[j][s]||recalled(j,s) }, available)'''
assert a in f;f=f.replace(a,b,1)
a='''		if !planOnly && rm.Given && len(todo) > 0 {
			n, err := stageColumn(dir, g, j, todo, src(j), given.sums[j])
			rm.Staged += n
			for _, s := range todo[:n] {'''
b='''		if !planOnly && rm.Given && len(todo) > 0 {
			// A prior recall may have only some slices of this column.
			have:=make([]int,0,len(todo))
			for _,s:=range todo{if available(j,s){have=append(have,s)}}
			n, err := stageColumnTracked(dir, g, j, have, src(j), given.sums[j], &st.ReusedBytes)
			rm.Staged += n
			for _, s := range have[:n] {'''
assert a in f;f=f.replace(a,b,1)
a2='''		rm.Extents, rm.ReadSpan, rm.Seconds = geo.extents(g, j, todo)'''
b2='''		physical := make([]int,0,len(todo))
		for _,s:=range todo { if !recalled(j,s){physical=append(physical,s)} }
		rm.Extents, rm.ReadSpan, rm.Seconds = geo.extents(g, j, physical)'''
assert a2 in f;f=f.replace(a2,b2,1)
s=s[:i]+f+s[j:]
a='''func stageColumn(dir string, g protGeom, j int, todo []int, src []mediaSource, sums [][32]byte) (n int, err error) {
	col, err := os.OpenFile'''
b='''func stageColumn(dir string, g protGeom, j int, todo []int, src []mediaSource, sums [][32]byte) (n int, err error) {
	return stageColumnTracked(dir,g,j,todo,src,sums,nil)
}

func stageColumnTracked(dir string,g protGeom,j int,todo []int,src []mediaSource,sums [][32]byte,reused *int64)(n int,err error){
	if len(todo)==0{return 0,nil}
	src=slices.Clone(src)
	slices.SortStableFunc(src,func(a,b mediaSource)int{return cmp.Compare(b2i(a.done==nil),b2i(b.done==nil))})
	col, err := os.OpenFile'''
assert a in s;s=s.replace(a,b,1)
i=s.index('func stageColumnTracked(');j=s.index('\n}\n',i)+2;f=s[i:j]
f=f.replace('var pending []byte','var pending []byte\n\tvar pendingReuse int64',1)
f=f.replace('n += len(pending) / 4\n\t\tpending = pending[:0]','n += len(pending) / 4\n\t\tif reused != nil { *reused += pendingReuse };pendingReuse=0\n\t\tpending = pending[:0]',1)
a='''		ok := false
		for _, x := range src {
			if _, err := x.f.ReadAt(b, x.off+lo); err == nil && sha256.Sum256(b) == sums[s] {
				ok = true
				break
			}
		}'''
b='''		ok, fromRecall := false,false
		for _, x := range src {
			if x.done!=nil && (s>=len(x.done)||!x.done[s]) { continue }
			if _, err := x.f.ReadAt(b, x.off+lo); err == nil && sha256.Sum256(b) == sums[s] {
				ok,fromRecall = true,x.done!=nil
				break
			}
		}'''
assert a in f;f=f.replace(a,b,1)
f=f.replace('pending = binary.LittleEndian.AppendUint32(pending, uint32(s))','pending = binary.LittleEndian.AppendUint32(pending, uint32(s))\n\t\tif fromRecall{pendingReuse+=hi-lo}',1)
s=s[:i]+f+s[j:]
Path(sys.argv[2]).write_text(s)
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
