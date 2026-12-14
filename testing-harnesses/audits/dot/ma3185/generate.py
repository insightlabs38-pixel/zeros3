from pathlib import Path
import sys
owner,oldpatch,out=map(Path,sys.argv[1:])
s=owner.read_text()
def sub(a,b):
    global s
    if s.count(a)!=1:raise SystemExit(f"pinned marker changed {a[:90]}")
    s=s.replace(a,b)
patch=oldpatch.read_text()
a=patch.index('+// Hash the exact legacy frame')
b=patch.index(' func (s *Store) decodeStoredSnapshot',a)
helpers='\n'.join(line[1:] for line in patch[a:b].splitlines() if line.startswith('+'))+'\n'
old='func (s *Store) decodeStoredSnapshot(data []byte, notePage func([32]byte)) (snapshotDescriptorV1, []byte, error) {'
new='''var ma3185Mode atomic.Uint32

'''+helpers+old+'''
    return s.decodeStoredSnapshotMode(data,notePage,true)
}

func (s *Store) decodeStoredSnapshotMode(data []byte,notePage func([32]byte),needPortable bool)(snapshotDescriptorV1,[]byte,error){
'''
sub(old,new)
sub('''		d.Entries = append(d.Entries, snapshotEntryV1{Key: string(key), ManifestUUID: entry.manifestUUID,''','''        if len(d.Entries)==0 && ma3185Mode.Load()&2!=0{
            d.Entries=make([]snapshotEntryV1,0,min(i.rows,4096))
        }
        d.Entries = append(d.Entries, snapshotEntryV1{Key: string(key), ManifestUUID: entry.manifestUUID,''')
sub('''	legacy, err := encodeSnapshotDescriptor(d)
	if err != nil || sha256.Sum256(legacy) != i.legacy {''','''    if !needPortable{
        sum,err:=snapshotPortableIdentityHash(d)
        if err!=nil||sum!=i.legacy{return d,nil,fmt.Errorf("%w: paged snapshot disagrees with its portable identity",errSnapshotCorrupt)}
        return d,nil,nil
    }
    legacy, err := encodeSnapshotDescriptor(d)
    if err != nil || sha256.Sum256(legacy) != i.legacy {''')
sub('d, _, _, err := s.readSnapshotFrameStat(id)','d, _, _, err := s.readSnapshotFrameStatMode(id,ma3185Mode.Load()&1==0)')
sub('d, _, fi, err := s.readSnapshotFrameStat(id)','d, _, fi, err := s.readSnapshotFrameStatMode(id,ma3185Mode.Load()&1==0)')
old='func (s *Store) readSnapshotFrameStat(id string) (snapshotDescriptorV1, []byte, os.FileInfo, error) {'
sub(old,old+'''
    return s.readSnapshotFrameStatMode(id,true)
}
func (s *Store) readSnapshotFrameStatMode(id string,needPortable bool)(snapshotDescriptorV1,[]byte,os.FileInfo,error){''')
sub('d, legacy, err := s.decodeStoredSnapshot(data, func(sum [32]byte) {','d, legacy, err := s.decodeStoredSnapshotMode(data, func(sum [32]byte) {')
sub('''			pages = append(pages, sum)
		}
	})
	if err != nil {
		return snapshotDescriptorV1{}, nil, nil, err
	}''','''            pages=append(pages,sum)
        }
    },needPortable)
    if err!=nil{return snapshotDescriptorV1{},nil,nil,err}''')
out.write_text(s)
