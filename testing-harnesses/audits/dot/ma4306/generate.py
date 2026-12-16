from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
a=s.index('func readPackLayout(')
z=s.index('// packDigestSet',a)
before=s[a:z]
changed='''type rawSampleIndexScratch struct {
	entries []packEntry
	seen packDigestSet
	br *bufio.Reader
}
const rawSampleIndexScratchMax = 65536
func readPackLayout(f io.ReaderAt, size int64) ([]packEntry, [32]byte, error) {
	return readPackLayoutWithScratch(f,size,nil)
}
func readPackLayoutWithScratch(f io.ReaderAt, size int64, scratch *rawSampleIndexScratch) ([]packEntry,[32]byte,error) {
	var entries []packEntry
	var local packDigestSet
	seen:=&local
	var br *bufio.Reader
	if scratch!=nil {
		if scratch.br==nil {
			scratch.br=bufio.NewReaderSize(nil,256<<10)
		}
		br=scratch.br
	}
	bodySHA,err:=scanPackLayout(f,size,br,func(n uint64){
		if scratch!=nil && n<=rawSampleIndexScratchMax {
			if uint64(cap(scratch.entries))<n {
				scratch.entries=make([]packEntry,0,n)
			}
			entries=scratch.entries[:0]
			seen=&scratch.seen
		}else{
			entries=make([]packEntry,0,n)
		}
		seen.reset(n)
	},func(i uint64,e *packEntry) error {
		seen.add(&e.sha)
		entries=append(entries,*e)
		return nil
	})
	if err==nil {
		err=seen.check(len(entries),func(i int)*[32]byte{return &entries[i].sha})
	}
	if err!=nil{return nil,bodySHA,err}
	return entries,bodySHA,nil
}

'''
s=s[:a]+changed+s[z:]
one('''func statPackFile(path string) (packInfo, []packEntry, error) {
	f, err := openPackScan(path)''','''func statPackFile(path string) (packInfo, []packEntry, error) {
	return statPackFileWithScratch(path,nil)
}
func statPackFileWithScratch(path string,scratch *rawSampleIndexScratch) (packInfo, []packEntry,error) {
	f, err := openPackScan(path)''')
a=s.index('func statPackFileWithScratch(');z=s.index('func loadPackFile(',a)
p=s[a:z]
assert p.count('readPackLayout(f, st.Size())')==1
s=s[:a]+p.replace('readPackLayout(f, st.Size())','readPackLayoutWithScratch(f,st.Size(),scratch)')+s[z:]
one('''func loadPackFile(path string) (packInfo, []packEntry, error) {
	info, entries, err := statPackFile(path)''','''func loadPackFile(path string) (packInfo, []packEntry, error) {
	return loadPackFileWithScratch(path,nil)
}
func loadPackFileWithScratch(path string,scratch *rawSampleIndexScratch) (packInfo, []packEntry,error) {
	info, entries, err := statPackFileWithScratch(path,scratch)''')
one('''type rawSampler struct {
	st      *packState''','''type rawSampler struct {
	index *rawSampleIndexScratch
	st *packState''')
one('func (r *rawSampler) close() { r.handles.close() }','func (r *rawSampler) close() { r.handles.close(); r.index=nil }')
one('''	_, es, err := loadPackFile(r.st.packs[u.idx].path)
	if err != nil {
		return 0, err
	}
	return r.savingOf(u, es, limit)''','''	var index *rawSampleIndexScratch
	if ma4306Scratch && u.Records>=32768 && u.Records<=rawSampleIndexScratchMax {
		if r.index==nil {r.index=&rawSampleIndexScratch{}}
		index=r.index
		ma4306Calls++
	}
	_, es, err := loadPackFileWithScratch(r.st.packs[u.idx].path,index)
	if err != nil {return 0,err}
	return r.savingOf(u, es, limit)''')
b.write_text(s)
