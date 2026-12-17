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
candidate=once(stock,"nsVerify(","nsVerifyScratchMA4722(")
candidate=once(candidate,"parallelFor(len(entries), min(8, maintWorkers()), 1, func(k int) {",
    """parallelForState(len(entries), min(8, maintWorkers()), 1,
    func() *packHandles { return &packHandles{fds:&s.fds,scratch:ma4722Mode.Load()==2} },
    func(h *packHandles) { h.close() },
    func(h *packHandles,k int) {""")
candidate=once(candidate,"s.casReadOrVirtual(sum)","s.casReadOrVirtualH(sum,h)")
dispatch="""var ma4722Mode atomic.Int32
func (srv *Server) nsVerify(entries []*nsEntry, out []nsBatchOutcome) {
    if mode:=ma4722Mode.Load();mode==1||mode==2 {srv.nsVerifyScratchMA4722(entries,out);return}
    srv.nsVerifyStockMA4722(entries,out)
}
"""
Path(sys.argv[2]).write_text(s[:a]+dispatch+once(stock,"nsVerify(","nsVerifyStockMA4722(")+"\n"+candidate+s[z:])
