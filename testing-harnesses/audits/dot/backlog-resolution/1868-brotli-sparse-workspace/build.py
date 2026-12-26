from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
repl('e.h = hcBrotliz3_newHasher(e.quality, e.lgwin, int(e.hint), int(e.rb.mask), e.legacy, hcBrotliz3_theDict.Load())','''// For a small terminal first block, the dense q8/q9 workspace greatly
        // exceeds the number of touched history slots. Sparse rows retain the
        // very same circular counters and positions.
        e.h = hcBrotliz3_newHasherStorage(e.quality, e.lgwin, int(e.hint), int(e.rb.mask), e.legacy, hcBrotliz3_theDict.Load(), isLast && bytes <= 64<<10 && e.quality >= 8)''')
repl('t           *hcBrotliz3_hashTables\n\tmask','t           *hcBrotliz3_hashTables\n sparse *hcBrotliz3_sparseTable\n\tmask')
repl('''func hcBrotliz3_newHasher(quality, lgwin, sizeHint, mask int, legacy bool, dict *hcBrotliz3_encDict) *hcBrotliz3_hasher {
	h :=''', '''func hcBrotliz3_newHasher(quality, lgwin, sizeHint, mask int, legacy bool, dict *hcBrotliz3_encDict) *hcBrotliz3_hasher {
 return hcBrotliz3_newHasherStorage(quality,lgwin,sizeHint,mask,legacy,dict,false)
}
func hcBrotliz3_newHasherStorage(quality, lgwin, sizeHint, mask int, legacy bool, dict *hcBrotliz3_encDict,sparse bool) *hcBrotliz3_hasher {
	h :=''')
repl('''// Bucket contents are only read below their counters, so recycled tables need just the''','''if sparse {
  if t,ok:=hcBrotliz3_sparsePool.Get().(*hcBrotliz3_sparseTable);ok && len(t.num)==1<<bucketBits {
   h.sparse=t;clear(t.num)
  } else {
   h.sparse=&hcBrotliz3_sparseTable{num:make([]uint16,1<<bucketBits),small:make([]uint32,4<<bucketBits)}
  }
  h.num=h.sparse.num
  return h
 }
 // Bucket contents are only read below their counters, so recycled tables need just the''')
repl('''var hcBrotliz3_hasherPool sync.Pool

func (h *hcBrotliz3_hasher) release() {''','''var hcBrotliz3_hasherPool sync.Pool

// Four inline slots per key; uncommon wider rows grow geometrically to the
// existing fixed ring capacity. Nothing is shared between live streams.
type hcBrotliz3_sparseTable struct {
 num []uint16
 small []uint32
 grown map[uint32][]uint32
}
var hcBrotliz3_sparsePool sync.Pool

func (h *hcBrotliz3_hasher) row(key uint32) []uint32 {
 if h.sparse == nil {return h.buckets[key<<h.blockBits:(key+1)<<h.blockBits]}
 if row:=h.sparse.grown[key];row!=nil {return row}
 return h.sparse.small[key*4:key*4+4]
}

func (h *hcBrotliz3_hasher) setSlot(key,index,value uint32,row []uint32) {
 if index >= uint32(len(row)) {
  n:=min(h.blockSize,max(index+1,uint32(len(row))*2))
  next:=make([]uint32,n)
  copy(next,row)
  if h.sparse.grown==nil {h.sparse.grown=make(map[uint32][]uint32)}
  h.sparse.grown[key]=next
  row=next
 }
 row[index]=value
}

func (h *hcBrotliz3_hasher) release() {
 if h.sparse!=nil {h.sparse.grown=nil;hcBrotliz3_sparsePool.Put(h.sparse);h.sparse,h.num=nil,nil}''')
repl('''off := uint32(h.num[key])&h.blockMask + key<<h.blockBits
	h.num[key]++
	h.buckets[off] = uint32(ix)''','''index:=uint32(h.num[key])&h.blockMask
 if h.sparse!=nil {
  h.setSlot(key,index,uint32(ix),h.row(key))
 } else {
  h.buckets[index+key<<h.blockBits]=uint32(ix)
 }
 h.num[key]++''')
repl('bucket := h.buckets[key<<h.blockBits : (key+1)<<h.blockBits]','bucket := h.row(key)')
repl('bucket[uint32(h.num[key])&h.blockMask] = uint32(cur)','h.setSlot(key,uint32(h.num[key])&h.blockMask,uint32(cur),bucket)')
Path(sys.argv[2]).write_text(s)
