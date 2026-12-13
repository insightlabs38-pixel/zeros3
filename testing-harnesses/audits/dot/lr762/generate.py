from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
tag='func scanLocalFileForSync(path string) (chunks []syncLocalChunk, total int64, err error) {'
assert src.count(tag)==1
src=src.replace(tag,'''var lr761ScanHook func(string) ([]syncLocalChunk,int64,error)

'''+tag+'''
	if lr761ScanHook != nil {
		return lr761ScanHook(path)
	}''')
Path('lr762/src/zeros3.go').write_text(src)
old=Path('lr759/pipeline_test.go').read_text()
a=old.index('type cut759');b=old.index('func TestLR759PipelineEdge')
Path('lr762/src/lr762_pipeline_test.go').write_text('''package main
import ("crypto/sha256";"fmt";"io")
type rescanned758 struct{sum [32]byte;off int64;size int}
'''+old[a:b])
