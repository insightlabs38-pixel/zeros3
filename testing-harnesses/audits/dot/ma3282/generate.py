from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
k="func (c *chunkCache) repeat(sum *[32]byte) bool {"
assert s.count(k)==1
i=s.index(k)
j=s.index("\n// offer ",i)
part=s[i:j].replace(k,"""func (c *chunkCache) repeat(sum *[32]byte) bool {
    return c.ma3282ObserveSpan(sum,true)
}
func (c *chunkCache) ma3282ObserveSpan(sum *[32]byte, record bool) bool {""")
assert part.count("slot.Store(fp)")==1
part=part.replace("slot.Store(fp)","if record{slot.Store(fp)}")
s=s[:i]+part+s[j:]
i=s.index("func (m *manifestReader) span(")
j=s.index("\n// primary ",i)
part=s[i:j]
k="if loc, ok := m.primary(sum, length); !ok || !m.pr.st.spanReadable(loc) {"
assert part.count(k)==1
part=part.replace(k,"""loc, ok := m.primary(sum, length)
    if !ok || !m.pr.st.spanReadable(loc) {""")
k="if _, ok := m.cc.get(&sum); ok || m.admit && m.cc.repeat(&sum) {"
assert part.count(k)==1
part=part.replace(k,"""deferDoor := ma3282DeferredDoor.Load() && m.admit &&
        hi-lo <= remoteHedgeMax && remoteBodyCount.Load()>0 &&
        remoteBodyAt(m.pr.st.packs[loc.pack].path)!=nil
    if _, ok := m.cc.get(&sum); ok || m.admit && m.cc.ma3282ObserveSpan(&sum,!deferDoor) {""")
k="return data[lo-at : hi-at], true"
assert part.count(k)==1
part=part.replace(k,"""if deferDoor{m.cc.ma3282ObserveSpan(&sum,true)}
    """+k)
s=s[:i]+"var ma3282DeferredDoor atomic.Bool\n\n"+part+s[j:]
b.write_text(s)
