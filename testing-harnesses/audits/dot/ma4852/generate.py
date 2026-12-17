from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
def once(s,q,r):
    assert s.count(q)==1,q
    return s.replace(q,r)
q="func walkMetadataTree(root [32]byte, read func([32]byte) ([]byte, error), visit func([]byte, *objectEntry) error) (uint64, int, error) {"
s=once(s,q,q+"""
	return walkMetadataTreeWithRootMA4852(root,read,visit,nil)
}

func walkMetadataTreeWithRootMA4852(root [32]byte, read func([32]byte) ([]byte, error), visit func([]byte, *objectEntry) error,
	noteRoot func(uint8,[]metadataPageEntry)) (uint64, int, error) {""")
q="""		level, rows, err := decodeMetadataPage(data)
		if err != nil {
			return 0, err
		}
		if expectedLevel"""
s=once(s,q,"""		level, rows, err := decodeMetadataPage(data)
		if err != nil {
			return 0, err
		}
		if expectedLevel < 0 && noteRoot != nil {
			noteRoot(level,rows)
		}
		if expectedLevel""")
i=s.index("func (s *Store) decodeStoredSnapshot(")
j=s.index("\nfunc (s *Store) publishSnapshot(",i)
m=s[i:j]
m=once(m,"rows, _, err := walkMetadataTree(i.root,","""mode := pagedGrowthMA4852.Load()
	var rootMatches bool
	var hint func(uint8,[]metadataPageEntry)
	if mode==2 && i.rows>=4096 && i.rows<=32768 {
		hint=func(level uint8,rows []metadataPageEntry){
			if level==0 {
				rootMatches=uint64(len(rows))==i.rows
				return
			}
			var count uint64
			for _,row:=range rows {
				if row.count>i.rows-count{return}
				count+=row.count
			}
			rootMatches=count==i.rows
		}
	}
	rows, _, err := walkMetadataTreeWithRootMA4852(i.root,""")
q="""		d.Entries = append(d.Entries, snapshotEntryV1{Key: string(key), ManifestUUID: entry.manifestUUID,"""
m=once(m,q,"""		if len(d.Entries)==1024 && i.rows>=4096 && i.rows<=32768 && (mode==1 || (mode==2 && rootMatches)) {
			entries:=make([]snapshotEntryV1,len(d.Entries),int(i.rows))
			copy(entries,d.Entries)
			d.Entries=entries
		}
"""+q)
m=once(m,"return nil\n\t})","return nil\n\t},hint)")
s=s[:i]+m+s[j:]
assert '"sync/atomic"' in s
s+="\nvar pagedGrowthMA4852 atomic.Int32\n"
b.write_text(s)
