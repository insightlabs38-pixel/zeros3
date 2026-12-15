from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func fetchBulkChunks(')
j=s.index('// uploadBulkFrame posts',i)
v=s[i:j]
x='\tscratch := make([]byte, maxSyncChunkBytes)\n\tfor i, d := range descs {'
y='\t\tif hex.EncodeToString(rec.sum[:]) != strings.ToLower(d.SHA256) || int64(rec.length) != d.Length {'
assert v.count(x)==v.count(y)==1
v=v.replace(x,'\tscratch := make([]byte, maxSyncChunkBytes)\n    binaryIdentity:=ma3427BulkReadMode.Load()&1!=0\n\tfor i, d := range descs {')
v=v.replace(y,'''        var exact bool
        if binaryIdentity {
            at:=bulkHeaderLen+i*bulkDescLen
            exact=rec.sum==[32]byte(req[at:at+32])
        }else{
            exact=hex.EncodeToString(rec.sum[:])==strings.ToLower(d.SHA256)
        }
        if !exact || int64(rec.length) != d.Length {''')
b.write_text(s[:i]+'var ma3427BulkReadMode atomic.Int32\n\n'+v+s[j:])
s=b.read_text()
i=s.index('type bulkReader struct {')
j=s.index('// finish requires',i)
v=s[i:j]
anchor='seen       map[[32]byte]uint32'
assert v.count(anchor)==1
v=v.replace(anchor,anchor+'\n    trialDescriptor [bulkDescLen]byte')
anchor='func (b *bulkReader) next(scratch []byte) (bulkRecord, error) {'
assert v.count(anchor)==1
v=v.replace(anchor,'func (b *bulkReader) ma3427ReadDesc() ([]byte,error){\n    var d [bulkDescLen]byte\n    _,err:=io.ReadFull(b.r,d[:])\n    return d[:],err\n}\n\n'+anchor)
anchor='var d [bulkDescLen]byte\n\tif _, err := io.ReadFull(b.r, d[:]); err != nil {'
assert v.count(anchor)==1
v=v.replace(anchor,'var d []byte\n    var err error\n    if ma3427BulkReadMode.Load()&2!=0{\n        d=b.trialDescriptor[:]\n        _,err=io.ReadFull(b.r,d)\n    }else{\n        d,err=b.ma3427ReadDesc()\n    }\n    if err!=nil {')
b.write_text(s[:i]+v+s[j:])
