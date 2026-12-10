from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func repGitRebuildSeq(');b=s.index('// Expand: the streams',a);r=s[a:b]
for old,new in [
 ('func repGitRebuildSeq(meta []byte, pieces []gitEntry, get func([32]byte) ([]byte, error), w io.Writer) error {','''func repGitRebuildSeq(meta []byte, pieces []gitEntry, get func([32]byte) ([]byte, error), w io.Writer) error {
 return repGitRebuildEntries(meta,pieces,func(e gitEntry)([]byte,error){return get(e.sha)},w)
}

func repGitRebuildEntries(meta []byte, pieces []gitEntry, get func(gitEntry) ([]byte,error),w io.Writer) error {'''),
 ('b, err := get(pc.sha)','b, err := get(pc)'),
 ('z = append(z, b...)','''// A lone verified stream can be written directly. The next fetch
    // occurs only after the synchronous writer has finished with these bytes.
    if len(ps)==1 {
     z=b
    } else {
     z=append(z,b...)
    }'''),
 ('pieces := tab\n\tsize := map[[32]byte]int64{}\n\tfor _, e := range tab {\n\t\tsize[e.sha] = e.size\n\t}','pieces := tab'),
 ('err = repGitRebuildSeq(meta, pieces, func(id [32]byte) ([]byte, error) {\n\t\tfetched++\n\t\treturn c.getExact([32]byte(id), size[id])','''err = repGitRebuildEntries(meta, pieces, func(e gitEntry) ([]byte,error) {
  fetched++
  return c.getExact(e.sha,e.size)'''),
]:
 assert r.count(old)==1,old
 r=r.replace(old,new,1)
(p/'source/zeros3.go').write_text(s[:a]+r+s[b:])
