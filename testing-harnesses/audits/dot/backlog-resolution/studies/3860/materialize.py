import pathlib,sys,difflib,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('''type protPlace struct {
\tdir   string
\tgroup string
\tlocal bool
\tlock  *storeLock
}''','''type protPlace struct {
\tdir string
\tgroup string
\tlocal bool
\tlock *storeLock
\tdomainID [16]byte
\tidentified bool
}''')
rep('''\t\tpl := protPlace{dir: filepath.Join(base, c.Set), group: d.group()}
\t\tif err == nil {
\t\t\t_, err = os.Stat(pl.dir)''','''\t\tpl := protPlace{dir: filepath.Join(base, c.Set), group: d.group()}
\t\tif err == nil {
\t\t\tvar n int
\t\t\tn, err = hex.Decode(pl.domainID[:], []byte(id))
\t\t\tif err == nil && n != len(pl.domainID) { err = errors.New("protect: invalid domain identity") }
\t\t\tpl.identified = err == nil
\t\t}
\t\tif err == nil {
\t\t\t_, err = os.Stat(pl.dir)''')
rep('m := protPlace{dir: filepath.Join(d.dir, protMetaDir), group: d.group, local: d.local}', 'm := protPlace{dir: filepath.Join(d.dir, protMetaDir), group: d.group, local: d.local, domainID: d.domainID, identified: d.identified}')
rep('''\t\t\tranks := make([]rankedPlace, n)
\t\t\tfor j := range n {
\t\t\t\tvar key [36]byte
\t\t\t\tcopy(key[:32], raw[:])
\t\t\t\tbinary.BigEndian.PutUint32(key[32:], uint32(j))
\t\t\t\tranks[j] = rankedPlace{j + 1, sha256.Sum256(key[:])}
\t\t\t}
\t\t\tslices.SortFunc(ranks, func(a, b rankedPlace) int {
\t\t\t\tif c := bytes.Compare(a.score[:], b.score[:]); c != 0 {
\t\t\t\t\treturn c
\t\t\t\t}
\t\t\t\treturn cmp.Compare(a.index, b.index)
\t\t\t})''','''\t\t\t// Use only independently verified, unambiguous domain identities.
\t\t\t// Configurations without them keep the previous ordinal ranking.
\t\t\tstable := true
\t\t\tseen := make(map[[16]byte]bool, n)
\t\t\tfor _, d := range p.all[1:] {
\t\t\t\tif !d.identified || seen[d.domainID] { stable = false; break }
\t\t\t\tseen[d.domainID] = true
\t\t\t}
\t\t\tranks := make([]rankedPlace, n)
\t\t\tfor j := range n {
\t\t\t\tvar score [32]byte
\t\t\t\tif stable {
\t\t\t\t\tvar key [48]byte
\t\t\t\t\tcopy(key[:32], raw[:])
\t\t\t\t\tcopy(key[32:], p.all[j+1].domainID[:])
\t\t\t\t\tscore = sha256.Sum256(key[:])
\t\t\t\t} else {
\t\t\t\t\tvar key [36]byte
\t\t\t\t\tcopy(key[:32], raw[:])
\t\t\t\t\tbinary.BigEndian.PutUint32(key[32:], uint32(j))
\t\t\t\t\tscore = sha256.Sum256(key[:])
\t\t\t\t}
\t\t\t\tranks[j] = rankedPlace{j + 1, score}
\t\t\t}
\t\t\tslices.SortFunc(ranks, func(a, b rankedPlace) int {
\t\t\t\tif c := bytes.Compare(a.score[:], b.score[:]); c != 0 { return c }
\t\t\t\tif stable { return bytes.Compare(p.all[a.index].domainID[:], p.all[b.index].domainID[:]) }
\t\t\t\treturn cmp.Compare(a.index, b.index)
\t\t\t})''')
# gofmt only the three affected declaration blocks. Preserve exact surrounding program.
for start,end in [('type protPlace struct {','\n// ---- set files'),('func protEncodePack(','\nfunc '),('func protMetaPlaces(','\nfunc ')]:
 a=s.index(start);b=s.index(end,a);part=s[a:b];f=subprocess.check_output(['gofmt'],input=('package main\n\n'+part).encode()).decode().split('package main\n\n',1)[1].rstrip('\n');s=s[:a]+f+'\n'+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
