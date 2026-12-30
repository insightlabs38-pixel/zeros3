import pathlib,sys,difflib

def transform(old):
 start=old.index(' if s.block!=id{if int64(alloc)>s.remainingPhysical');end=old.index('\n b:=append([]byte(nil),s.buf',start);loader=old[start:end]
 assert loader.count('s.block=id')==1
 helper='\nfunc(s *DuckDBPhysicalSegmentReader) loadBlock(id uint64)error{\n alloc:=s.d.AllocationBytes;if id>=s.d.Headers[s.d.Active].Count||id>=uint64(len(s.d.Blocks))||s.free[id]||s.d.SourceBytes<12288||alloc>uint64(s.d.SourceBytes-12288)||id>uint64(s.d.SourceBytes-12288)/alloc-1{return fmt.Errorf("DuckDB segment reader: source extent")}\n'+loader.replace('return nil,','return ')+'\n return nil\n}\n'
 new=old[:start]+' if e:=s.loadBlock(id);e!=nil{return nil,e}'+old[end:];return new+helper+'\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text()
if __name__=='__main__':
 p=pathlib.Path(sys.argv[1]);old=p.read_text();new=transform(old);pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
 if '--extract' in sys.argv: p.write_text(new)
