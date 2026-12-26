from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func gf2IndexSource(');b=s.index('\nfunc gf2IndexSourceRange(',a)
old=s[a:b]
new=old.replace('index := make(gf2Index, slots)','index := make(gf2Index, gf2IndexHint(base,cfg,slots))')
new+='''

// gf2IndexHint estimates distinct seed identities before allocating a large
// map. Selection is deterministic by key (not position), so repeated words
// make the same contribution anywhere in the source. It is only a capacity
// hint; full exact endpoint construction is unchanged.
func gf2IndexHint(base []byte,cfg gf2MatchConfig,slots int) int {
 if slots < 1<<20 { return slots }
 const buckets = 1<<16
 const sample = 128
 var seen [buckets/64]uint64
 for start:=0;start+8<len(base);start+=cfg.stride {
  for shift:=0;shift<cfg.alignments;shift++ {
   h:=gf2Word(base,start*8+shift)
   h^=h>>30;h*=0xbf58476d1ce4e5b9;h^=h>>27;h*=0x94d049bb133111eb;h^=h>>31
   if h&(sample-1)!=0 {continue}
   at:=(h>>7)&(buckets-1)
   seen[at>>6]|=1<<(at&63)
  }
 }
 marked:=0
 for _,v:=range seen {marked+=bits.OnesCount64(v)}
 if marked==buckets {return slots}
 estimate:= -buckets*math.Log1p(-float64(marked)/buckets)*sample
 // Only substantial repetition earns a smaller hint; retain margin for
 // the sampled estimate and let the normal map grow for any miss.
 if estimate <=float64(slots)/4 {
  return min(slots,max(4096,int(math.Ceil(estimate*1.25))))
 }
 return slots
}
'''
Path(sys.argv[2]).write_text(s[:a]+new+s[b:])
Path(sys.argv[3]).write_text('package main\n'+old.replace('func gf2IndexSource(', 'func stockGF2IndexSource1866('))
