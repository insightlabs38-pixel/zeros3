from pathlib import Path
s=Path("ma754/source/zeros3.go").read_text()
a=s.index("func walkMetadataTree(")
b=s.index("func verifyMetadataArchive(",a)
part=s[a:b]
line=part[:part.index("\n")]
head=line[:-2]
assert head.startswith("func walkMetadataTree(")
p=head.index(") (uint64, int, error)")
sig=head[:p]+", memo *ma758Memo"+head[p:]
sig=sig.replace("walkMetadataTree(", "ma758WalkMetadataTree(",1)
old='level, rows, err := decodeMetadataPage(data)'
assert part.count(old)==1
part=part.replace(old,'level, rows, err := memo.decode(sum,data)')
part=head+''' {
	return ma758WalkMetadataTree(root,read,visit,nil)
}

'''+sig+" {"+part[len(line):]
s=s[:a]+'''const ma758Budget=2<<20
var ma758Mode int
var ma758Last [4]int
type ma758Value struct{ level uint8; rows []metadataPageEntry }
type ma758Memo struct{
 values map[[32]byte]ma758Value
 seen map[[32]byte]bool
 mode,bytes,hits,decoded int
}
func(m *ma758Memo) decode(sum [32]byte,data []byte)(uint8,[]metadataPageEntry,error){
	if m==nil{return decodeMetadataPage(data)}
	if v,ok:=m.values[sum];ok{m.hits++;return v.level,v.rows,nil}
	level,rows,err:=decodeMetadataPage(data)
	m.decoded++
	if err!=nil||len(m.values)>=64{return level,rows,err}
	if m.mode==2&&!m.seen[sum]{
		if len(m.seen)<128{m.seen[sum]=true}
		return level,rows,err
	}
	// Conservative accounting for owned key buffers and decoded projected
	// values. The limit is an estimate, not a process RSS bound.
	size:=128+128*cap(rows)
	for _,r:=range rows{
		size+=cap(r.key)+32
		if e:=r.object;e!=nil{size+=160+len(e.manifestUUID)+len(e.etag)+len(e.contentType)+96}
	}
	if size<=ma758Budget-m.bytes{
		m.values[sum]=ma758Value{level:level,rows:rows}
		m.bytes+=size
	}
	return level,rows,err
}

'''+part+s[b:]
a=s.index("func (s *Store) decodeStoredSnapshot(")
b=s.index("func (s *Store) publishSnapshot(",a)
d=s[a:b]
d=d.replace("decodeStoredSnapshotMode(data, notePage, true)", "decodeStoredSnapshotMode(data,notePage,true,nil)")
d=d.replace("wantPortable bool) (snapshotDescriptorV1", "wantPortable bool,memo *ma758Memo) (snapshotDescriptorV1")
assert d.count("walkMetadataTree(i.root,")==1
d=d.replace("walkMetadataTree(i.root,", "ma758WalkMetadataTree(i.root,")
needle="\t})\n\tif err != nil || rows != i.rows"
assert d.count(needle)==1
d=d.replace(needle,"\t},memo)\n\tif err != nil || rows != i.rows")
s=s[:a]+d+s[b:]
a=s.index("func (s *Store) scanSnapshotsWithPages(")
b=s.index("type snapshotPagesGCReport",a)
d=s[a:b]
pin="\tdir := filepath.Join(s.root, \"snapshots\")"
assert d.count(pin)==1
d=d.replace(pin,'''	var memo *ma758Memo
	if ma758Mode!=0{
		memo=&ma758Memo{mode:ma758Mode,values:map[[32]byte]ma758Value{}}
		if ma758Mode==2 {memo.seen=map[[32]byte]bool{}}
	}
	defer func(){
		ma758Last=[4]int{}
		if memo!=nil{ma758Last=[4]int{memo.hits,memo.decoded,len(memo.values),memo.bytes}}
	}()
'''+pin)
assert d.count("decodeStoredSnapshotMode(data, notePage, false)")==1
d=d.replace("decodeStoredSnapshotMode(data, notePage, false)","decodeStoredSnapshotMode(data,notePage,false,memo)")
s=s[:a]+d+s[b:]
Path("ma758/source/zeros3.go").write_text(s)

x=Path("ma756/source/ma756_test.go").read_text().replace("MA756","MA758")
x=x.replace('"testing"','"testing"\n"runtime"')
x=x.replace('[]string{"copy", "cluster", "spread", "wide"}','[]string{"one", "cluster", "spread", "wide"}')
x=x.replace('for epoch := range 6 {','snaps:=6;if mode=="one"{snaps=1}\n for epoch := range snaps {')
a=x.index("\t\t\tpageVisits :=")
b=x.index("\n\t\t})",a)
x=x[:a]+'''			ma758Mode=0
			verify:=func(n int) []snapshotDescriptorV1 {
				ma758Mode=n
				out,issues:=s.scanSnapshots()
				if len(issues)!=0||!reflect.DeepEqual(out,want){t.Fatal("native scan evidence changed")}
				return out
			}
			base:=verify(0)
			for arm:=1;arm<=2;arm++ { if !reflect.DeepEqual(base,verify(arm)){t.Fatal("memo changes exact results")} }
			ma758Mode=0
			visitCount:=0
			if _,issues:=s.scanSnapshotsWithPages(func([32]byte){visitCount++});len(issues)!=0||visitCount==0{t.Fatal("invalid page visits")}
			for round:=range 9{
				for slot:=range 3{
					arm:=(round+slot)%3
					ma758Mode=arm
					runtime.GC()
					var a,b runtime.MemStats
					runtime.ReadMemStats(&a)
					start,c0:=time.Now(),df61CPU()
					var out []snapshotDescriptorV1
					reads,hits,maxBytes:=0,0,0
					for range 10{
						var issues []VerifyIssue
						out,issues=s.scanSnapshotsWithPages(func([32]byte){reads++})
						if len(issues)!=0||len(out)!=len(want){t.Fatal("timed scan issues")}
						hits+=ma758Last[0]
						maxBytes=max(maxBytes,ma758Last[3])
						if ma758Last[3]>ma758Budget||ma758Last[2]>64 {t.Fatal("memo bound")}
					}
					wall,cpu:=time.Since(start),df61CPU()-c0
					runtime.ReadMemStats(&b)
					if reads!=10*visitCount||!reflect.DeepEqual(out,want) {t.Fatal("read/correctness invariant")}
					t.Logf("MA758 case=%s arm=%d round=%d slot=%d reads=%d hits=%d max_est_B=%d cpu_us=%d wall_us=%d alloc_B=%d",mode,arm,round,slot,reads,hits,maxBytes,cpu.Microseconds(),wall.Microseconds(),b.TotalAlloc-a.TotalAlloc)
				}
			}'''+x[b:]
x=x.replace('"encoding/hex"','')
Path("ma758/source/ma758_test.go").write_text(x)
