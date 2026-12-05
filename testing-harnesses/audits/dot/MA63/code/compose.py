from pathlib import Path
import sys
reserve=Path(sys.argv[1]).read_text()
writer=Path(sys.argv[2]).read_text()
start=writer.index("// Keep at most two idle encoders.")
end=writer.index("// put writes an entry",start)
at=reserve.index("// put writes an entry")
s=reserve[:at]+writer[start:end]+reserve[at:]
begin=s.index("func (c *rgPlanCache) put(")
end=s.index("// touch marks an entry",begin)
a=s[begin:end]
x="""	zw, _ := flate.NewWriter(&z, flate.BestSpeed)
	zw.Write(raw)
	zw.Close()
"""
assert a.count(x)==1
s=s[:begin]+a.replace(x,"\trgPlanCacheDeflate(&z, raw)\n")+s[end:]
Path(sys.argv[3]).write_text(s)
