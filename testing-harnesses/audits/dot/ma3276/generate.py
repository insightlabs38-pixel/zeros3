from pathlib import Path
import sys

src, dst = map(Path, sys.argv[1:])
s = src.read_text()
a = s.index("func (s *Store) verifyBodiesDeep(")
b = s.index("// bodyProofOrder", a)
block = s[a:b]
def edit(before, after):
    global block
    assert block.count(before) == 1, before
    block = block.replace(before, after)
edit("\t\tbase [32]byte // first base, the visiting key\n", "")
edit("\torder := make([]int, n)\n", "\thasBases := false\n")
edit("\t\t\tif len(rec.Bases) > 0 {\n\t\t\t\tjobs[i].base = rec.Bases[0].SHA\n\t\t\t}", "\t\t\thasBases = hasBases || len(rec.Bases) > 0")
edit("\torder = bodyProofOrder(jobs, func(j job) ([32]byte, *authRecord) { return j.sha, j.rec })",
"""\tvar order []int
\tif hasBases {
\t\torder = bodyProofOrder(jobs, func(j job) ([32]byte, *authRecord) { return j.sha, j.rec })
\t}""")
edit("\t\ti := order[k]\n", "\t\ti := k\n\t\tif order != nil {\n\t\t\ti = order[k]\n\t\t}\n")
dst.write_text(s[:a] + block + s[b:])
