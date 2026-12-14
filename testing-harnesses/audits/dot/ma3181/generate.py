from pathlib import Path
import sys
owner,out,fuzz,adapt=map(Path,sys.argv[1:])
s=owner.read_text()
def sub(src,a,b):
    if src.count(a)!=1:
        raise SystemExit(f"ambiguous pinned marker {a}")
    return src.replace(a,b)
s=sub(s,'= ix.bucket, ix.mans[i], ix.sums[i]','= ix.bucket, ix.manifestID(i), ix.sums[i]')
s=sub(s,'mans       []string   // manifest UUID per key','mans       [][16]byte // canonical manifest UUID per key')
s=sub(s,'mans: make([]string, len(d.Entries))','mans: make([][16]byte, len(d.Entries))')
a=s.index('\t// Two string headers, one digest and one 36-byte UUID')
b=s.index('\tfor i, e := range d.Entries',a)
s=s[:a]+'''    // Key header, binary UUID and digest. An individual lookup formats
    // only the selected UUID; no UUID text is retained by this index.
    ix.cost = int64(len(d.Entries)) * (16 + 16 + 32)
'''+s[b:]
s=sub(s,'ix.keys[i], ix.mans[i], ix.sums[i] = e.Key, e.ManifestUUID, sum','''uuid, ok := nsParseUUID(e.ManifestUUID)
        if !ok {
            return nil, fmt.Errorf("%w: entry %q has a malformed manifest_uuid", errSnapshotCorrupt, e.Key)
        }
        ix.keys[i], ix.mans[i], ix.sums[i] = e.Key, uuid, sum''')
s=sub(s,'func (ix *snapshotIndex) find(key string)', '''func (ix *snapshotIndex) manifestID(i int) string {
    var scratch [36]byte
    return string(nsAppendUUID(scratch[:0], ix.mans[i][:]))
}

func (ix *snapshotIndex) find(key string)''')
out.write_text(s)
adapt.write_text(sub(fuzz.read_text(),'ix.mans[i] != d.Entries[j].ManifestUUID','ix.manifestID(i) != d.Entries[j].ManifestUUID'))
