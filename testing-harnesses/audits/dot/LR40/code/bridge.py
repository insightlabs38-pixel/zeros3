from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index("func (c *rgPlanCache) path(")
j=s.index("// rgPW and rgPR are",i)
a=s[i:j]
def only(x,y):
 global a
 assert a.count(x)==1,(x,a.count(x))
 a=a.replace(x,y)
a="""// LR40 disposable warm-read experiment only. Current cache accounting,
// write, and recency behavior is not replaced by this test overlay.
var lr40PackFrame func(dir string, key [32]byte) ([]byte,error)
var lr40PackTouch func(dir string, key [32]byte) bool

"""+a
only("""	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(f, rgPlanCacheEntry+1))
	f.Close()
	payload, ok := rgPlanCacheOpen(b, kind, k)""","""	var b []byte
	var err error
	fromPack := false
	if lr40PackFrame != nil {
		b, err = lr40PackFrame(c.dir, k)
		fromPack = err == nil && b != nil
	}
	if !fromPack {
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		b, err = io.ReadAll(io.LimitReader(f, rgPlanCacheEntry+1))
		f.Close()
	}
	payload, ok := rgPlanCacheOpen(b, kind, k)""".replace("f, err := os.Open(p)","var f *os.File\n\t\tf, err = os.Open(p)"))
only("""	now := time.Now()
	_ = os.Chtimes(p, now, now) // recency for eviction
	c.use(p)""","""	if !fromPack {
		now := time.Now()
		_ = os.Chtimes(p, now, now) // recency for eviction
	}
	c.use(p)""")
only("""func (c *rgPlanCache) touch(k [32]byte) {
	p, now := c.path(k), time.Now()""","""func (c *rgPlanCache) touch(k [32]byte) {
	p, now := c.path(k), time.Now()
	if lr40PackTouch != nil && lr40PackTouch(c.dir,k) {
		c.use(p)
		return
	}""")
Path(sys.argv[2]).write_text(s[:i]+a+s[j:])
