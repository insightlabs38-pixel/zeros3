import sys
from pathlib import Path
stock=Path(sys.argv[1]).read_text()
a=stock.index("func (srv *Server) nsVerify(")
z=stock.index("\n// nsCheck",a)
p=stock[a:z]
old="parallelFor(len(entries), min(8, maintWorkers()), 1, func(k int) {"
new="""// Each worker consumes verified packed data before its next read.
    // The serving FD mode keeps exactly the previous checks; a virtual
    // result still owns a separate buffer for its CAS publication.
    parallelForState(len(entries), min(8, maintWorkers()), 1,
    func() *packHandles { return &packHandles{fds:&s.fds,scratch:true} },
    func(h *packHandles) { h.close() },
    func(h *packHandles,k int) {"""
if p.count(old)!=1 or p.count("s.casReadOrVirtual(sum)")!=1:raise SystemExit("owner drift")
p=p.replace(old,new,1).replace("s.casReadOrVirtual(sum)","s.casReadOrVirtualH(sum,h)",1)
Path(sys.argv[2]).write_text(stock[:a]+p+stock[z:])
