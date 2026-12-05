from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a="""func (g *rgGraph) estKey(bases []int32) string {
	var b []byte
	for _, u := range bases {
		b = append(b, rgSizeKey(g.nodes[u].sha, g.nodes[u].size)...)
	}
	return string(b)
}"""
b="""func (g *rgGraph) estKey(bases []int32) string {
	var scratch [4 * 40]byte
	b := scratch[:0]
	for _, u := range bases {
		n := g.nodes[u]
		b = append(b, n.sha[:]...)
		b = binary.LittleEndian.AppendUint64(b, uint64(n.size))
	}
	return string(b)
}"""
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
