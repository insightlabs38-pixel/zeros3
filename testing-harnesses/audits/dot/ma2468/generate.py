from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) runWhole(');b=s.index('\n// =============================================================================',a)
stock=s[a:b];sig=stock.splitlines()[0]
f=stock
for old,new in [
 ('feed := func(j int, data []byte, err error) {','''type hashScratch struct {
		sum [32]byte
		free [4]hash.Hash
		n int
	}
	recycle := func(st *state, work *hashScratch) {
		if ma2468Mode==3 && st.hs!=nil && work.n<len(work.free){
			work.free[work.n]=st.hs
			work.n++
		}
		st.hs=nil
	}
	feed := func(j int, data []byte, err error, work *hashScratch) {'''),
 ('st.failed, st.hs = true, nil','st.failed = true\n\t\t\trecycle(st,work)'),
 ('st.hs = sha256.New()','''if work.n>0 {
				work.n--
				st.hs=work.free[work.n]
				work.free[work.n]=nil
				st.hs.Reset()
			} else {
				st.hs = sha256.New()
			}'''),
 ('[32]byte(st.hs.Sum(nil))','[32]byte(st.hs.Sum(work.sum[:0]))'),
 ('\n\t\tst.hs = nil','\n\t\trecycle(st,work)'),
 ('next := int32(0)\n\t\tfor','var work hashScratch\n\t\tnext := int32(0)\n\t\tfor'),
 ('feed(int(j), data[r], errs[r])','feed(int(j), data[r], errs[r], &work)'),
 ('defer hw.Done()','defer hw.Done()\n\t\t\tvar work hashScratch'),
 ('feed(int(jb.j), jb.data, jb.err)','feed(int(jb.j), jb.data, jb.err,&work)'),
]:
 assert f.count(old)==1,old
 f=f.replace(old,new)
f=f.replace(sig,'var ma2468Mode int\n\n'+sig+'\n\tif ma2468Mode<2 { s.ma2468StockRunWhole(tbl,ms,p,workers,report); return }',1)
p.write_text(s[:a]+stock.replace('func (s *Store) runWhole(', 'func (s *Store) ma2468StockRunWhole(',1)+f+s[b:])
