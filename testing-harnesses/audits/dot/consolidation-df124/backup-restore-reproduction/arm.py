from pathlib import Path
import sys
p=Path(sys.argv[1]); mode=sys.argv[2]
source=p.read_text()
a=source.index('func restoreCopy('); b=source.index('// restoreLocal turns',a)
s=source[a:b]
def change(old,new):
 global s
 assert s.count(old)==1, old
 s=s.replace(old,new)
if mode in ('replay','both'):
 change('var line int64\n','var line int64\n\tvar reuseHash hash.Hash\n\tvar reuseSum [32]byte\n')
 change('restoreHas(to, l, &batch.scratch)','restoreHas(to, l, &batch.scratch, &reuseHash, &reuseSum)')
 change('scratch *[]byte) bool {','scratch *[]byte, h *hash.Hash, sum *[32]byte) bool {')
 change('h := sha256.New()\n\tif copySparseScratch(nil, f, l.size, h, scratch) != nil {','if *h == nil {\n\t\t*h = sha256.New()\n\t} else {\n\t\t(*h).Reset()\n\t}\n\tif copySparseScratch(nil, f, l.size, *h, scratch) != nil {')
 change('return bytes.Equal(h.Sum(nil), l.sum[:])','return bytes.Equal((*h).Sum(sum[:0]), l.sum[:])')
if mode in ('write','both'):
 change('var line int64\n','var line int64\n\tvar writeHash hash.Hash\n\tvar writeSum [32]byte\n')
 change('h := sha256.New()\n\t\tn, err := copyFileBatched(filepath.Join(image, filepath.FromSlash(l.path)), to, h, batch)','if writeHash == nil {\n\t\t\twriteHash = sha256.New()\n\t\t} else {\n\t\t\twriteHash.Reset()\n\t\t}\n\t\tn, err := copyFileBatched(filepath.Join(image, filepath.FromSlash(l.path)), to, writeHash, batch)')
 change('!bytes.Equal(h.Sum(nil), l.sum[:])','!bytes.Equal(writeHash.Sum(writeSum[:0]), l.sum[:])')
p.write_text(source[:a]+s+source[b:])
