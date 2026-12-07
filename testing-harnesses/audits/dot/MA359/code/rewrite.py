from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
def swap(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
swap('	starts []int // validated starts, one per row; all other fields stay in wire\n	bytes  int64\n}', '''	starts []int // -1 for separately witnessed dictionary bodies
	bytes int64
	witnesses []remoteDictionaryWitness359
}
type remoteDictionaryWitness359 struct {off uint64; start, n int; sha [32]byte}
''')
swap('			at := ri.starts[m]\n			end := at + int(binary.LittleEndian.Uint32(row[12:16]))','''			at := ri.starts[m]
			if at < 0 { return remoteReadEntry{off: v,kind: row[8]},true }
			end := at + int(binary.LittleEndian.Uint32(row[12:16]))''')
idx=s.index('// readIndex returns the body\'s verified read index')
s=s[:idx]+'''// detachRemoteDictionaries359 is called after the entire original read
// index has passed its sidecar hash and structural checks.
func (ri *remoteReadIndex) detachRemoteDictionaries359() {
	header := remoteReadIndexHeader + len(ri.starts)*remoteReadIndexEntry
	skip, count := 0,0
	for i := range ri.starts {
		row := ri.wire[remoteReadIndexHeader+i*remoteReadIndexEntry:][:remoteReadIndexEntry]
		n := int(binary.LittleEndian.Uint32(row[12:16]))
		if row[8]==remoteReadRecord && n>=64<<10 {skip+=n;count++}
	}
	if count==0{return}
	compact:=make([]byte,header,len(ri.wire)-skip)
	copy(compact,ri.wire[:header])
	witness:=make([]remoteDictionaryWitness359,0,count)
	for i, at:= range ri.starts {
		row := ri.wire[remoteReadIndexHeader+i*remoteReadIndexEntry:][:remoteReadIndexEntry]
		n := int(binary.LittleEndian.Uint32(row[12:16]))
		data:=ri.wire[at:at+n]
		if row[8]==remoteReadRecord && n>=64<<10 {
			witness=append(witness,remoteDictionaryWitness359{binary.LittleEndian.Uint64(row),at,n,sha256.Sum256(data)})
			ri.starts[i]=-1
		} else {
			ri.starts[i]=len(compact)
			compact=append(compact,data...)
		}
	}
	ri.wire,ri.witnesses=compact,witness
	ri.bytes+=int64(len(witness))*(40+2*int64(bits.UintSize/8))-int64(skip)
}
func (ri *remoteReadIndex) dictionaryBytes359(path string, off uint64, n int) []byte {
	i, ok:=slices.BinarySearchFunc(ri.witnesses,off,func(w remoteDictionaryWitness359, key uint64)int{return cmp.Compare(w.off,key)})
	if !ok||ri.witnesses[i].n!=n{return nil}
	w:=ri.witnesses[i]
	fd,err:=os.Open(path)
	if err!=nil{return nil}
	defer fd.Close()
	b:=make([]byte,w.n)
	if _,err=fd.ReadAt(b,int64(packHeaderSize)+int64(w.start));err!=nil||sha256.Sum256(b)!=w.sha{return nil}
	return b
}

'''+s[idx:]
a=s.index('	ri, err := parseRemoteReadIndex(buf)',s.index('func (b *remoteBody) readIndex'))
b=s.index('	c.Lock()',a)
s=s[:b]+'	ri.detachRemoteDictionaries359()\n'+s[b:]
swap('''			if e, ok := ri.find(loc.off); ok && e.kind == remoteReadRecord && len(e.data) == int(loc.stored) {
				if r, err := decodeNativeDict(e.data, loc.logical, sha); err == nil {
					return r.value, nil
				}
			}''','''			if e, ok := ri.find(loc.off); ok && e.kind == remoteReadRecord {
				data:=e.data
				if data==nil {data=ri.dictionaryBytes359(path,loc.off,int(loc.stored))}
				if len(data)==int(loc.stored) {
					if r, err := decodeNativeDict(data, loc.logical, sha); err == nil {
						return r.value, nil
					}
				}
			}''')
p.write_text(s)
