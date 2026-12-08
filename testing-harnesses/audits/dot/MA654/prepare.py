from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='''func verifyPackFileSeed(path string, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error), seed bool) (packInfo, []packEntry, error) {'''
b='''type verifyProofScratch654 struct {
	reader *bufio.Reader
	raw, decoded []byte
}
var reuseVerifyScratch654 bool

func verifyPackFileSeed(path string, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error), seed bool) (packInfo, []packEntry, error) {
	return verifyPackFileSeedUsing654(path,accept,damaged,seed,nil)
}

func verifyPackFileSeedUsing654(path string, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error), seed bool, wk *verifyProofScratch654) (packInfo, []packEntry, error) {'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, bodyBytes), body), int(min(bodyBytes, 1<<20)))'''
b='''	readSize := int(min(bodyBytes, 1<<20))
	stream := io.TeeReader(io.LimitReader(f, bodyBytes), body)
	var r *bufio.Reader
	if wk == nil {
		r = bufio.NewReaderSize(stream, readSize)
	} else {
		r = wk.reader
		if r == nil || r.Size() < readSize {
			r = bufio.NewReaderSize(stream, readSize)
			wk.reader = r
		} else {
			r.Reset(stream)
		}
		defer r.Reset(nil)
	}'''
assert s.count(a)==1;s=s.replace(a,b)
start=s.index('func verifyPackFileSeedUsing654(')
end=s.index('// verifyPackExact gates',start)
x=s[start:end]
a='''	payload := make([]byte, maxPackedChunkBytes)
	var decoded []byte'''
b='''	var payload, decoded []byte
	if wk == nil {
		payload = make([]byte, maxPackedChunkBytes)
	} else {
		if wk.raw == nil {
			wk.raw = make([]byte,maxPackedChunkBytes)
		}
		payload, decoded = wk.raw, wk.decoded
	}'''
assert x.count(a)==1;x=x.replace(a,b)
a='''			decoded = make([]byte, maxPackedChunkBytes)'''
b='''			decoded = make([]byte, maxPackedChunkBytes)
			if wk != nil {
				wk.decoded=decoded
			}'''
assert x.count(a)==1;x=x.replace(a,b)
s=s[:start]+x+s[end:]
a='''	parallelFor(len(packs), min(maintWorkers(), 4), 1, func(k int) {
		_, _, errs[k] = verifyPackFileSeed(st.packs[packs[k]].path, nil, nil, true)
	})'''
b='''	if reuseVerifyScratch654 {
		parallelForState(len(packs),min(maintWorkers(),4),1,func()*verifyProofScratch654{return &verifyProofScratch654{}},func(*verifyProofScratch654){},func(wk *verifyProofScratch654,k int){
			_,_,errs[k]=verifyPackFileSeedUsing654(st.packs[packs[k]].path,nil,nil,true,wk)
		})
	} else {
		parallelFor(len(packs), min(maintWorkers(), 4), 1, func(k int) {
			_, _, errs[k] = verifyPackFileSeed(st.packs[packs[k]].path, nil, nil, true)
		})
	}'''
assert s.count(a)==1;s=s.replace(a,b)
Path(argv[2]).write_text(s)
