from pathlib import Path
r=Path(__file__).resolve().parent;g=r.parent/'ma1613'/'generate.py'
exec(compile(g.read_text(),str(g),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
x='if ma1613Top && delimiter=="" && maxUploads<len(out)/4 {'
assert s.count(x)==1
s=s.replace(x,'if delimiter=="" && maxUploads<len(out)/8 {')
s=s.replace('var ma1613Top bool\n','').replace('ma1613Keep','keepFirstMultipartUploads').replace('ma1613Compare','compareMultipartUpload')
assert 'ma1613' not in s
p.write_text(s)
