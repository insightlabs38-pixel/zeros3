from pathlib import Path
p=Path("ma741/source/zeros3.go")
s=p.read_text()
a=s.index("func (g *nsGen) decodeHistory("); b=s.index("// skipRef",a)
block=s[a:b]
old="v.versionID = string(nsAppendUUID(nil, raw))"
assert block.count(old)==1
block=block.replace(old,'''if ma741Stack {
					var uuid [36]byte
					v.versionID = string(nsAppendUUID(uuid[:0], raw))
				} else {
					v.versionID = string(nsAppendUUID(nil, raw))
				}''')
p.write_text(s[:a]+"var ma741Stack bool\n\n"+block+s[b:])
src=Path("ma739/source/ma739_test.go").read_text().replace("ma739Packed","ma741Stack").replace("MA739","MA741")
Path("ma741/source/ma741_test.go").write_text(src)
