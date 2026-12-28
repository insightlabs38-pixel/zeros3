"""An optional fixed amount of side work instead of truncating at the last
foreground completion. Use signed requests with an unmodified test oracle.
A late client never skips arrivals. Include drain time and physical costs.
Unmatched controls in this executable retain the original stop rule."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('period := time.Duration(periodUS) * time.Microsecond','''period := time.Duration(periodUS) * time.Microsecond
    matched := os.Getenv("ASTRA_MATCH")
    fixed:=matched!=""
    if fixed && (len(mixed)!=2 || preview>0 || os.Getenv("SAMPLE_RSS")!="" || strings.HasSuffix(spec,"+scrub") || matched!="burst" && matched!="steady"){t.Fatal("matched setup")}
    deadlines:=make([]int64,n)
    starts:=make([]int64,n)
    ends:=make([]int64,n)
    sideFinish:=make([]int64,len(mixed))''')
sub('for k := 0; ; k++ {','for k := 0; !fixed || k<n; k++ {')
sub('now := time.Now()\n','now := time.Now()\n sideFinish[id]=now.Sub(epoch).Microseconds()\n')
sub('stop := make(chan struct{})','epoch:=start;stop := make(chan struct{})')
sub('t0 := time.Now()', '''due:=start
    if matched=="steady" {due=start.Add(time.Duration(i)*period);if left:=time.Until(due);left>0 {time.Sleep(left)}}
    t0:=time.Now()
    if fixed {starts[i]=t0.Sub(due).Microseconds()}''')
sub('lat[i] = time.Since(t0).Microseconds()', '''finish:=time.Now()
    lat[i]=finish.Sub(t0).Microseconds()
    if fixed {deadlines[i]=finish.Sub(due).Microseconds();ends[i]=finish.Sub(epoch).Microseconds()}''')
sub('close(stop)','if fixed {bg.Wait(); active.Wait()};close(stop)')
sub('planned := int((wall - time.Duration(j)*period/time.Duration(len(mixed)) + period - 1) / period)','''planned := int((wall - time.Duration(j)*period/time.Duration(len(mixed)) + period - 1) / period)
    if fixed {planned=len(deadlines);if n!=planned{t.Fatal("dropped work")}}''')
sub('slices.Sort(first)','''slices.Sort(first)
    if fixed {
        slices.Sort(starts);slices.Sort(deadlines)
        fmt.Printf("matched=%s fgFinish=%d historyFinish=%d tinyFinish=%d fgStart95=%d fgDue50=%d fgDue95=%d fgDue99=%d\\n",matched,slices.Max(ends),sideFinish[0],sideFinish[1],starts[(n*95-1)/100],deadlines[(n-1)/2],deadlines[(n*95-1)/100],deadlines[(n*99-1)/100])
    }''')
p.write_text(s)
