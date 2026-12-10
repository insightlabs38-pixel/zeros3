from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func gf2IndexSourceRange(');b=s.index('func gf2MatchLength',a);r=s[a:b]
c=s.index('func gf2PrepareNativePatch(');d=s.index('func bitPatchApplyFrame',c)
old=r.replace('func gf2IndexSourceRange','func ma1013StockRange')
prepare=s[c:d].replace('func gf2PrepareNativePatch','func ma1013StockPrepare').replace('index := gf2IndexSource(base, cfg)','index := ma1013StockIndex(base,cfg)')
oracle='''package main
import ("crypto/sha256";"encoding/binary";"slices")
func ma1013StockIndex(base []byte,cfg gf2MatchConfig)gf2Index{
 idx:=make(gf2Index,len(base)*cfg.alignments/cfg.stride)
 ma1013StockRange(idx,base,0,len(base),cfg)
 return idx
}
'''+old+prepare
(p/'source'/'ma1013_oracle_test.go').write_text(oracle)
o='''	for start := lo; start+8 < hi; start += cfg.stride {
		for shift := 0; shift < cfg.alignments; shift++ {
			bit := start*8 + shift
			key := gf2Word(base, bit)'''
n='''	for start := lo; start+8 < hi; start += cfg.stride {
        // The common case asks for several aligned views of the same nine
        // source bytes. Load that group once, retaining the exact seeds.
        batched := cfg.alignments > 0 && cfg.alignments <= 8
        var word, after uint64
        if batched {
         word=binary.LittleEndian.Uint64(base[start:])
         if cfg.alignments > 1 { after=uint64(base[start+8]) }
        }
		for shift := 0; shift < cfg.alignments; shift++ {
			bit := start*8 + shift
            key:=word
            if !batched{key=gf2Word(base,bit)}else if shift!=0{key=word>>uint(shift)|after<<uint(64-shift)}'''
assert r.count(o)==1
(p/'source'/'zeros3.go').write_text(s[:a]+r.replace(o,n)+s[b:])
