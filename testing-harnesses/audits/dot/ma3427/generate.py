from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func fetchBulkChunks(')
j=s.index('// uploadBulkFrame posts',i)
v=s[i:j]
x='\tscratch := make([]byte, maxSyncChunkBytes)\n\tfor i, d := range descs {'
y='\t\tif hex.EncodeToString(rec.sum[:]) != strings.ToLower(d.SHA256) || int64(rec.length) != d.Length {'
assert v.count(x)==v.count(y)==1
v=v.replace(x,'\tscratch := make([]byte, maxSyncChunkBytes)\n    binaryIdentity:=ma3427CompareWire.Load()\n\tfor i, d := range descs {')
v=v.replace(y,'''        var exact bool
        if binaryIdentity {
            at:=bulkHeaderLen+i*bulkDescLen
            exact=rec.sum==[32]byte(req[at:at+32])
        }else{
            exact=hex.EncodeToString(rec.sum[:])==strings.ToLower(d.SHA256)
        }
        if !exact || int64(rec.length) != d.Length {''')
b.write_text(s[:i]+'var ma3427CompareWire atomic.Bool\n\n'+v+s[j:])
