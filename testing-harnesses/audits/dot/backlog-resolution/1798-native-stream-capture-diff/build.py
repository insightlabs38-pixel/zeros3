from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 if s.count(a)!=1:raise ValueError((a[:100],s.count(a)))
 s=s.replace(a,b)
one('''	entries [][]snapshotEntryV1 // by member: a snapshot's
	open    []bool''','''	entries [][]snapshotEntryV1 // by member: a snapshot's
	catalogs []*snapCatalog // pinned immutable catalogs, only for diff
	open    []bool''')
anchor='// captureSideNow opens what the store has of the members at one moment, with nothing made.'
one(anchor,'''// captureDiffSideAt holds exact immutable members without materializing a
// catalog descriptor just to compare it. Other capture consumers retain the
// original materialized helper. Verify commitment after acquiring the pin.
func(s *Store) captureDiffSideAt(series string,gen uint64)(_ *captureSide,err error){
	c,e:=s.CaptureAt(series,gen,false);if e!=nil{return nil,e}
	x:=&captureSide{name:fmt.Sprintf("%s@%d",c.Series,c.Generation),members:c.Members,hold:newArchivePinned(),entries:make([][]snapshotEntryV1,len(c.Members)),catalogs:make([]*snapCatalog,len(c.Members)),open:make([]bool,len(c.Members))}
	defer func(){if err!=nil{x.hold.close()}}()
	for i:=range x.members{
		m:=&x.members[i]
		if m.Kind=="snapshot" {
			v:=x.hold.snaps[m.ID]
			if v==nil {
				v=&SnapshotView{s:s,unpin:s.snapPin(m.ID)}
				x.hold.snaps[m.ID]=v
			}
			cat,e:=s.snapCatalogAt(m.ID);if e!=nil{return nil,e}
			if cat!=nil{v.d=cat.head();x.catalogs[i]=cat}else{
				d,e:=s.readSnapshot(m.ID);if e!=nil{return nil,e}
				v.d=d;x.entries[i]=d.Entries
			}
		}else{root:=m.root();if _,e=x.hold.open(s,&root);e!=nil{return nil,e}}
		if e=s.captureHas(m);e!=nil{return nil,fmt.Errorf("member %s: %w",m.Name,e)}
	}
	return x,nil
}

'''+anchor)
one('''	for j := range x.entries[i] {
		n += x.entries[i][j].Size
	}''','''	if i<len(x.catalogs)&&x.catalogs[i]!=nil{return x.catalogs[i].bytes}
	for j := range x.entries[i] {
		n += x.entries[i][j].Size
	}''')
one('''	a, err := s.captureSideAt(series, gen)
	if err != nil {''','''	a, err := s.captureDiffSideAt(series, gen)
	if err != nil {''')
# CaptureDiff b assignment unique
one('b, err = s.captureSideAt(id, gen)','b, err = s.captureDiffSideAt(id, gen)')
one('''			var old []snapshotEntryV1
			if was != nil {
				old = a.entries[i]
			}
			if err = s.snapCompare(old, b.entries[j], &x, limit, need); was != nil && x.Added+x.Removed+x.Changed == 0 {''','''			var old []snapshotEntryV1
			var ca,cb *snapCatalog
			if was != nil {
				old = a.entries[i]
				if i<len(a.catalogs){ca=a.catalogs[i]}
			}
			if j<len(b.catalogs){cb=b.catalogs[j]}
			if ca!=nil||cb!=nil{err=s.snapCompareCursors(ca,old,cb,b.entries[j],&x,limit,need)}else{err=s.snapCompare(old,b.entries[j],&x,limit,need)}
			if was != nil && x.Added+x.Removed+x.Changed == 0 {''')
# Adapt the actually qualified reference cursor code and add mixed legacy.
ref=Path('/tmp/zs-resume/studies/1786/regression_test.go').read_text()
a=ref.index('func streamSnapCompare1786');b=ref.index('func TestBacklogNativeStreamSnapDiff1786',a);f=ref[a:b]
f=f.replace('func streamSnapCompare1786(s *Store, a, b *snapCatalog, x *CaptureMemberDiff, limit int, need func([]bundleChunkDesc)) error {','func(s *Store) snapCompareCursors(a *snapCatalog,old []snapshotEntryV1,b *snapCatalog,now []snapshotEntryV1,x *CaptureMemberDiff,limit int,need func([]bundleChunkDesc))error{')
old='''seq := func(c *snapCatalog, e *error) iter.Seq2[string, snapRow] {
		return func(yield func(string, snapRow) bool) {
			*e = s.snapRows(c, func(k string, r *snapRow) error {
				if !yield(k, *r) {
					return fmt.Errorf("stopped")
				}
				return nil
			})
		}
	}
	an, as := iter.Pull2(seq(a, &ea))
	defer as()
	bn, bs := iter.Pull2(seq(b, &eb))'''
new='''seq:=func(c *snapCatalog,rows []snapshotEntryV1,e *error)iter.Seq2[string,snapRow]{
		return func(yield func(string,snapRow)bool){
			if c!=nil{
				*e=s.snapRows(c,func(k string,r *snapRow)error{if !yield(k,*r){return io.EOF};return nil})
				return
			}
			for _,r:=range rows{
				id,ok:=nsParseUUID(r.ManifestUUID);sum,err:=decodeHexSHA256(r.ManifestSHA256);if !ok||err!=nil{*e=errSnapshotCorrupt;return}
				if !yield(r.Key,snapRow{man:id,sha:sum,size:r.Size,etag:r.ETag,ctype:r.ContentType}){return}
			}
		}
	}
	an,as:=iter.Pull2(seq(a,old,&ea));defer as()
	bn,bs:=iter.Pull2(seq(b,now,&eb))'''
assert f.count(old)==1;f=f.replace(old,new)
assert 'streamSnapCompare1786' not in f
one('// ftDiffKeys returns the keys', '// snapCompareCursors compares fully checked immutable catalog or ordinary descriptor rows.\n'+f+'// ftDiffKeys returns the keys')
Path(sys.argv[2]).write_text(s)
