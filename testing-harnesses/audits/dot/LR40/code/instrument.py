from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
start=s.index("func (c *rgPlanCache) path(")
end=s.index("// rgPW and rgPR are",start)
a=s[start:end]
def only(x,y):
 global a
 assert a.count(x)==1,(x,a.count(x))
 a=a.replace(x,y)
a="""// LR40 trace hook: set only by a disposable native measurement.
var lr40CacheTrace func(op string, kind byte, key [32]byte, size int64)
func lr40Record(op string, kind byte, key [32]byte, size int64) {
	if lr40CacheTrace != nil { lr40CacheTrace(op,kind,key,size) }
}

"""+a
only("""	f, err := os.Open(p)
	if err != nil {
		return nil
	}""","""	f, err := os.Open(p)
	if err != nil {
		lr40Record("miss",kind,k,0)
		return nil
	}""")
only("""		c.st.Corrupt++
		os.Remove(p)
		return nil""","""		c.st.Corrupt++
		os.Remove(p)
		lr40Record("bad",kind,k,int64(len(b)))
		return nil""")
only("""	c.use(p)
	return payload""","""	c.use(p)
	lr40Record("hit",kind,k,int64(len(b)))
	return payload""")
only("""	payload := z.Bytes()
	if len(payload) > rgPlanCacheEntry-64 || !c.room(int64(len(payload)+45)) {
		return
	}""","""	payload := z.Bytes()
	lr40Record("offer",kind,k,int64(len(payload)+45))
	if len(payload) > rgPlanCacheEntry-64 || !c.room(int64(len(payload)+45)) {
		lr40Record("refused",kind,k,int64(len(payload)+45))
		return
	}""")
only("""	c.st.WrittenBytes += int64(len(b))
}""","""	c.st.WrittenBytes += int64(len(b))
	lr40Record("write",kind,k,int64(len(b)))
}""")
only("""	if os.Chtimes(p, now, now) == nil {
		c.use(p)
	}""","""	if os.Chtimes(p, now, now) == nil {
		c.use(p)
		lr40Record("touch",0,k,0)
	}""")
only("""			c.st.Evicted++
			n++""","""			c.st.Evicted++
			if k, err := decodeHexSHA256(e.name); err == nil { lr40Record("evict",0,k,e.size) }
			n++""")
Path(sys.argv[2]).write_text(s[:start]+a+s[end:])
