from pathlib import Path
s=Path("ma838/source/zeros3.go").read_text()
i=s.index("func repGitRebuildSeq(")
j=s.index("const maxGitTable",i)
a=s[i:j]
old="\t\t\t\tz = append(z, b...)"
assert a.count(old)==1
a=a.replace(old,"""				// The single component is already verified and only read
				// until the synchronous writer returns. Multi-piece
				// reconstruction still owns its concatenation.
				if len(ps) == 1 {
					z = b
				} else {
					z = append(z, b...)
				}""",1)
Path("ma843/source/zeros3.go").write_text(s[:i]+a+s[j:])
