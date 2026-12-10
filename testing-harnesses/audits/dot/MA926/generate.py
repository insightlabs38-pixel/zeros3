from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func repGitRebuildSeq(')
b=s.index('// Expand: the streams',a)
r=s[a:b]
def f(old,new):
 global r
 assert r.count(old)==1,(old,r.count(old))
 r=r.replace(old,new,1)
f('func repGitRebuildSeq(meta []byte, pieces []gitEntry, get func([32]byte) ([]byte, error), w io.Writer) error {','''func repGitRebuildSeq(meta []byte, pieces []gitEntry, get func([32]byte) ([]byte, error), w io.Writer) error {
 return ma926GitRebuildEntry(meta,pieces,func(e gitEntry)([]byte,error){return get(e.sha)},w)
}
func ma926GitRebuildEntry(meta []byte, pieces []gitEntry, get func(gitEntry) ([]byte,error),w io.Writer) error {''')
f('b, err := get(pc.sha)','b, err := get(pc)')
f('z = append(z, b...)','if ma926Mode.Load()&2!=0 && len(ps)==1 {z=b}else{z = append(z, b...)}')
f('pieces := tab\n\tsize := map[[32]byte]int64{}\n\tfor _, e := range tab {\n\t\tsize[e.sha] = e.size\n\t}', '''ma926Decodes.Add(1)
 pieces := tab
 ordinal:=ma926Mode.Load()&1!=0
 var size map[[32]byte]int64
 if !ordinal{
  size=map[[32]byte]int64{}
  for _,e:=range tab{size[e.sha]=e.size}
 }''')
f('err = repGitRebuildSeq(meta, pieces, func(id [32]byte) ([]byte, error) {\n\t\tfetched++\n\t\treturn c.getExact([32]byte(id), size[id])', '''err = ma926GitRebuildEntry(meta, pieces, func(e gitEntry) ([]byte, error) {
  fetched++
  n:=e.size
  if !ordinal{n=size[e.sha]}
  return c.getExact(e.sha,n)''')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
