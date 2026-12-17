"""Generate a test-only twin of DF121's fork descriptor handling."""
import sys
from pathlib import Path

p = Path(sys.argv[1]).read_text()
start = p.index("func (srv *Server) nsRead(")
end = p.index("\n// writeNSDescribeError", start)
orig = p[start:end]
s = orig
def once(a, b):
    global s
    if s.count(a) != 1:
        raise SystemExit(f"source drift: {a}")
    s = s.replace(a, b, 1)
once("e := &nsEntry{i: i}", "e := &nsEntry{i: i}\n\tvar compact *servedManifest")
once("entry, man, err := s.HeadObject(", "entry, sm, err := s.headServed(")
once("e.src, e.contentType = man, entry.contentType\n\t\te.srcID", "compact, e.contentType = sm, entry.contentType\n\t\tman := &sm.man\n\t\te.srcID")
once("cur, sm, err := s.headServed", """chunkCount := func() int {
        if compact != nil { return compact.chunkCount() }
        return len(e.src.Chunks)
    }
    finish := func() *nsEntry {
        if compact != nil { e.src = compact.manifest() }
        return e
    }
    cur, sm, err := s.headServed""")
once("e.expectAbsent = true\n\t\treturn e", "e.expectAbsent = true\n\t\treturn finish()")
once("Chunks: len(e.src.Chunks)", "Chunks: chunkCount()")
once("\n\treturn e\n}", "\n\treturn finish()\n}")
Path(sys.argv[2]).write_text(p[:start]+s+p[end:])
Path(sys.argv[3]).write_text('package main\n\nimport ("errors";"fmt";"net/http")\n\n'+orig.replace("nsRead(", "nsReadOriginalMA4694(", 1))
