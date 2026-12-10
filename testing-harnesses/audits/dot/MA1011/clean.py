from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func bitPatchRead(');b=s.index('// Range materialization only reads',a)
r=s[a:b]
old='''			joined = append(joined, portion...)'''
new='''			if joined == nil {
				// The remaining COPY length is already bounded by the frame.
				joined = make([]byte, 0, need)
			}
			joined = append(joined, portion...)'''
assert r.count(old)==1
(p/'source'/'zeros3.go').write_text(s[:a]+r.replace(old,new)+s[b:])
