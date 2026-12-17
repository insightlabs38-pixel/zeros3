from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4868-clean-cold-catalog-") as d:
    f=Path(d)/"trial.go"
    prior=Path(__file__).resolve().parent.parent/"ma4862/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
def once(s,q,r):
    assert s.count(q)==1,q
    return s.replace(q,r)
q="func (s *Store) scanSnapshotCatalog(full func(id string) bool, notePage func([32]byte)) (valid []snapshotCatalogEntry, issues []VerifyIssue) {"
s=once(s,q,q+"""
	return s.scanSnapshotCatalogWithPageReuse(full,notePage,false)
}

func (s *Store) scanSnapshotCatalogWithPageReuse(full func(id string) bool, notePage func([32]byte), reuse bool) (valid []snapshotCatalogEntry, issues []VerifyIssue) {""")
i=s.index("\n\tvar pages *decodedCatalogPagesMA4850")
j=s.index("\n\tfor _, e := range ents {",i)
s=s[:i]+"""
	var pages *decodedCatalogPagesMA4850
	var slot **decodedCatalogPagesMA4850
	if reuse {
		slot = &pages
	}
""".rstrip()+s[j:]
s=once(s,"full == nil || full(id), notePage, checked, pages)","full == nil || full(id), notePage, checked, slot)")
s=once(s,"checked map[[32]byte]bool, pages *decodedCatalogPagesMA4850) (e snapshotCatalogEntry,","checked map[[32]byte]bool, slot **decodedCatalogPagesMA4850) (e snapshotCatalogEntry,")
q="e, detail, derr = s.decodeSnapshotCatalogEntryMA4850(id, data, notePage, pages)"
s=once(s,q,"""var pages *decodedCatalogPagesMA4850
	if slot!=nil && bytes.HasPrefix(data,[]byte(snapshotPagesMagic)) {
		if *slot==nil {
			*slot=&decodedCatalogPagesMA4850{enabled:true,probe:true}
		}
		if (*slot).enabled {
			pages=*slot
		}
	}
	"""+q)
s=once(s,"valid, issues := s.scanSnapshotCatalog(func(string) bool { return false }, nil)",
       "valid, issues := s.scanSnapshotCatalogWithPageReuse(func(string) bool { return false }, nil, true)")
s=once(s,"\nvar coldPagesMA4850 atomic.Int32\nvar coldReadsMA4850, coldDecodesMA4850 atomic.Int64\n","\n")
s=once(s,"retained,reads,decodes int","retained int")
s=once(s,"pc.reads++\n    if !pc.enabled {pc.decodes++;return decodeMetadataPage(fresh)}",
       "if !pc.enabled {return decodeMetadataPage(fresh)}")
s=once(s,"\n\tpc.decodes++","")
s=once(s,"\nvar maxDecodedHeldMA4856 atomic.Int64\n","")
for q,r in [
    ("walkMetadataTreeWithDecoderMA4850","walkMetadataTreeWithDecoder"),
    ("decodeStoredSnapshotWithPagesMA4850","decodeStoredSnapshotWithPages"),
    ("decodeSnapshotCatalogEntryMA4850","decodeSnapshotCatalogEntryWithPages"),
    ("decodedCatalogEntryMA4850","decodedCatalogPage"),
    ("decodedCatalogPagesMA4850","decodedCatalogPages"),
]:
    s=s.replace(q,r)
b.write_text(s)
