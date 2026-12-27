from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def grab(name):
 i=s.index('func '+name+'(');j=s.index('\n}',i)+2;return s[i:j]
p=grab('openAuthSimilarityRun'); a=grab('appendAuthSimilarityRunEntries')
wrapper='''func openAuthSimilarityRun(src io.ReaderAt, size int64) (*authSimilarityRun, error) {
	return openAuthSimilarityRunCollect(src, size, 0, 0, nil)
}

'''
q=p.replace('func openAuthSimilarityRun(src io.ReaderAt, size int64)', 'func openAuthSimilarityRunCollect(src io.ReaderAt, size int64, wantedGeneration uint64, wantedCount uint32, entries *[]authSimilarityEntry)',1)
q=q.replace('\tdirectory := make([]byte, int(layout.base)-layout.header)', '''	// Collect only the expected immutable run, within the count already
	// budgeted by the compaction caller. Other callers use the same verifier.
	if gen != wantedGeneration || count != uint64(wantedCount) {
		entries = nil
	}
	directory := make([]byte, int(layout.base)-layout.header)''',1)
marker='\t\t\tr.highestID = max(r.highestID, id)'
assert q.count(marker)==1
q=q.replace(marker,marker+'''
			if entries != nil {
				*entries = append(*entries, authSimilarityEntry{feature | uint64(bucket)<<(64-r.prefix), id})
			}''',1)
b=a.replace('openAuthSimilarityRun(f, st.Size())','openAuthSimilarityRunCollect(f, st.Size(), generation, desc.Postings, &dst)',1)
i=b.index('\treader := bufio.NewReaderSize'); j=b.index('\treturn dst, nil',i)
b=b[:i]+b[j:]
assert p!=q and a!=b
Path(sys.argv[2]).write_text(s.replace(p,wrapper+q,1).replace(a,b,1))
Path(sys.argv[3]).write_text('package main\nimport("bufio";"crypto/sha256";"encoding/binary";"encoding/hex";"errors";"fmt";"hash/crc32";"io";"math";"os")\n'+p.replace('openAuthSimilarityRun(', 'stockOpenSimilarity2336(',1)+'\n'+a.replace('appendAuthSimilarityRunEntries(', 'stockAppendSimilarity2336(',1).replace('openAuthSimilarityRun(', 'stockOpenSimilarity2336(',1)+'\n')
