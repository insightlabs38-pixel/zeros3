from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
u="func (c *repDXcur) leb() (v uint32, n int) {"
v="func (c *repDXcur) sleb() int32 {"
assert s.count(u)==s.count(v)==1
s=s.replace(u,"""// Local profiling only. The checked parser remains the observation oracle.
var ma107Profile *[2][7][2]int
func (c *repDXcur) leb() (uint32,int) {
  hit:=0
  if c.p>=c.b.lo && c.p-c.b.lo<int64(len(c.b.buf)) {hit=1}
  v,n:=c.ma107leb()
  if h:=ma107Profile; h!=nil {h[0][min(n,6)][hit]++}
  return v,n
}
func (c *repDXcur) ma107leb() (v uint32, n int) {""")
s=s.replace(v,"""func (c *repDXcur) sleb() int32 {
  hit:=0
  if c.p>=c.b.lo && c.p-c.b.lo<int64(len(c.b.buf)) {hit=1}
  at:=c.p
  v:=c.ma107sleb()
  if h:=ma107Profile; h!=nil {h[1][min(c.p-at,6)][hit]++}
  return v
}
func (c *repDXcur) ma107sleb() int32 {""")
Path(dst).write_text(s)
