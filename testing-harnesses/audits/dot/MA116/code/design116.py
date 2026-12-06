"""Generate exact, independently selectable CLR candidate directory variants."""
from pathlib import Path
import sys

source, target, *options = sys.argv[1:]
s = Path(source).read_text()
opt = set(options)
if opt - {"hash", "bounds", "heap", "row", "take", "ordered"}:
    raise ValueError(opt)

def edit(name, pairs):
    global s
    i=s.index(name)
    j=s.find("\n}\n",i)+3
    assert j>i
    part=s[i:j]
    for old,new in pairs:
        if old not in part:
            raise ValueError((name,old))
        part=part.replace(old,new,1)
    s=s[:i]+part+s[j:]

if "hash" in opt:
    def insert():
        return '''func repCLstrIndexIdentity(entry []byte, off int) repIXIdentity {
	var prefix, suffix [10]byte
	return repIXHash(repCLtagStr, binary.AppendUvarint(prefix[:0], uint64(len(entry))),
		entry, binary.AppendUvarint(suffix[:0], uint64(off)))
}

'''
    k=s.index("func (c *repCLCtx) StrIndex")
    s=s[:k]+insert()+s[k:]
    edit("func (c *repCLCtx) StrIndex",[
        ('repIXHash(repCLtagStr, repCLlp(entry), []byte{0})','repCLstrIndexIdentity(entry, 0)'),
        ('repIXHash(repCLtagStr, repCLlp(entry), binary.AppendUvarint(nil, uint64(o-start)))','repCLstrIndexIdentity(entry, o-start)')])
if "bounds" in opt:
    edit("func (c *repCLCtx) StrIndex",[
        ('''start, xi := 0, 0
	for i := 0; i <= len(c.str); i++ {
		if i < len(c.str) && c.str[i] != 0 {
			continue
		}''','''start, xi := 0, 0
	// The physical heap is immutable in this stage. The final logical
	// entry at len(str) is separate from its physical NUL positions.
	add := func(i int) bool {'''),
        ('return repIXNewClassIndex(nil, nil, c.K0)','return false'),
        ('return repIXNewClassIndex(nil, nil, c.K0)','return false'),
        ('''start = i + 1
	}
	c.strIdx''','''start = i + 1
		return true
	}
	if c.strEnds != nil {
		for _, end := range c.strEnds {
			if !add(int(end)) {
				return repIXNewClassIndex(nil, nil, c.K0)
			}
		}
	} else {
		for i, b := range c.str {
			if b == 0 && !add(i) {
				return repIXNewClassIndex(nil, nil, c.K0)
			}
		}
	}
	if !add(len(c.str)) {
		return repIXNewClassIndex(nil, nil, c.K0)
	}
	c.strIdx''')])
if "heap" in opt:
    # Only reserve the static bound when the entire physical heap plus
    # suffix schedule cannot hit the decoded identity work budget early.
    edit("func (c *repCLCtx) StrIndex",[
        ('''var ids []repIXIdentity
	start''','''var ids []repIXIdentity
	n, extra := len(c.strEnds)+1, len(c.StrExtra)
	bound := int64(extra+1)*int64(len(c.str)) + int64(n+extra)
	if c.strEnds != nil && c.err == nil && (c.workLimit == 0 || bound <= c.workLimit-c.workUsed) {
		handles = make([]int, 0, n+extra)
		ids = make([]repIXIdentity, 0, n+extra)
	}
	start''')])
    edit("func (c *repCLCtx) GuidIndex",[
        ('''handles := []int{0}
	ids := []repIXIdentity{repCLnullID}''','''handles := make([]int, 1, n+1)
	ids := make([]repIXIdentity, 1, n+1)
	ids[0] = repCLnullID''')])
    edit("func (c *repCLCtx) BlobIndex",[
        ('''var handles []int
	var ids []repIXIdentity''','''n := len(c.Blobs)
	if !all {
		n = 0
		for i := range c.Blobs {
			if c.Marks[i] == repCLBlobOpaque {
				n++
			}
		}
	}
	handles := make([]int, 0, n)
	ids := make([]repIXIdentity, 0, n)''')])
if "row" in opt:
    edit("func (c *repCLCtx) rowIndexEx",[
        ('candidates := 1\n\tfor _, t := range repCLSetTables(set) {','candidates := 1\n\ttables := repCLSetTables(set)\n\tfor _, t := range tables {'),
        ('for _, t := range repCLSetTables(set) {','for _, t := range tables {')])
if opt & {"take","ordered"}:
    i=s.index('func repIXNewClassIndex(')
    j=s.index('\n\tc :=',i)
    s=s[:j]+'''
	return repIXBuildClassIndex(handles, ids, k0, false)
}

// local is only for disposable CLR candidate arrays transferred to the index.
func repIXBuildClassIndex(handles []int, ids []repIXIdentity, k0 int, local bool) *repIXClassIndex {'''+s[j:]
    old='''		hOrder := make([]uint32, len(order))'''
    if "ordered" in opt:
        edit("func repIXBuildClassIndex",[(old,'''		if local && repIXStrictHandles(handles[:len(ids)]) {
			c.unique = true
			c.members, ids = repIXOwnClassArrays(handles[:len(ids)], ids, local)
			c.pi = repIXPrefixFromOrder(ids, k0, order)
			return c
		}
'''+old)])
        k=s.index('func repIXBuildClassIndex')
        s=s[:k]+'''func repIXStrictHandles(h []int) bool {
	for i := 1; i < len(h); i++ {
		if h[i] <= h[i-1] {
			return false
		}
	}
	return true
}

'''+s[k:]
        edit("func (c *repIXClassIndex) Put",[
            ('''if c.unique {
		j := sort.Search''','''if c.unique {
		if c.handleOrder == nil {
			j, ok := slices.BinarySearch(c.members, h)
			if !ok {
				return dst, repIXbad("handle %d is not in the table", h)
			}
			return c.pi.Put(dst, uint32(j))
		}
		j := sort.Search''')])
    if "take" in opt:
        edit("func repIXBuildClassIndex",[
            ('''c.members = append([]int(nil), handles[:len(ids)]...)
			c.pi = repIXPrefixFromOrder(append([]repIXIdentity(nil), ids...), k0, order)''','''c.members, ids = repIXOwnClassArrays(handles[:len(ids)], ids, local)
			c.pi = repIXPrefixFromOrder(ids, k0, order)''')])
    k=s.index('func repIXBuildClassIndex')
    predicate = "local && " if "take" in opt else "false && "
    s=s[:k]+'''func repIXOwnClassArrays(h []int, ids []repIXIdentity, local bool) ([]int, []repIXIdentity) {
	// Don't keep large spare capacities from a growing caller buffer.
	if '''+predicate+'''cap(h)-len(h) <= max(8, len(h)/16) && cap(ids)-len(ids) <= max(8, len(ids)/16) {
		return h, ids
	}
	return append([]int(nil), h...), append([]repIXIdentity(nil), ids...)
}

'''+s[k:]
    edit("func (c *repCLCtx) classIndex",[
        ('return repIXNewClassIndex(handles, ids, k)','return repIXBuildClassIndex(handles, ids, k, true)')])
Path(target).write_text(s)
