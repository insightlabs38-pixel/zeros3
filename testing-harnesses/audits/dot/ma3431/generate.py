from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('type bulkReader struct {');j=s.index('// finish requires',i)
v=s[i:j]
x='seen       map[[32]byte]uint32'
y='var d [bulkDescLen]byte\n\tif _, err := io.ReadFull(b.r, d[:]); err != nil {'
assert v.count(x)==v.count(y)==1
v=v.replace(x,x+'\n    desc       [bulkDescLen]byte')
v=v.replace(y,'d := b.desc[:]\n\tif _, err := io.ReadFull(b.r, d); err != nil {')
s=s[:i]+v+s[j:]
i=s.index('func fetchBulkChunks(');j=s.index('// uploadBulkFrame posts',i)
v=s[i:j]
x='if hex.EncodeToString(rec.sum[:]) != strings.ToLower(d.SHA256) || int64(rec.length) != d.Length {'
assert v.count(x)==1
v=v.replace(x,'''// The request encoder already normalized this digest, and the
        // signed request owns these immutable bytes until transfer ends.
        at := bulkHeaderLen + i*bulkDescLen
        if rec.sum != [32]byte(req[at:at+32]) || int64(rec.length) != d.Length {''')
b.write_text(s[:i]+v+s[j:])
