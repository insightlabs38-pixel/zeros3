package main
import("bytes";"crypto/sha256";"encoding/binary";"maps";"math/rand/v2";"os";"testing")

func TestMA1018ReachableSeeds(t *testing.T){
 rng:=rand.New(rand.NewPCG(184,17))
 s:=make([]byte,190<<10)
 for i:=range s{s[i]=byte(rng.Uint32())}
 for _,n:=range []int{17<<10,len(s)-1}{
  src:=s[:n+1]
  target:=make([]byte,n)
  for i:=range target{target[i]=s[i]>>3|s[i+1]<<5}
  cfg:=gf2MatchConfig{alignments:8,stride:4,minimum:8,extendBack:true,relative:true}
  stock,filtered:=gf2IndexSource(src,cfg),gf2IndexForTarget(src,target,cfg)
  if len(src)<128<<10{
   if !maps.Equal(stock,filtered){t.Fatal("small-input fallback changed")}
   continue
  }
  if len(filtered)>=len(stock){t.Fatal("filter path not exercised")}
  for i:=0;i+8<=len(target);i++{key:=binary.LittleEndian.Uint64(target[i:]);if stock[key]!=filtered[key]{t.Fatal("reachable source position changed")}}
 }
}
func TestMA1018ReleasedBitPlanner(t *testing.T) {
	for _, x := range [][2]string{{"jq-1.7.tar.gz", "jq-1.8.1.tar.gz"}, {"release-1.26.3.tar.gz", "release-1.29.4.tar.gz"}} {
		t.Run(x[0], func(t *testing.T) {
			dir := "../../ma849/archives/"
			base, e := os.ReadFile(dir + x[0])
			mustOK(t, e)
			target, e := os.ReadFile(dir + x[1])
			mustOK(t, e)
			var source []repMember
			for i := 0; i < len(base); i += 32 << 10 {
				part := base[i:min(i+(32<<10), len(base))]
				source = append(source, repMember{Role: repStored, SHA: sha256.Sum256(part), Size: int64(len(part))})
			}
			cfg := gf2MatchConfig{alignments: 8, stride: 4, minimum: 8, extendBack: true, relative: true}
			n, w, e := ma1018StockPrepare(source, base, target, cfg)
			mustOK(t, e)
			m, p, e := gf2PrepareNativePatch(source, base, target, cfg)
			mustOK(t, e)
			if n != m || !bytes.Equal(w.record, p.record) || len(w.programs) != len(p.programs) {
				t.Fatal("stock bit-patch record changed")
			}
			for i, prog := range p.programs {
				if !bytes.Equal(w.programs[i], prog) {
					t.Fatal("stock frame program changed")
				}
				at := i * bitPatchFrameSize
				b, e := bitPatchApplyFrame(prog, min(bitPatchFrameSize, len(target)-at), len(base), func(a, n int) ([]byte, error) { return base[a : a+n], nil })
				mustOK(t, e)
				if !bytes.Equal(b, target[at:at+len(b)]) {
					t.Fatal("held-out release did not restore")
				}
			}
		})
	}
}
