"""Test-only signed fork verifier with one borrowed scratch handle per worker."""
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index("func (srv *Server) nsVerify(")
z=s.index("\n// nsCheck",a)
stock=s[a:z]
def once(x,a,b):
    if x.count(a)!=1: raise SystemExit("source drift: "+a)
    return x.replace(a,b,1)
candidate=once(stock,"nsVerify(","nsVerifyScratchMA4718(")
candidate=once(candidate,"parallelFor(len(entries), min(8, maintWorkers()), 1, func(k int) {",
    """parallelForState(len(entries), min(8, maintWorkers()), 1,
    func() *packHandles { return &packHandles{fds:&s.fds,scratch:true} },
    func(h *packHandles) { h.close() },
    func(h *packHandles,k int) {""")
candidate=once(candidate,"s.casReadOrVirtual(sum)","s.casReadOrVirtualH(sum,h)")
dispatch="""var ma4718Lazy atomic.Bool
func (srv *Server) nsVerify(entries []*nsEntry, out []nsBatchOutcome) {
    if ma4718Lazy.Load() {srv.nsVerifyScratchMA4718(entries,out);return}
    srv.nsVerifyStockMA4718(entries,out)
}
"""
Path(sys.argv[2]).write_text(s[:a]+dispatch+once(stock,"nsVerify(","nsVerifyStockMA4718(")+"\n"+candidate+s[z:])
