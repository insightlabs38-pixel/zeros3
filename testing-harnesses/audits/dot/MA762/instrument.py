from pathlib import Path
s=Path("ma758/source/zeros3.go").read_text().replace("ma758","ma762")
a=s.index("func (s *Store) decodeStoredSnapshotMode(")
b=s.index("func (s *Store) publishSnapshot(",a)
p=s[a:b]
old="\trows, _, err := ma762WalkMetadataTree(i.root,"
assert p.count(old)==1
p=p.replace(old,"\tvar scratch bytes.Buffer\n"+old)
old='return readBoundedFile(filepath.Join(dir, hex.EncodeToString(sum[:])), metaPageLimit)'
assert p.count(old)==1
p=p.replace(old,'''path:=filepath.Join(dir,hex.EncodeToString(sum[:]))
		if ma762Mode&1==0 {return readBoundedFile(path,metaPageLimit)}
		f,e:=os.Open(path)
		if e!=nil{return nil,e}
		defer f.Close()
		scratch.Reset()
		_,e=scratch.ReadFrom(io.LimitReader(f,metaPageLimit+1))
		return scratch.Bytes(),e''')
s=s[:a]+p+s[b:]
a=s.index("func (s *Store) scanSnapshotsWithPages(")
b=s.index("type snapshotPagesGCReport",a)
p=s[a:b]
x=p.index("\tif ma762Mode != 0")
y=p.index("\tdefer func()",x)
p=p[:x]+p[y:]
t="\t\tma762Last = [4]int{}"
assert p.count(t)==1
p=p.replace(t,'''		if ma762Footprint {
			runtime.GC()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			ma762Live=m.HeapAlloc
			runtime.KeepAlive(valid)
			runtime.KeepAlive(memo)
		}
'''+t)
t="\tfor _, e := range ents {"
assert p.count(t)==1
p=p.replace(t,'''	if ma762Mode&2!=0 && len(ents)>1 {
		memo=&ma762Memo{mode:2,values:map[[32]byte]ma762Value{},seen:map[[32]byte]bool{}}
	}
'''+t)
s=s[:a]+"var ma762Footprint bool\nvar ma762Live uint64\n\n"+p+s[b:]
Path("ma762/source/zeros3.go").write_text(s)

x=Path("ma758/source/ma758_test.go").read_text().replace("ma758","ma762").replace("MA758","MA762")
x=x.replace("arm <= 2","arm < 4").replace("slot := range 3","slot := range 4").replace("(round + slot) % 3","(round + slot) % 4")
y='''ma762Mode = arm
					runtime.GC()'''
assert x.count(y)==1
x=x.replace(y,'''ma762Mode=arm
					runtime.GC()
					var pre runtime.MemStats
					runtime.ReadMemStats(&pre)
					ma762Footprint=true
					foot,problem:=s.scanSnapshots()
					ma762Footprint=false
					if len(problem)!=0||!reflect.DeepEqual(foot,want){t.Fatal("footprint pass differs")}
					retained:=int64(ma762Live)-int64(pre.HeapAlloc)
					foot=nil
					runtime.GC()''')
x=x.replace("range 10 {","range 8 {").replace("reads != 10*visitCount","reads != 8*visitCount")
x=x.replace("alloc_B=%d\", mode, arm", "alloc_B=%d retained_B=%d\", mode, arm")
assert x.count("b.TotalAlloc-a.TotalAlloc)")==1
x=x.replace("b.TotalAlloc-a.TotalAlloc)","b.TotalAlloc-a.TotalAlloc,retained)")
Path("ma762/source/ma762_test.go").write_text(x)
