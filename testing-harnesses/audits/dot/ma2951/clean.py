from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index('var ma2949Reuse '),s.index('// agUngroup writes')
w=s[a:b]
w=w[w.index('func ma2949Read('):].replace('ma2949Read','agReadLegacyRecord')
old="""		var data []byte
		var err error
		if ma2949Reuse.Load() {
			data,err = agReadLegacyRecord(path,&scratch)
			if scratch.Cap() > 256<<10 {scratch=bytes.Buffer{}}
		} else {
			data,err=os.ReadFile(path)
		}"""
assert w.count(old)==1
w=w.replace(old,"""		data, err := agReadLegacyRecord(path, &scratch)
		if scratch.Cap() > 256<<10 { scratch = bytes.Buffer{} }""",1)
assert "ma2949" not in w
Path(sys.argv[2]).write_text(s[:a]+w+s[b:])
