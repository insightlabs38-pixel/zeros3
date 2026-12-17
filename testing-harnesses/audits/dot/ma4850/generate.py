from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
def once(s,q,r):
    assert s.count(q)==1,q
    return s.replace(q,r)
q="func walkMetadataTree(root [32]byte, read func([32]byte) ([]byte, error), visit func([]byte, *objectEntry) error) (uint64, int, error) {"
s=once(s,q,q+"""
	return walkMetadataTreeWithDecoderMA4850(root, read, visit, nil)
}

func walkMetadataTreeWithDecoderMA4850(root [32]byte, read func([32]byte) ([]byte, error), visit func([]byte, *objectEntry) error,
	decode func([32]byte, []byte) (uint8, []metadataPageEntry, error)) (uint64, int, error) {
	if decode == nil {
		decode = func(_ [32]byte, b []byte) (uint8, []metadataPageEntry, error) { return decodeMetadataPage(b) }
	}""")
i=s.index("func walkMetadataTreeWithDecoderMA4850")
j=s.index("\nfunc verifyMetadataArchive",i)
s=s[:i]+once(s[i:j],"level, rows, err := decodeMetadataPage(data)","level, rows, err := decode(sum,data)")+s[j:]
q="func (s *Store) decodeStoredSnapshot(data []byte, notePage func([32]byte)) (snapshotDescriptorV1, []byte, error) {"
s=once(s,q,q+"""
	return s.decodeStoredSnapshotWithPagesMA4850(data,notePage,nil)
}

func (s *Store) decodeStoredSnapshotWithPagesMA4850(data []byte, notePage func([32]byte), pc *decodedCatalogPagesMA4850) (snapshotDescriptorV1, []byte, error) {""")
i=s.index("func (s *Store) decodeStoredSnapshotWithPagesMA4850")
j=s.index("\nfunc (s *Store) publishSnapshot(",i)
m=s[i:j]
m=once(m,"rows, _, err := walkMetadataTree(i.root,","""var hook func([32]byte, []byte) (uint8, []metadataPageEntry, error)
	if pc!=nil {
		hook=pc.decode
	}
	rows, _, err := walkMetadataTreeWithDecoderMA4850(i.root,""")
m=once(m,"return nil\n\t})","return nil\n\t},hook)")
s=s[:i]+m+s[j:]
s=once(s,"""	checked := map[[32]byte]bool{} // pages this scan already re-read with their digest
	for _, e := range ents {""","""	checked := map[[32]byte]bool{} // pages this scan already re-read with their digest
	var pages *decodedCatalogPagesMA4850
	if m:=coldPagesMA4850.Load();m!=0 {
		pages = &decodedCatalogPagesMA4850{enabled:m==2}
		defer func() { coldReadsMA4850.Add(int64(pages.reads)); coldDecodesMA4850.Add(int64(pages.decodes)) }()
	}
	for _, e := range ents {""")
s=once(s,"full == nil || full(id), notePage, checked)","full == nil || full(id), notePage, checked, pages)")
s=once(s,"full bool, notePage func([32]byte), checked map[[32]byte]bool) (e snapshotCatalogEntry,","full bool, notePage func([32]byte), checked map[[32]byte]bool, pages *decodedCatalogPagesMA4850) (e snapshotCatalogEntry,")
s=once(s,"e, detail, derr = s.decodeSnapshotCatalogEntry(id, data, notePage)","e, detail, derr = s.decodeSnapshotCatalogEntryMA4850(id, data, notePage, pages)")
q="func (s *Store) decodeSnapshotCatalogEntry(id string, data []byte, notePage func([32]byte)) (snapshotCatalogEntry, string, error) {"
s=once(s,q,q+"""
	return s.decodeSnapshotCatalogEntryMA4850(id,data,notePage,nil)
}

func (s *Store) decodeSnapshotCatalogEntryMA4850(id string, data []byte, notePage func([32]byte), pc *decodedCatalogPagesMA4850) (snapshotCatalogEntry, string, error) {""")
i=s.index("func (s *Store) decodeSnapshotCatalogEntryMA4850")
j=s.index("\n// snapshotPagesIntact",i)
m=s[i:j]
m=once(m,"s.decodeStoredSnapshot(data,","s.decodeStoredSnapshotWithPagesMA4850(data,")
m=once(m,"\n\t})\n\tif err","\n\t},pc)\n\tif err")
s=s[:i]+m+s[j:]
s=once(s,"s.readSnapshotCatalogEntry(id, s.snapshotPath(id), false, nil, nil)","s.readSnapshotCatalogEntry(id, s.snapshotPath(id), false, nil, nil, nil)")
s+="""

var coldPagesMA4850 atomic.Int32
var coldReadsMA4850, coldDecodesMA4850 atomic.Int64

type decodedCatalogEntryMA4850 struct {
	level uint8
	rows []metadataPageEntry
}
type decodedCatalogPagesMA4850 struct {
    enabled bool
	seen [256][32]byte
	used [256]bool
	cache map[[32]byte]decodedCatalogEntryMA4850
	retained,reads,decodes int
}
func (pc *decodedCatalogPagesMA4850) decode(sum [32]byte, fresh []byte) (uint8, []metadataPageEntry, error) {
	// walkMetadataTree still reads the current file and matches SHA first.
	pc.reads++
    if !pc.enabled {pc.decodes++;return decodeMetadataPage(fresh)}
	if hit,ok:=pc.cache[sum];ok {
		return hit.level,hit.rows,nil
	}
	pc.decodes++
	level,rows,err:=decodeMetadataPage(fresh)
	if err!=nil {return level,rows,err}
	slot:=sum[0]
	repeat:=pc.used[slot]&&pc.seen[slot]==sum
	pc.used[slot]=true
	pc.seen[slot]=sum
	if repeat {
		// Conservative requested/estimated footprint, not allocator metrics.
		size:=1024+256*cap(rows)
		for _,row:=range rows {
			size+=2*cap(row.key)
			if row.object!=nil{
				e:=row.object
				size+=2*(len(e.contentType)+len(e.etag)+len(e.manifestUUID))
			}
		}
		if size<=(1<<20)-pc.retained {
			if pc.cache==nil {pc.cache=make(map[[32]byte]decodedCatalogEntryMA4850)}
			pc.cache[sum]=decodedCatalogEntryMA4850{level,rows}
			pc.retained+=size
		}
	}
	return level,rows,nil
}
"""
b.write_text(s)
