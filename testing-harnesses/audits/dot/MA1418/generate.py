from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
anchor='func (b *packBuilder) Finish() (string, []packEntry, error) {'
i=s.index(anchor)
end=s.index('// Abort closes and removes',i)
stock=s[i:end].replace(anchor,'func ma1418FinishStock(b *packBuilder) (string, []packEntry, error) {',1)
old="""	index := make([]byte, len(b.entries)*packIndexEntrySize)
	for i, e := range b.entries {
		putPackIndexEntry(index[i*packIndexEntrySize:], e)
	}
	b.w.Write(index)
"""
new="""	// Small pack indexes are cheaper to serialize in one allocation.
	const packIndexStreamMinRows = 4096
	var index []byte
	var indexCRC uint32
	if len(b.entries) >= packIndexStreamMinRows {
		indexCRC = b.w.writeIndexSlabs(b.entries)
	} else {
		index = make([]byte, len(b.entries)*packIndexEntrySize)
		for i, e := range b.entries {
			putPackIndexEntry(index[i*packIndexEntrySize:], e)
		}
		b.w.Write(index)
	}
"""
assert s.count(old)==1
s=s.replace(old,new,1)
a='\tb.sum = bodySHA\n\tvar ft [packFooterSize]byte'
assert s.count(a)==1
s=s.replace(a,'\tb.sum = bodySHA\n\tif index != nil { indexCRC = crc32.Checksum(index, packCRC) }\n\tvar ft [packFooterSize]byte',1)
a='bodySHA, crc32.Checksum(index, packCRC), b.v2)'
assert s.count(a)==1
s=s.replace(a,'bodySHA, indexCRC, b.v2)',1)
i=s.index('// Flush returns once every byte written')
s=s[:i]+'''// writeIndexSlabs serializes large tables in bounded scratch. Write copies
// each slab into the normal file/digest pipeline before scratch is reused.
func (w *packWriter) writeIndexSlabs(entries []packEntry) uint32 {
    const rows = 256
    var scratch [rows * packIndexEntrySize]byte
    var sum uint32
    for start := 0;start<len(entries);start+=rows {
        batch:=entries[start:min(start+rows,len(entries))]
        encoded:=scratch[:len(batch)*packIndexEntrySize]
        for i,e:=range batch {putPackIndexEntry(encoded[i*packIndexEntrySize:],e)}
        w.Write(encoded)
        sum=crc32.Update(sum,packCRC,encoded)
    }
    return sum
}

'''+s[i:]
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1415/src/ma1415_bounded_index_test.go').read_text().replace('MA1415','MA1418').replace('BoundedIndex','GatedIndex')
t=t.replace('"fmt"','"fmt"\n "hash/crc32"')
t=t.replace('defer ma1415BoundedRows.Store(false)\n','')
t=t.replace('ma1415BoundedRows.Store(mode == 1)\n','')
t=t.replace('[]int{0, 9, 257, 16384, 98304}','[]int{0, 9, 4095, 4096, 4097, 16384, 98304}')
t=t.replace('if n == 0 || n == 257 {','if n < 16384 {')
t=t.replace('path, entries, e := b.Finish()','var path string\n var entries []packEntry\n if mode==0 {path,entries,e=ma1418FinishStock(b)} else {path,entries,e=b.Finish()}')
t=t.replace('var data [80]byte','width:=80\n if n==4096 {width=4096}\n data:=make([]byte,width)')
assert 'ma1415' not in t and 'ma1418FinishStock(b)' in t and '4097' in t
(p/'src/ma1418_gated_index_test.go').write_text(t+'\n'+stock)
