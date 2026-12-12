from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''func (p *rgWinPool) collect() {
	debug.FreeOSMemory()
}'''
b='''var ma2382Mode atomic.Uint32
var ma2382Calls atomic.Uint64
var ma2382Forced atomic.Uint64

func (p *rgWinPool) collect() {
    n:=ma2382Calls.Add(1)
    switch ma2382Mode.Load(){
    case 1:if n%4!=0{return}
    case 3:return
    }
    ma2382Forced.Add(1)
	debug.FreeOSMemory()
}'''
assert s.count(a)==1
p.write_text(s.replace(a,b))
