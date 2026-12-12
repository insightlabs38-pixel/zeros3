package main
import ("slices";"testing")
func TestMA2061WindowScoreAgainstStock(t *testing.T) {
 
 var x uint64=0xf1234
 next:=func(n uint64)int{x=x*2862933555777941757+3037000493;return int((x>>18)%n)}
 src:=[][]byte{make([]byte,1<<20),make([]byte,3<<19),make([]byte,(1<<22)+333)}
 idx:=&xdDictIndex{srcs:src}
 for cases:=range 240 {
  idx.pos=map[uint64][]uint32{}
  need:=make([]uint64,cases%79)
  for i:=range need {
   g:=uint64(i);need[i]=g
   for range next(60){
    base:=next(3)
    off:=next(uint64(len(src[base])))
    if cases%3==0{off%=65536}
    idx.pos[g]=append(idx.pos[g],uint32(base)<<28|uint32(off))
   }
   slices.Sort(idx.pos[g])
  }
  want:=idx.ma2061ReferenceWindow(need)
  got:=idx.window(need)
  if !slices.Equal(want,got){t.Fatal(cases,want,got)}
 }
}
func (x *xdDictIndex) ma2061ReferenceWindow(need []uint64) []xdDictSeg {
	const block = 1 << 10
	by := x.blocks(need, block)
	score := make(map[xdBlockKey]int, len(by))
	for k, l := range by {
		score[k] = len(l)
	}
	nb := int64(xdDictMax / block)
	best, bk := 0, xdBlockKey{}
	for k := range score {
		for _, s := range []int64{k.blk, k.blk - nb + 1} {
			if s < 0 {
				continue
			}
			sum := 0
			for j := s; j < s+nb; j++ {
				sum += score[xdBlockKey{k.base, j}]
			}
			c := xdBlockKey{k.base, s}
			if sum > best || sum == best && sum > 0 && (c.base < bk.base || c.base == bk.base && c.blk < bk.blk) {
				best, bk = sum, c
			}
		}
	}
	if best == 0 {
		return nil
	}
	off := bk.blk * block
	if n := min(int64(xdDictMax), int64(len(x.srcs[bk.base]))-off); n > 0 {
		return []xdDictSeg{{bk.base, off, n}}
	}
	return nil
}

