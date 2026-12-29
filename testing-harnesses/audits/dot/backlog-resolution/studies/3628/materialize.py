import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text()
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13'
a=s.index('func parseDeflateTranslate(');b=s.index('\n\tif m.BaseSize < 18',a)
assert s[a:b].endswith('\t}')
s2=s[:b]+'''
	return l44ValidateTranslate(p)
}

func l44ValidateTranslate(p *deflateTranslatePlan) (*deflateTranslatePlan, error) {
	m := &p.index'''+s[b:]
a='''
	wire = append(wire, xdDeflate(index, packPriceLevel)...)
	if len(wire) > repDirectMax {'''
b='''
	wire = append(wire, xdDeflate(index, packPriceLevel)...)
	if l44ObserveTranslation != nil {
		l44ObserveTranslation(idx, members, baseHeader, encoding, len(wire), len(index))
	}
	if len(wire) > repDirectMax {'''
assert s2.count(a)==1;s2=s2.replace(a,b)
s2+='\nvar l44ObserveTranslation func(translateIndex, []repMember, int, byte, int, int)\n'
pathlib.Path('studies/3628/instrumentation.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),s2.splitlines(True),'a/zeros3.go','b/zeros3.go')))
