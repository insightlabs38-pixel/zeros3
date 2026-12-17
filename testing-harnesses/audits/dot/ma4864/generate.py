from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
for fn,end in [("handleSyncDescribeObject(", "\n// rootRef"),
               ("handleSnapshotDescribeObject(", "\n// snapshotSessionTable")]:
    i=s.index("func (srv *Server) "+fn)
    j=s.index(end,i)
    m=s[i:j]
    for q,r in [
        ("""	chunks := make([]syncChunkDescriptor, len(man.Chunks))
	for i, c := range man.Chunks {
		chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
	}
""",""),
        ("writeSyncJSON(w, http.StatusOK, syncObjectDescriptor{","writeDescriptorChunkViewMA4864(w, syncObjectDescriptor{"),
        ("Metadata: metadata, Chunks: chunks,\n\t})","Metadata: metadata,\n\t}, man.Chunks)"),
    ]:
        assert m.count(q)==1,(fn,q)
        m=m.replace(q,r)
    s=s[:i]+m+s[j:]
assert '"sync/atomic"' in s
s+="""

var borrowDescriptorChunksMA4864 atomic.Bool

// Require the exact public fields and tags before borrowing storage rows.
var _ struct {
	SHA256 string `json:"sha256"`
	Length int64  `json:"length"`
} = chunkRef{}

func writeDescriptorChunkViewMA4864(w http.ResponseWriter, d syncObjectDescriptor, rows []chunkRef) {
	if !borrowDescriptorChunksMA4864.Load() {
		d.Chunks=make([]syncChunkDescriptor,len(rows))
		for i,c:=range rows {d.Chunks[i]=syncChunkDescriptor{SHA256:c.SHA256,Length:c.Length}}
		writeSyncJSON(w,http.StatusOK,d)
		return
	}
	if rows==nil { rows=[]chunkRef{} }
	// The shallower field is the only "chunks" field JSON selects.
	v:=struct {
		syncObjectDescriptor
		Chunks []chunkRef `json:"chunks"`
	}{syncObjectDescriptor:d,Chunks:rows}
	writeSyncJSON(w,http.StatusOK,v)
}
"""
b.write_text(s)
