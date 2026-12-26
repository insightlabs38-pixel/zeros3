import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2])
a=s.index('func repSNencodeCPPHash(');z=s.index('// Port source: zeros3-z3/snappyz3/snappy.go',a)
old=s[a:z]
new=old.replace('func repSNencodeCPPHash(src []byte, top uint, hf func(u, mask uint32) uint32) []byte {','func tokenCPP1894(src []byte, top uint, hf func(u, mask uint32) uint32, emit func(repSNCmd)) {')
new=new.replace('\n\tdst := make([]byte, binary.MaxVarintLen32+n+n/6+64)\n\td := binary.PutUvarint(dst, uint64(n))','')
new=new.replace('return dst[:d]','return').replace('d += repSNemitLiteral(dst[d:], src)','tokenLiteral1894(emit,len(src))').replace('d += repSNemitLiteral(dst[d:], src[nextEmit:ip+i])','tokenLiteral1894(emit,ip+i-nextEmit)').replace('d += repSNemitLiteral(dst[d:], src[nextEmit:ip])','tokenLiteral1894(emit,ip-nextEmit)').replace('d += repSNemitCopy(dst[d:], base-cand, l)','tokenCopy1894(emit,base-cand,l)').replace('d += repSNemitLiteral(dst[d:], src[ip:])','tokenLiteral1894(emit,len(src)-ip)')
assert new.count('tokenLiteral1894(')==4 and new.count('tokenCopy1894(')==1 and 'dst' not in new
(d/'stock_oracle_test.go').write_text('package main\n'+new+'''
func tokenLiteral1894(emit func(repSNCmd),n int){emit(repSNCmd{Kind:repSNLiteral,Form:repSNminForm(uint32(n)),Len:uint32(n)})}
func tokenCopy1894(emit func(repSNCmd),offset,n int){
 for n>=68{emit(repSNCmd{Kind:repSNCopy2,Len:64,Off:uint32(offset)});n-=64}
 if n>64{emit(repSNCmd{Kind:repSNCopy2,Len:60,Off:uint32(offset)});n-=60}
 kind:=repSNCopy1;if n>=12||offset>=2048{kind=repSNCopy2}
 emit(repSNCmd{Kind:kind,Len:uint32(n),Off:uint32(offset)})
}
''')
