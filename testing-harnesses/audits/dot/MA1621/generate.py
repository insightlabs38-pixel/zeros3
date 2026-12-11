from pathlib import Path
r=Path(__file__).resolve().parent;f=r.parent/'ma1622'/'generate.py'
exec(compile(f.read_text(),str(f),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
a=s.index('type strIntern struct {')
b=s.index('\n}',a)
s=s[:b]+'''
	leafMemo [4]ma1621Leaf
	leafNext int
	leafSeen [8][32]byte
	leafSeenNext int'''+s[b:]
a=s.index('func (s *Store) multipartPageRefs(')
b=s.index('const multipartAdoptFeature',a)
t=s[a:b]
t='''var ma1621Mode bool
var ma1621Reads,ma1621Hits atomic.Int64
type ma1621Leaf struct{sum [32]byte; total int64; refs []chunkRef}
'''+t
x='''		path := filepath.Join(dir, hex.EncodeToString(sum[:]))'''
assert t.count(x)==1
t=t.replace(x,x+'\n\t\tma1621Reads.Add(1)')
x='''	for child := range slices.Chunk(children, sha256.Size) {
		expected:=min(count-len(refs),journalPartPageRows)
		body,n,err:=read([32]byte(child),journalPartPageLeaf,journalPartPageHeader+expected*journalPartPageRow)'''
y='''	for child := range slices.Chunk(children, sha256.Size) {
		expected:=min(count-len(refs),journalPartPageRows)
		key:=[32]byte(child)
		in:=s.replayIn
		var prior bool
		if ma1621Mode&&in!=nil {
			found:=false
			for _,m:=range in.leafMemo{
				if expected>0&&len(m.refs)==expected&&m.sum==key{
					refs=append(refs,m.refs...)
					total+=m.total
					ma1621Hits.Add(1)
					found=true
					break
				}
			}
			if found{continue}
			prior=slices.Contains(in.leafSeen[:],key)
			in.leafSeen[in.leafSeenNext]=key
			in.leafSeenNext=(in.leafSeenNext+1)%len(in.leafSeen)
		}
		from,before:=len(refs),total
		body,n,err:=read(key,journalPartPageLeaf,journalPartPageHeader+expected*journalPartPageRow)'''
assert t.count(x)==1
t=t.replace(x,y)
x='''				at+=hexDigest
			}
	}
	if len(refs) != count || total != size {'''
assert t.count(x)==1
t=t.replace(x,'''				at+=hexDigest
			}
		if ma1621Mode&&in!=nil&&prior&&expected>0{
			in.leafMemo[in.leafNext]=ma1621Leaf{sum:key,total:total-before,refs:slices.Clone(refs[from:])}
			in.leafNext=(in.leafNext+1)%len(in.leafMemo)
		}
	}
	if len(refs) != count || total != size {''')
p.write_text(s[:a]+t+s[b:])
