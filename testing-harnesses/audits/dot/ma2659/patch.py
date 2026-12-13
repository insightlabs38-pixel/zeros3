from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='type syncObjectDescriptor struct {'
assert s.count(old)==1
s=s.replace(old,old+'\n\tNativeChunkCount *int `json:"native_chunk_count,omitempty"`')
a=s.index('func (srv *Server) handleSyncDescribeObject')
b=s.index('// rootRef identifies',a)
m=s[a:b]
old='''	writeSyncJSON(w, http.StatusOK, syncObjectDescriptor{'''
assert m.count(old)==1
m=m.replace(old,'''	var nativeCount *int
	if projectBatch {
		n:=len(man.Chunks)
		nativeCount=&n
	}
	writeSyncJSON(w, http.StatusOK, syncObjectDescriptor{
		NativeChunkCount:nativeCount,''')
Path(sys.argv[2]).write_text(s[:a]+m+s[b:])
