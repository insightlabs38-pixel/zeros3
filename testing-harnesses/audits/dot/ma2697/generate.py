from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(s,a,b):
 assert s.count(a)==1,a
 return s.replace(a,b)
def scope(s,name):
 a=s.index('func '+name+'('); b=s.index('\n}\n',a)+3
 return s[a:b]
old=scope(s,'(s *Store) codeBundleChunks')
stock=edit(old,'codeBundleChunks(','ma2697StockCodeBundleChunks(')
stock=edit(stock,'s.codeBundleChunk(', 's.ma2697StockCodeBundleChunk(')
one=scope(s,'(s *Store) codeBundleChunk')
stockChunk=edit(one,'codeBundleChunk(','ma2697StockCodeBundleChunk(')
Path(sys.argv[3]).write_text('package main\nimport ("fmt";"runtime";"sync")\n'+stock+'\n'+stockChunk)
n=edit(old,'comp := newCompressor(compress)','var comp *packCompressor')
n=edit(n,'\t\t\t\tsl := &ring[j.n%len(ring)]','\t\t\t\tsl := &ring[j.n%len(ring)]')
n=edit(n,'''\t\t\t\tfunc() {
					defer func() { sl.panic = recover() }()''','''\t\t\t\tfunc() {
					defer func() { sl.panic = recover() }()
					if compress && comp == nil {
						// The bundle uses independent coding. Small-record DEFLATE
						// may never need the standard-library flate writer.
						comp = &packCompressor{}
					}''')
s=edit(s,old,n)
one=scope(s,'(s *Store) codeBundleChunk')
new=edit(one,'\tpayload, codec := comp.encode(data)','''\t// Bundle workers have no block, native, or preset template. The small
	// independent encoder does not need the standard flate writer.
	if comp != nil && comp.fw == nil && (!pdSmallRecords || len(data) > packPresetMaxRecord) {
		comp.fw = newPackCompressor().fw
	}
	payload, codec := comp.encode(data)''')
s=edit(s,one,new)
Path(sys.argv[2]).write_text(s)
