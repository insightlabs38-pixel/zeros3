from pathlib import Path
import sys
owner, out, fuzz = map(Path, sys.argv[1:])
s=owner.read_text()
def swap(src,a,b):
    if src.count(a)!=1:
        raise SystemExit(f"ambiguous marker {a}: {src.count(a)}")
    return src.replace(a,b)
s=swap(s,'= ix.bucket, ix.mans[i], ix.sums[i]','= ix.bucket, ix.manifestID(i), ix.sums[i]')
s=swap(s,'\tmans       []string   // manifest UUID per key','\tmans       []string   // incumbent manifest UUID per key\n\tpacked [][16]byte // compact manifest UUID per key')
s=swap(s,'// newSnapshotIndex builds','''var ma3171Compact atomic.Bool

func (ix *snapshotIndex) manifestID(i int) string {
    if ix.packed == nil {return ix.mans[i]}
    var buf [36]byte
    return string(nsAppendUUID(buf[:0],ix.packed[i][:]))
}

// newSnapshotIndex builds''')
s=swap(s,'mans: make([]string, len(d.Entries)), sums:', 'sums:')
s=swap(s,'ix.cost = int64(len(d.Entries)) * (16 + 16 + 32 + 48)', '''ix.cost = int64(len(d.Entries)) * (16 + 16 + 32 + 48)
    if ma3171Compact.Load(){
        ix.packed=make([][16]byte,len(d.Entries))
        ix.cost-=48*int64(len(d.Entries))
    }else{
        ix.mans=make([]string,len(d.Entries))
    }''')
s=swap(s,'ix.keys[i], ix.mans[i], ix.sums[i] = e.Key, e.ManifestUUID, sum','''if ix.packed!=nil{
            u,ok:=nsParseUUID(e.ManifestUUID)
            if !ok{return nil,fmt.Errorf("%w: entry %q has a malformed manifest_uuid",errSnapshotCorrupt,e.Key)}
            ix.packed[i]=u
        }else{
            ix.mans[i]=e.ManifestUUID
        }
        ix.keys[i],ix.sums[i]=e.Key,sum''')
(out/'zeros3.go').write_text(s)
(out/'zeros3_fb02_fuzz_test.go').write_text(swap(fuzz.read_text(),'ix.mans[i] != d.Entries[j].ManifestUUID','ix.manifestID(i) != d.Entries[j].ManifestUUID'))
