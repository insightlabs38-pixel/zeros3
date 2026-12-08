from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='''func (c *rgPlanCache) path(kind byte, k [32]byte) string {
\treturn filepath.Join(c.dir, string(rune(kind))+hex.EncodeToString(k[:]))
}'''
assert s.count(a)==1
b='''func (c *rgPlanCache) path(kind byte, k [32]byte) string {
    var name [utf8.UTFMax+2*sha256.Size]byte
    n:=utf8.EncodeRune(name[:],rune(kind))
    hex.Encode(name[n:],k[:])
    return filepath.Join(c.dir,string(name[:n+2*sha256.Size]))
}'''
if len(argv)>3:
 b=b.replace('    var name','    if !testPlanPath698 {return filepath.Join(c.dir, string(rune(kind))+hex.EncodeToString(k[:]))}\n    var name')
 b='var testPlanPath698 bool\n\n'+b
Path(argv[2]).write_text(s.replace(a,b))
