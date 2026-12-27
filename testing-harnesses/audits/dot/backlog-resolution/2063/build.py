from pathlib import Path
p=Path(__file__).parent
base=Path('/tmp/zs-base215/zeros3.go').read_text()
ref=Path('/tmp/zs-resume/studies/2055/regression_test.go').read_text()
a=ref.index('func (s *Store) remoteRawCarryReference2055')
helper=ref[a:].replace('remoteRawCarryReference2055','remoteRawCarryRead')
helper=helper.replace('if len(batch) < 2 {','if len(batch) < 2 || len(batch) >= 2*stageWindowRecords || s.bundles!=nil {')
helper=helper.replace('src == nil || s.chunkRetired(c.sum)', 'src == nil || s.chunkRetired(c.sum) || s.pub.inFlight(c.sum)!=nil')
helper=helper.replace('hi-lo > maxRange {','hi-lo > maxRange || src.side.Offset<0 || src.side.Offset>src.side.ObjectSize || hi>src.side.ObjectSize-src.side.Offset {')
anchor='func (s *Store) carryLivePacksOnce('
assert base.count(anchor)==1
s=base.replace(anchor,'''// remoteRawCarryRead is confined to the exclusive, sequential raw stage.
// It returns verified record bytes borrowed only until the next call; the
// raw pack writer copies them synchronously. All uncertain paths fall back
// to the original read, and staged replacement proof is unchanged.
'''+helper+'\n'+anchor)
old='''} else {
				path, entries, err = s.stagePackWithin(pl.t, batch, read, abort, comp, stageRemaining, enc.checkpoint, &hash)
			}'''
assert s.count(old)==1
new='''} else {
                batchRead:=read
                if enc.sealProof && comp==nil && !enc.verifiedRaw && enc.note==nil && enc.checkpoint==nil && dest==nil && pl.t==tierCold && len(batch)<2*stageWindowRecords {
                    batchRead=s.remoteRawCarryRead(batch,read)
                }
				path, entries, err = s.stagePackWithin(pl.t, batch, batchRead, abort, comp, stageRemaining, enc.checkpoint, &hash)
			}'''
s=s.replace(old,new)
(p/'working.go').write_text(s)
# Shared exact fixture, with separate stock/native test names and no duplicated
# staged reference benchmark. Use actual signed local provider response counts.
src=ref[:a].replace('"errors"','').replace('"io/fs"','').replace('"slices"','').replace('"net/http/httptest"','"net/http/httptest"\n"net/http"\n"sync/atomic"')
src=src.replace('TestBacklogCurrentRemoteRawCarry2055','TestBacklogFullRawCarry2062')
old='server := httptest.NewServer(NewServer(remote, cred, "us-east-1"))'
new='''var measuring atomic.Bool
    var gets,written atomic.Int64
    serverHandler:=NewServer(remote,cred,"us-east-1")
    server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
      if measuring.Load()&&r.Method=="GET" {gets.Add(1);serverHandler.ServeHTTP(&carryCounter2062{ResponseWriter:w,bytes:&written},r);return}
      serverHandler.ServeHTTP(w,r)
    }))'''
assert src.count(old)==1;src=src.replace(old,new)
old='''for _, width := range []int{6144, 49152} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {'''
new='''for _, width := range []int{6144,49152} { for _,geometry:=range []string{"contiguous","spread"}{
        t.Run(fmt.Sprintf("%d/%s",width,geometry),func(t *testing.T){'''
assert src.count(old)==1;src=src.replace(old,new)
begin=src.index('\t\t\tvar expectedID string')
end=src.index('\t\t\ts.maintPruneHistory(0)',begin)
src=src[:begin]+'''            expectedID:=map[string]string{
                "6144/contiguous":"01f17cd9db3622429ddf91abb94139d7f791015d02fc6b1ea3665e629475a6bf",
                "49152/contiguous":"62036d2da07b4edb78a4986b1ca185f704aaba7df8c2e8e8eb7a4cf7df138db5",
                "6144/spread":"PLACEHOLDER6144",
                "49152/spread":"651c42bcda2bb30799680bd79cfce1779af03c38d04f91ec9d1a465c69c076d2",
            }[fmt.Sprintf("%d/%s",width,geometry)]
            keep:=func(i int)bool{if geometry=="spread"{return i%4==0};return i<8}
            reopen()
            for i:=0;i<32;i++{if !keep(i){must(s.DeleteObject("actual",fmt.Sprintf("k%02d",i)))}}
'''+src[end:]
old='''rep, e := repackStore(root, repackOptions{Tier: "cold", TargetBytes: 512 << 10, MaxLivePercent: 100})
			must(e)'''
new='''gets.Store(0);written.Store(0);measuring.Store(true);start:=time.Now()
            rep,e:=repackStore(root,repackOptions{Tier:"cold",TargetBytes:512<<10,MaxLivePercent:100})
            measuring.Store(false)
            t.Logf("actual complete offline repack width=%d geometry=%s GETs=%d provider-bytes=%d wall=%v",width,geometry,gets.Load(),written.Load(),time.Since(start))
            must(e)'''
assert src.count(old)==1;src=src.replace(old,new)
src=src.replace('for i := 0; i < 8; i++ {','for i:=0;i<32;i++ { if !keep(i){continue}')
assert src.endswith('\t}\n}\n')
src=src[:-len('\t}\n}\n')]+ '\t} }\n}\n'
src+='''type carryCounter2062 struct{http.ResponseWriter;bytes *atomic.Int64}
func(w *carryCounter2062)Write(p []byte)(int,error){n,e:=w.ResponseWriter.Write(p);w.bytes.Add(int64(n));return n,e}
func(w *carryCounter2062)Flush(){if f,ok:=w.ResponseWriter.(http.Flusher);ok{f.Flush()}}
'''
# The corrected real reference identifies exact spread ID.
import re
line=next(l for l in Path('/tmp/zs-resume/studies/2055/out/panel.txt').read_text().splitlines() if 'width=6144 geometry=spread pair=0 arm=0' in l)
src=src.replace('PLACEHOLDER6144',re.search(r'replacement=([0-9a-f]{64})',line)[1])
Path('/tmp/zs-resume/studies/2062/regression_test.go').write_text(src)
(p/'regression_test.go').write_text(src.replace('TestBacklogFullRawCarry2062','TestBacklogNativeFullRawCarry2063'))
