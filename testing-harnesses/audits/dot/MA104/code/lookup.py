from pathlib import Path
import sys
src,dst,*m=sys.argv[1:]
s=Path(src).read_text()
def edit(a,b,restrict=None):
 global s
 if restrict:
  x=s.index(restrict[0]); y=s.index(restrict[1],x+len(restrict[0]))
  z=s[x:y];assert z.count(a)==1,(z.count(a),a[:80]);s=s[:x]+z.replace(a,b)+s[y:]
 else:
  assert s.count(a)==1,(s.count(a),a);s=s.replace(a,b)
sc=('func repDXnewOffCoderAt(', 'func (oc *repDXstreamOffCoder) put(')
if 'bucket' in m:
 edit('type repDXstreamOffKind struct {','''type repDXoffBuckets struct {
	lo, hi int64
	shift uint
	start [257]uint32
}

func repDXmakeOffBuckets(list []int64) *repDXoffBuckets {
	if len(list) < 512 { return nil }
	p := &repDXoffBuckets{lo:list[0],hi:list[len(list)-1]}
	p.shift = uint(max(0,bits.Len64(uint64(p.hi-p.lo))-8))
	j:=0
	for k:=0;k<256;k++ {
		p.start[k]=uint32(j)
		for j < len(list) && int((list[j]-p.lo)>>p.shift)==k { j++ }
	}
	p.start[256]=uint32(j)
	return p
}

type repDXstreamOffKind struct {
	bucket *repDXoffBuckets''')
 edit('cls  *repIXClassIndex','cls  *repIXClassIndex\n\t\tbucket *repDXoffBuckets',sc)
 edit('tb.cls = repIXNewClassIndex(hs, ids, k0)','tb.cls = repIXNewClassIndex(hs, ids, k0)\n\t\t\ttb.bucket = repDXmakeOffBuckets(tb.list)',sc)
 edit('list: tb.list, seen:', 'list: tb.list, bucket:tb.bucket, seen:',sc)
old='''	o := sort.Search(len(ko.list), func(i int) bool { return ko.list[i] >= pos })
	ok := o < len(ko.list) && ko.list[o] == pos'''
if 'bucket' in m:
 edit(old,'''	list, first := ko.list, 0
	if b := ko.bucket; b != nil && pos >= b.lo && pos <= b.hi {
		k := int((pos-b.lo)>>b.shift)
		first = int(b.start[k])
		list = list[first:int(b.start[k+1])]
	}
	o, ok := slices.BinarySearch(list,pos)
	o += first''')
elif 'keepstock' not in m:
 edit(old,'	o, ok := slices.BinarySearch(ko.list,pos)')
if 'std' in m:
 edit('o, ok := slices.BinarySearch(list,pos)\n\to += first','o := sort.Search(len(list), func(i int) bool { return list[i] >= pos })\n\tok := o < len(list) && list[o] == pos\n\to += first')
if 'ordinal' in m:
 edit('return ko.cls.Put(binary.AppendUvarint(dst, 1), o)','dst = binary.AppendUvarint(dst, 1)\n\t// Dense ordinal handles are constructed in native input order.\n\tif ko.cls.unique { return ko.cls.pi.Put(dst,uint32(o)) }\n\treturn ko.cls.Put(dst,o)')
Path(dst).write_text(s)
