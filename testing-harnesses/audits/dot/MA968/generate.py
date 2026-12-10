from pathlib import Path
p=Path(__file__).resolve().parent
up=p.parent/'ma964'
g=(up/'src/zeros3.go').read_text().replace('ma964','ma968')
# MA964's own generated source already contains the local file instrumentation.
q=(up/'src/ma964_test.go').read_text().replace('MA964','MA968').replace('ma964','ma968')
a='func TestMA968StoredRange(t *testing.T) {'
assert q.count(a)==1
q=q.replace(a,a+'\n useLooseLayout(t,"make compaction determine the actual canonical pack codec")')
a='var stored, deflate []zipSeg'
assert q.count(a)==1
b='''// Pick the same request geometry from the canonical recipe in both layouts.
      candidates:=make([]int64,0,4)
      var canonicalOff int64
      for _,piece:=range pin.Pieces {
        // Only anchors deep enough for the same range in both codecs.
        if canonicalOff>=2<<20&&canonicalOff<6<<20&&piece.Len>=16<<10 {
         loc,ok:=l.s.packLookup(piece.SHA);if !ok {t.Fatal("candidate piece absent")}
         if blockLog==0&&loc.codec==packCodecDeflate||blockLog!=0&&isBlockedCodec(loc.codec){
           candidates=append(candidates,canonicalOff+409)
         }
        }
        canonicalOff+=piece.Len
      }
      if len(candidates)==0 {t.Fatal("no active compressed candidate inside stored entry",codecs)}
      // Report chosen SHA/offset: if they differ across layouts, compare each
      // capped/uncapped arm locally and do not price between the two layouts.
      t.Logf("MA968 chosen-canonical=%d layout=%d",candidates[0],blockLog)
      var stored, deflate []zipSeg'''
q=q.replace(a,b).replace('{"stored-early", stored[0].out + 307, 4096}', '{"stored-compressed-anchor", stored[0].out + candidates[0], 4096}')
assert 'stored-compressed-anchor' in q
q=q.replace('lane.name == "stored-early"', 'lane.name == "stored-compressed-anchor"')
(p/'src'/'zeros3.go').write_text(g)
(p/'src'/'ma968_test.go').write_text(q)
