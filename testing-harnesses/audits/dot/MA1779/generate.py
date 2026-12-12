from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a=s.index('func (s *Store) casEnsureShardDirs(')
b=s.index('// casRemoveDirs ',a)
orig=s[a:b]
x=orig.replace('casEnsureShardDirs(', 'ma1779EnsureShardDirs(',1)
def sub(old,new):
 global x
 assert x.count(old)==1, old
 x=x.replace(old,new)
sub('chunks := filepath.Join(s.root, "chunks")', '''if !pubAblate.noDirCache {
  ready := true
  for _, f := range files {
   a,b := f.sum[0],f.sum[1]
   if !s.aaReady(a)||!s.bbReady(a,b){ready=false;break}
  }
  if ready{return nil,nil}
 }
 chunks := s.chunksDir
 if chunks==""{chunks=filepath.Join(s.root,"chunks")}''')
sub('aaDir := func(a byte) string { return filepath.Join(chunks, fmt.Sprintf("%02x", a)) }\n\tbbDir := func(a, b byte) string { return filepath.Join(aaDir(a), fmt.Sprintf("%02x", b)) }', '''const abc="0123456789abcdef"
 aaDir := func(a byte) string {
  return chunks+string([]byte{filepath.Separator,abc[a>>4],abc[a&15]})
 }
 bbDir := func(a, b byte) string {
  return chunks+string([]byte{filepath.Separator,abc[a>>4],abc[a&15],filepath.Separator,abc[b>>4],abc[b&15]})
 }''')
sub('var needAA []byte\n\tvar needBB [][2]byte\n\tseenAA := map[byte]bool{}\n\tseenBB := map[[2]byte]bool{}', '''var needAA,needBB [][2]byte
 var aaBuf,bbBuf [32][2]byte
 needAA,needBB=aaBuf[:0],bbBuf[:0]
 var seenAA [256]bool
 seenBB:=map[[2]byte]struct{}{}''')
sub('needAA = append(needAA, a)','needAA = append(needAA, [2]byte{a,0})')
sub('if !seenBB[k] {\n\t\t\tseenBB[k] = true','if _,ok:=seenBB[k];!ok {\n\t\t\tseenBB[k] = struct{}{}')
sub('ensure := func(keys [][]byte, ready func([]byte) bool, path func([]byte) string, parent func([]byte) string, markReady func([]byte, bool)) error {', '''ensure := func(keys [][2]byte, width byte, ready func([2]byte) bool, path func([2]byte) string, parent func([2]byte) string, markReady func([2]byte, bool)) error {
  claimKey:=func(k [2]byte)(key [32]byte){
   key[0],key[1],key[2]=width,k[0],k[1]
   return
  }''')
sub('var key [32]byte\n\t\t\t\tcopy(key[1:], k)\n\t\t\t\tkey[0] = byte(len(k))\n\t\t\t\tc, ok := s.dirClaims.tryClaim(key)','c, ok := s.dirClaims.tryClaim(claimKey(k))')
sub('var key [32]byte\n\t\t\t\tcopy(key[1:], keys[i])\n\t\t\t\tkey[0] = byte(len(keys[i]))\n\t\t\t\ts.dirClaims.release(key, mineClaims[j])','s.dirClaims.release(claimKey(keys[i]), mineClaims[j])')
sub('\t\t\tvar madeKeys []int\n','')
sub('\t\t\t\tmadeKeys = append(madeKeys, i)\n','')
aa=x.index('\taaKeys :='); bb=x.index('\tfor retried',aa)
x=x[:aa]+x[bb:]
x=x.replace('ensure(aaKeys,','ensure(needAA,1,').replace('ensure(bbKeys,','ensure(needBB,2,').replace('func(k []byte','func(k [2]byte')
sub('s.shardAA[a].Store(false)','s.shardAA[a[0]].Store(false)')
p.write_text(s[:b]+x+s[b:])
