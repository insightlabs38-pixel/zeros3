"""Single-executable parser controls. Count actual eligibility, candidate
probes, hits, table work avoided and publications. Bypass still carries
the AT object layout and entry checks, so retain separate AP timings."""
from pathlib import Path
import sys
out,at,pace=map(Path,sys.argv[1:])
s=(at/'zeros3.go').read_text()
def replace(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
replace('type xdDirectory struct {','''var measureDir = os.Getenv("DIRECTORY")=="on"
var probeDir,hitDir,framesDir,parsedDir,largeDir,saveDir atomic.Int64
type xdDirectory struct {''')
replace('return size >= 64<<10 && c.pc != nil', 'return measureDir && size >= 64<<10 && c.pc != nil')
replace('w := pc.directories[sum[0]', 'probeDir.Add(1); w := pc.directories[sum[0]')
replace('hdr = dir.hdr\n', 'hdr = dir.hdr; hitDir.Add(1); framesDir.Add(int64(len(hdr.frames)))\n')
replace('pc.directories[dir.hdr.sha[0]', 'saveDir.Add(1); pc.directories[dir.hdr.sha[0]')
replace('hdr = h\n\t\t\tif c.shareDirectory', 'hdr = h; parsedDir.Add(1); if hdr.hdrLen>=64<<10 {largeDir.Add(1)}\n if c.shareDirectory')
(out/'zeros3.go').write_text(s)
s=pace.read_text()
replace('before := current()', '''readDir:=func() [6]int64{return [6]int64{probeDir.Load(),hitDir.Load(),framesDir.Load(),parsedDir.Load(),largeDir.Load(),saveDir.Load()}}
 dir0:=readDir()
 before := current()''')
replace('after := current()', '''after := current()
 dir1:=readDir()
 for i:=range dir0 {dir1[i]-=dir0[i]}
 fmt.Printf("directory=%t probes=%d hits=%d frames=%d parsed=%d large=%d saved=%d\\n",measureDir,dir1[0],dir1[1],dir1[2],dir1[3],dir1[4],dir1[5])''')
(out/'lab.go').write_text(s)
