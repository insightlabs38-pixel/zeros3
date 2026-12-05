"""Lab-only extraction. The stock validation body is not modified."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func parseDeflateTranslate(")
b=s.index("\n\tif m.BaseSize < 18",a)
assert s[a:b].endswith("\t}")
s=s[:b]+"""
	return l44ValidateTranslate(p)
}

func l44ValidateTranslate(p *deflateTranslatePlan) (*deflateTranslatePlan, error) {
	m := &p.index"""+s[b:]

anchor = """	wire = append(wire, xdDeflate(index, packPriceLevel)...)
	if len(wire) > repDirectMax {"""
assert s.count(anchor)==1
s=s.replace(anchor, """	wire = append(wire, xdDeflate(index, packPriceLevel)...)
	if l44ObserveTranslation != nil {
		l44ObserveTranslation(idx, members, baseHeader, encoding, len(wire), len(index))
	}
	if len(wire) > repDirectMax {""")
Path(sys.argv[2]).write_text(s+"\nvar l44ObserveTranslation func(translateIndex, []repMember, int, byte, int, int)\n")
