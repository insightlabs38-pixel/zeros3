from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
x='func coverPackDict(recs [][]byte, budget int) []byte {'
assert base.count(x)==1
# In this test-only tree, stock deliberately bypasses the selection observer.
t=base.replace(x,'''var ma1449CoverObserver func([][]byte,int) []byte

func coverPackDict(recs [][]byte, budget int) []byte {
 if ma1449CoverObserver!=nil { return ma1449CoverObserver(recs,budget) }
 return ma1449StockCover(recs,budget)
}

func ma1449StockCover(recs [][]byte, budget int) []byte {''')
(p/'src/zeros3.go').write_text(t)
for id in ('1444','1445'):
 x=(p.parent/f'ma{id}/src/ma{id}_cover_test.go').read_text().replace('return coverPackDict(recs, budget)','return ma1449StockCover(recs, budget)')
 (p/f'src/ma{id}_cover_test.go').write_text(x)
h=(p.parent/'lr498/src/lr498_corpus_test.go').read_text()
h=h.replace('LR498_INPUT','MA1449_INPUT').replace('lr498Corpus','ma1449Corpus').replace('m.Size < 64','m.Size < 16384').replace('m.Size > 4096','m.Size > 65536')
(p/'src/ma1449_corpus_test.go').write_text(h)
