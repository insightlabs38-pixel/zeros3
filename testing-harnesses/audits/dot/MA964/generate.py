from pathlib import Path
p=Path(__file__).resolve().parent
old=(p.parent/'ma954/generate.py').read_text()
assert "p=Path(__file__).resolve().parent" in old
exec(old.replace("ma954","ma964"))
q=(p.parent/'ma954/src/ma954_test.go').read_text().replace('MA954','MA964').replace('ma954','ma964')
a='''	var result bytes.Buffer'''
b=''' inflate:=func(in []byte)[]byte{
  g,e:=gzip.NewReader(bytes.NewReader(in));mustOK(t,e);defer g.Close()
  b,e:=io.ReadAll(io.LimitReader(g,int64(big)));mustOK(t,e)
  if len(b)<big {t.Fatal("short source tar",len(b),big)}
  return b
 }
 one=inflate(one);two=inflate(two)
 var result bytes.Buffer'''
assert q.count(a)==1
q=q.replace(a,b).replace('for _, target := range []int{64 << 10, 8 << 20} {\n\t\tt.Run(fmt.Sprint(target)', 'for _, blockLog := range []uint8{0,12} {\n target:=8<<20\n t.Run(fmt.Sprint(blockLog)')
assert 'for _, blockLog' in q
q=q.replace('opt.PackSmall = true','opt.PackSmall = true\n opt.BlockLog=blockLog')
a='''		for _, piece := range pin.Pieces {
				if _, ok := l.s.packLookup(piece.SHA); !ok {
					t.Fatal("canonical piece not packed")
				}
			}'''
# Preserve both exact codec paths; verify the actual fixture makes use of its intended mode.
a=a.strip()
assert q.count(a)==1
q=q.replace(a,'''codecs:=map[byte]int{}; blocked:=0
 for _,piece:=range pin.Pieces{
   loc,ok:=l.s.packLookup(piece.SHA)
   if !ok {t.Fatal("canonical piece not packed")}
   codecs[loc.codec]++
   if isBlockedCodec(loc.codec){blocked++}
 }
 if (blockLog!=0)!=(blocked!=0) {t.Fatal("expected exact packed codec mode",blockLog,codecs)}
 t.Logf("MA964 layout=%d codecs=%v blocked=%d",blockLog,codecs,blocked)''')
a='MA964 target=%d lane=%s';assert q.count(a)==1
q=q.replace(a,'MA964 layout=%d target=%d lane=%s').replace('packedCalls=%d", target, lane.name','packedCalls=%d", blockLog, target, lane.name')
(p/'src/ma964_test.go').write_text(q)
