import hashlib,pathlib,sys
p=pathlib.Path(sys.argv[1])
s=p.read_bytes()
assert hashlib.sha256(s).hexdigest()=='4f6eedd2894e25422020523b863e91024182d88e646538e6b590d76ccccb9131'
s=s.decode()
a=s.index('func (s *Store) graphMark(')
b=s.index('\nfunc ',a+6)
g=s[a:b]
insert='\tvar checkKeys [][32]byte\n\tvar checkLens []int64\n\tif full && tr.chunks.len() == 0 && g.chunks.live == len(g.chunks.keys) {'
assert g.count(insert)==1
g=g.replace(insert,'\tvar checkKeys [][32]byte\n\tvar checkLens []int64\n\tdenseProof := full && tr.chunks.len() == 0 && g.chunks.live == len(g.chunks.keys)\n\tif denseProof {')
old="""\t\tfor i := range checkKeys {
\t\t\tif g.chunks.has(checkKeys[i]) {
\t\t\t\tif loc, ok := st.lookup(checkKeys[i]); !ok || int64(loc.logical) != checkLens[i] {
\t\t\t\t\tg.loose = append(g.loose, checkKeys[i])
\t\t\t\t}
\t\t\t}
\t\t}"""
assert g.count(old)==1
if sys.argv[2]=='direct':
  g=g.replace('if g.chunks.has(checkKeys[i]) {','if denseProof || g.chunks.has(checkKeys[i]) {')
elif sys.argv[2]=='batch':
  new="""\t\tif denseProof && len(checkKeys) >= 128 && len(st.levels) != 0 {
\t\t\t// All borrowed rows are live. The refresh intentionally uses the
\t\t\t// captured locator, not a lookup from the earlier physical proof.
\t\t\tvar found [locBatch]*locRec
\t\t\tfor from := 0; from < len(checkKeys); from += locBatch {
\t\t\t\tto := min(from+locBatch, len(checkKeys))
\t\t\t\tst.bestMany(checkKeys[from:to], found[:to-from])
\t\t\t\tfor i, r := range found[:to-from] {
\t\t\t\t\tif r == nil || int64(r.logical()) != checkLens[from+i] {
\t\t\t\t\t\tg.loose = append(g.loose, checkKeys[from+i])
\t\t\t\t\t}
\t\t\t\t}
\t\t\t}
\t\t} else {
"""+'\n'.join('\t'+line for line in old.splitlines())+"""
\t\t}"""
  g=g.replace(old,new)
else: raise ValueError(sys.argv[2])
pathlib.Path(sys.argv[3]).write_text(s[:a]+g+s[b:])
