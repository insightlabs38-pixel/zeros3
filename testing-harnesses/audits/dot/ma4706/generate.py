"""Test-only stock vs binary fork source refs, with complete CAS verification."""
import sys
from pathlib import Path

s=Path(sys.argv[1]).read_text()
def once(x,a,b):
    if x.count(a)!=1:raise SystemExit("source drift: "+a)
    return x.replace(a,b)

entry_start=s.index("type nsEntry struct")
entry_end=s.index("\n// errNSRecheck",entry_start)
entry=s[entry_start:entry_end]
entry=once(entry,"type nsEntry struct {","type nsEntry struct {\n compactSource *servedManifest")
s=s[:entry_start]+entry+s[entry_end:]

a=s.index("func (srv *Server) nsRead(")
z=s.index("\n// writeNSDescribeError",a)
stock=s[a:z]
p=once(stock,"nsRead(", "nsReadBinaryMA4706(")
p=once(p,"entry, man, err := s.HeadObject(", "entry, source, err := s.headServed(")
p=once(p,"e.src, e.contentType = man, entry.contentType\n\t\te.srcID", "e.compactSource, e.src, e.contentType = source, source.man, entry.contentType\n\t\tman := &source.man\n\t\te.srcID")
p=once(p,"Chunks: len(e.src.Chunks),","Chunks: e.sourceChunksMA4706(),")
dispatch="""var ma4706Lazy atomic.Bool
func (e *nsEntry) sourceChunksMA4706() int {
    if e.compactSource!=nil {return e.compactSource.chunkCount()}
    return len(e.src.Chunks)
}
func (srv *Server) nsRead(req nsBatchRequest, ix *snapshotIndex, i int, out *nsBatchOutcome) *nsEntry {
    if ma4706Lazy.Load() && req.Op == "fork" {return srv.nsReadBinaryMA4706(req,ix,i,out)}
    return srv.nsReadStockMA4706(req,ix,i,out)
}
"""
s=s[:a]+dispatch+once(stock,"nsRead(","nsReadStockMA4706(")+"\n"+p+s[z:]

a=s.index("func (srv *Server) nsVerify(")
z=s.index("\n// nsCheck",a)
v=s[a:z]
v=once(v,"refs := make([]chunkRef, len(e.src.Chunks))","refs := make([]chunkRef, e.sourceChunksMA4706())")
v=once(v,"for i, c := range e.src.Chunks {","for i := range refs {")
v=once(v,"sum, norm, err := normalizedSyncDigest(c.SHA256, c.Length)", """var sum [32]byte
            var length int64
            var norm string
            var err error
            if e.compactSource != nil {
                length = e.compactSource.length(i)
                if length <= 0 || length > maxSyncChunkBytes {
                    err = fmt.Errorf("invalid chunk length %d (want 1..%d)", length, maxSyncChunkBytes)
                } else {
                    sum = e.compactSource.sum(i)
                    norm = hex.EncodeToString(sum[:])
                }
            } else {
                c := e.src.Chunks[i]
                length = c.Length
                sum, norm, err = normalizedSyncDigest(c.SHA256, length)
            }""")
# Every subsequent length use remains exact, including the error text.
v=v.replace("len(data)) != c.Length","len(data)) != length").replace("norm, c.Length, len(data)","norm, length, len(data)").replace("total += c.Length","total += length").replace("Length: c.Length","Length: length")
Path(sys.argv[2]).write_text(s[:a]+v+s[z:])
