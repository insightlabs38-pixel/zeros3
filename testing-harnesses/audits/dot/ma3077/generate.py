from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
needle="func (t *nsTable) page(i int) ([]byte, error) {"
assert s.count(needle)==1
s=s.replace(needle,"""type ma3077PageGate struct {
    gen *nsGen
    page int
    delay time.Duration
    fence bool
    mu sync.Mutex
}
var ma3077Gate atomic.Pointer[ma3077PageGate]

"""+needle)
a="""if b := g.cache.get(ck); b != nil {
		return b, nil
	}
	buf, err := t.readPage(i, nil)"""
b="""if b := g.cache.get(ck); b != nil {
		return b, nil
	}
    if p:=ma3077Gate.Load();p!=nil && p.gen==g && p.page==i && !t.hist {
        if p.fence {
            p.mu.Lock()
            defer p.mu.Unlock()
            if b:=g.cache.get(ck);b!=nil {return b,nil}
        }
        if p.delay>0 {time.Sleep(p.delay)}
    }
	buf, err := t.readPage(i, nil)"""
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
