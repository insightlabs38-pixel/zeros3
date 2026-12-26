from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
def inc(a,b,n=1):
 global s
 assert s.count(a)==n,(a,s.count(a))
 s=s.replace(a,b)
inc('vroots map[string]volRootRefs','vroots map[volInventoryKey]volRootRefs')
inc('removed map[string]bool      // keys removed', 'removed map[volInventoryKey]bool // keys removed')
inc('s.vols.removed = map[string]bool{}','s.vols.removed = map[volInventoryKey]bool{}',2)
inc('s.vols.removed[volKey(id, snapCatGen)] = true','s.vols.removed[volInventoryKey{volKey(id, snapCatGen), inventorySnapshot}] = true')
inc('s.vols.removed[volKey(vol, g)] = true','kind := inventoryVolume\n\t\t\tif k == fileTreeKind {kind=inventoryTree}\n\t\t\ts.vols.removed[volInventoryKey{volKey(vol,g),kind}] = true')
inc('g.vroots[volKey(id, snapCatGen)]','g.vroots[volInventoryKey{volKey(id,snapCatGen),inventorySnapshot}]')
inc('known map[string]volRootRefs','known map[volInventoryKey]volRootRefs',3)
inc('removed map[string]bool','removed map[volInventoryKey]bool',3)
a='type volRootRefs struct {'
b='''// volInventoryKey names a root within derived graph state. The raw key
// remains the report/path identity; distinct root kinds can share that key.
type volInventoryKey struct {key string; kind uint8}
const (
 inventoryVolume uint8=iota
 inventoryTree
 inventorySnapshot
)
func (r volRootRefs) inventoryKind() uint8 {
 if r.geo==(volGeo{}) {return inventoryTree}
 if r.geo==snapGeo {return inventorySnapshot}
 return inventoryVolume
}
func (r volRootRefs) inventoryKey() volInventoryKey {return volInventoryKey{r.key,r.inventoryKind()}}
type volRootRefs struct {'''
inc(a,b)
# three native inventory captures use their already established kind before reading.
needle='if k, ok := known[key]; ok && !removed[key] {'
assert s.count(needle)==3
for typ in ('inventoryVolume','inventoryTree','inventorySnapshot'):
 s=s.replace(needle,'if k, ok := known[volInventoryKey{key,'+typ+'}]; ok && !removed[volInventoryKey{key,'+typ+'}] {',1)
a='''	slices.SortFunc(c.roots, func(a, b volRootRefs) int { return cmp.Compare(a.key, b.key) })
	for i := range c.roots { // generations are fixed-width hex, and "uncommitted" sorts after them
		id, _, _ := strings.Cut(c.roots[i].key, "/")
		c.roots[i].old = i+1 < len(c.roots) && strings.HasPrefix(c.roots[i+1].key, id+"/") && !strings.HasSuffix(c.roots[i+1].key, "/uncommitted")
	}'''
b='''	slices.SortFunc(c.roots, func(a,b volRootRefs)int{return cmp.Or(cmp.Compare(a.key,b.key),cmp.Compare(a.inventoryKind(),b.inventoryKind()))})
	// Raw keys are still sorted by ID and generation; the three categories
	// can interleave within one ID. Track later committed generations by kind.
	var lastID string
	var later [3]bool
	for i:=len(c.roots)-1;i>=0;i-- {
		r:= &c.roots[i]
		id,gen,_:=strings.Cut(r.key,"/")
		if id!=lastID {later=[3]bool{};lastID=id}
		k:=r.inventoryKind()
		r.old=gen!="uncommitted"&&later[k]
		if gen!="uncommitted" {later[k]=true}
	}'''
inc(a,b)
inc('g.vroots, g.vnodes = make(map[string]volRootRefs','g.vroots, g.vnodes = make(map[volInventoryKey]volRootRefs')
inc('g.vroots[r.key] = r','g.vroots[r.inventoryKey()] = r')
inc('roots map[string]volRootRefs // every root','roots map[volInventoryKey]volRootRefs // every root')
inc('roots: make(map[string]volRootRefs','roots: make(map[volInventoryKey]volRootRefs')
inc('d.roots[r.key] = r','d.roots[r.inventoryKey()] = r')
inc('g.vroots[r.key]','g.vroots[r.inventoryKey()]')
inc('for key, r := range g.vroots {\n\t\tvol, gen, _ := strings.Cut(key, "/")\n\t\tif int(crc32.ChecksumIEEE([]byte(key)))','for _, r := range g.vroots {\n\t\tvol, gen, _ := strings.Cut(r.key, "/")\n\t\tif int(crc32.ChecksumIEEE([]byte(r.key)))')
inc('''			class := uint8(usageCurrent) // the newest generation: the roots are sorted
			if i+1 < len(c.roots) && gen != "uncommitted" {
				next, g, _ := strings.Cut(c.roots[i+1].key, "/")
				if next == id && g != "uncommitted" {
					class = usageRetained
				}
			}''','''			class := uint8(usageCurrent)
			if r.old {class=usageRetained}''')
Path(sys.argv[2]).write_text(s)
subprocess.run(['gofmt','-w',sys.argv[2]],check=True)
