import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text()
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1b852f0b2c87351d3516043b4802c4765e7661d2'
s2=s
for a,b in [('bcj := false','bcj := uint64(0)'),('''			case 4:
				if plen != 0 && plen != 4 {''','''			case 4, 10, 11:
				if plen != 0 && plen != 4 {'''),('''				bcj = true
				if plen == 4 {
					bcjStart = binary.LittleEndian.Uint32(limit[bo:])
				}''','''				bcj = filter
				if plen == 4 {
					bcjStart = binary.LittleEndian.Uint32(limit[bo:])
				}
				if filter == 10 && bcjStart&3 != 0 || filter == 11 && bcjStart&1 != 0 {
					return bad()
				}'''),('XZ filter outside delta/x86/LZMA2','XZ filter outside delta/x86/ARM64/RISC-V/LZMA2'),('distance == 0 && !bcj','distance == 0 && bcj == 0'),('''		if bcj {
			bcjInverse(raw, bcjStart)
		}''','''		switch bcj {
		case 4:
			bcjInverse(raw, bcjStart)
		case 10:
			n5ARM64BCJInverse(raw, bcjStart)
		case 11:
			n5RISCVBCJInverse(raw, bcjStart)
		}''')]:
 assert s2.count(a)==1,a;s2=s2.replace(a,b)
port=pathlib.Path('studies/3627/arch.go.txt').read_text()
s2+='\n'+port
pathlib.Path('studies/3627/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),s2.splitlines(True),'a/zeros3.go','b/zeros3.go')))
