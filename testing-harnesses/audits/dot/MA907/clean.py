from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func carReadRange(')
b=s.index('// encodeCAR',a)
r=s[a:b]
for old,new in [('var pre, idx []byte','var pre []byte'),('\n\t\tidx = rep.indexBytesOrRebuilt()',''),('if err := emit(idx); err != nil {\n\t\t\treturn err\n\t\t}', '''// The index is an independent suffix. Do not materialize a derived
        // index when the requested bytes ended in the payload or its padding.
        if rep.v2 && pos < end {
            if err := emit(rep.indexBytesOrRebuilt()); err != nil {
                return err
            }
        }''')]:
 assert r.count(old)==1,old
 r=r.replace(old,new,1)
(p/'source/zeros3.go').write_text(s[:a]+r+s[b:])
