from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text()
out=Path(sys.argv[2]);out.mkdir(exist_ok=True,parents=True)
a=base.index("func (t *digestTable) put(");e=base.index("// liveSet answers",a)
original=base[a:e]
def one(s,a,b):
    assert s.count(a)==1,(s.count(a),a)
    return s.replace(a,b,1)
def gate(txt):
    eager="\tif 2*(len(t.keys)+1) > len(t.slots) {\n\t\tt.grow()\n\t}\n"
    mark="\t\tif p == 0 {\n\t\t\tt.keys, t.lens"
    assert txt.count(eager)==2 and txt.count(mark)==2
    txt=txt.replace(eager,"").replace(mark,"\t\tif p == 0 {\n\t\t\th = t.slotAfterMiss(sum,h)\n\t\t\tt.keys, t.lens")
    insert="""// slotAfterMiss grows only when a new key would cross the load bound.
func (t *digestTable) slotAfterMiss(sum [32]byte, h uint64) uint64 {
	if len(t.keys) < len(t.slots)/2 {
		return h
	}
	t.grow()
	h = t.hash(&sum) & t.mask
	for t.slots[h] != 0 {
		h = (h + 1) & t.mask
	}
	return h
}

"""
    return one(txt,"func (t *digestTable) grow() {",insert+"func (t *digestTable) grow() {")
def reserve(txt, partial=False):
    old="\tn := 2 * len(t.slots)\n\tt.slots, t.mask"
    new="""	n := 2 * len(t.slots)
	if len(t.keys) >= 1024 && cap(t.keys) < n/2 {
		// The slot array already budgets room for n/2 keys. Grow the
		// corresponding dense arrays together on this large transition.
		keys := make([][32]byte, len(t.keys), n/2)
		lens := make([]int64, len(t.lens), n/2)
		copy(keys, t.keys)
		copy(lens, t.lens)
		t.keys, t.lens = keys, lens
	}
	t.slots, t.mask"""
    if partial:
        new=new.replace("if len(t.keys) >= 1024 && cap(t.keys) < n/2 {",
                        "dense := len(t.keys) + len(t.keys)/2\n\tif len(t.keys) >= 1024 && cap(t.keys) < dense {")
        new=new.replace("The slot array already budgets room for n/2 keys. Grow the\n\t\t// corresponding dense arrays together on this large transition.",
                        "Limit immediate dense reserve to 1.5× the existing keys.\n\t\t// This still allows ordinary append growth within the new slot epoch.")
        new=new.replace("len(t.keys), n/2", "len(t.keys), dense").replace("len(t.lens), n/2","len(t.lens), dense")
    return one(txt,old,new)
modes={"stock":original,"defer":gate(original),"reserve":reserve(original),"both":reserve(gate(original)),"capped":reserve(gate(original),True)}
for m in sys.argv[3:] or modes:
    d=out/m;d.mkdir(exist_ok=True)
    (d/"zeros3.go").write_text(base[:a]+modes[m]+base[e:])
