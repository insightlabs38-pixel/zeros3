#!/usr/bin/env python3
from pathlib import Path
import sys

base, output, mode = sys.argv[1:4]
s = Path(base).read_text()
path = Path(__file__).with_name("codec.go")
codec = path.read_text().split("const lr37RowCap", 1)[1]
codec = "const lr37RowCap" + codec
p = s.index("func (g *rgGraph) readTab(")
end = s.index("// saveReadTab keeps", p)
z = s[p:end]

old = """		g.rtab = &rgReadTab{k: g.pc.key('R', fmt.Appendf(nil, "%v|%d", g.model, g.block)), m: map[[16]byte]rgReadCosts{}, used: map[[16]byte]bool{}}
		if b := g.pc.get('R', g.rtab.k); b != nil {
			r := rgPR{b: b}
			for range r.n(18) {"""
preallocation = """		g.rtab = &rgReadTab{k: g.pc.key('R', fmt.Appendf(nil, "%v|%d", g.model, g.block)), used: map[[16]byte]bool{}}
		b := g.pc.get('R', g.rtab.k)
		r := rgPR{b: b}
		n := 0
		if b != nil {
			n = r.n(18)
		}
		g.rtab.m = make(map[[16]byte]rgReadCosts, min(n, rgReadTabMax))
		if b != nil {
			for range n {"""
if mode == "prealloc":
    assert z.count(old) == 1
    z = z.replace(old, preallocation)
elif mode == "scale":
    # Legacy R decoding stays unchanged. Only our marker takes the new path.
    a = z.index("		if b := g.pc.get('R', g.rtab.k); b != nil {")
    b = z.index("\n\t}\n", a)
    legacy = z[a:b]
    legacy = legacy[legacy.index("\n")+1:]
    assert legacy.endswith("\n\t\t}")
    legacy = legacy[:-len("\n\t\t}")]
    z = z[:a] + """		if b := g.pc.get('R', g.rtab.k); b != nil {
			if bytes.HasPrefix(b, lr37Magic) {
				rows, ok := lr37Decode(b)
				if !ok {
					g.pc.st.Corrupt++
				} else {
					g.rtab.m = make(map[[16]byte]rgReadCosts, len(rows))
					for _, row := range rows {
						g.rtab.m[row.key] = rgReadCosts{math.Float64frombits(row.a), math.Float64frombits(row.b), row.whole != 0}
					}
				}
			} else {
"""+"\n".join("\t"+line for line in legacy.splitlines())+"\n\t\t\t}\n\t\t}"+z[b:]
elif mode != "stock":
    raise SystemExit("unknown mode")

s = s[:p] + z + s[end:]
if mode == "scale":
    # Reuse the same CRC, key, byte cap, rename and accounting. Candidate
    # compression occurs only for R payloads with a bounded, valid row count.
    a=s.index("func (c *rgPlanCache) put(")
    b=s.index("// touch marks",a)
    z=s[a:b]
    needle="	payload := z.Bytes()\n"
    assert z.count(needle)==1
    z=z.replace(needle,needle+'''	if kind == 'R' {
		payload = lr37ChooseScale(raw, payload)
	}
''')
    s=s[:a]+z+s[b:]
    s+="\n"+codec+'''
// LR37 disposable-cache research variant. Choose a new payload only after
// comparing complete compressed length. The experiment does not change the
// authoritative store format.
func lr37ChooseScale(raw, incumbent []byte) []byte {
	n, nb := binary.Uvarint(raw)
	if nb <= 0 || n < 128 || n > lr37RowCap {
		return incumbent
	}
	rows, ok := lr37OldRead(raw)
	if !ok {
		return incumbent
	}
	alternate := lr37Encode(rows, lr37Scale)
	if len(alternate) >= len(raw) {
		return incumbent
	}
	var z bytes.Buffer
	w, _ := flate.NewWriter(&z, flate.BestSpeed)
	_, err := w.Write(alternate)
	cerr := w.Close()
	if err != nil || cerr != nil || z.Len() > rgPlanCacheEntry-64 || 100*(z.Len()+45)>92*(len(incumbent)+45) {
		return incumbent
	}
	return z.Bytes()
}
'''
Path(output).write_text(s)
