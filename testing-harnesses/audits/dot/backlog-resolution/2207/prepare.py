from pathlib import Path
import re,hashlib
d=Path(__file__).parent
g=Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go')
fast=(g/'src/compress/flate/deflatefast.go').read_text()
level=(g/'src/compress/flate/level6.go').read_text()
# Exact pinned upstream portions, with original copyright and BSD license.
gen=fast[fast.index('type fastGen struct'):fast.index('// tableEntry stores')]
helpers=fast[fast.index('// tableEntry stores'):]
body=level[level.index('type fastEncL6 struct'):]
mapping={x:'f27'+x[0].upper()+x[1:]for x in ['fastGen','fastEncL6','tableEntry','tableEntryPrev','tableBits','tableSize','hashLongBytes','baseMatchOffset','baseMatchLength','maxMatchOffset','allocHistory','bufferReset','maxStoreBlockSize','maxMatchLength','hashLen','matchLen','loadLE32','loadLE64','prime3bytes','prime4bytes','prime5bytes','prime6bytes','prime7bytes','prime8bytes','emitLiterals','tokens','token']}
# Fields named tokens must remain tokens, not renamed types. Replace the
# syntactic references explicitly, then apply identifiers to the lifted code.
mapping.pop('tokens');mapping.pop('token')
body=body.replace('dst *tokens','dst *f27Tokens').replace('token(v)','f27Token(v)')
def rename(s):return re.sub(r'\b(?:'+'|'.join(mapping)+r')\b',lambda m:mapping[m.group()],s)
head='''// Derived from Go compress/flate/deflatefast.go and level6.go (Go1.27.0).
// Copyright 2016, 2026 The Go Authors. All rights reserved.
// Use governed by the BSD-style license in LICENSE-go.txt.
// Test-only frozen matcher. No dependency on compress/flate internals.
// Token adapter retains exact actual length/distance decisions but not
// upstream Huffman histograms; the native recipe layer owns bit encoding.
package flate
import("encoding/binary";"math/bits")
const (f27TableBits=15;f27TableSize=1<<f27TableBits;f27HashLongBytes=7;f27BaseMatchOffset=1;f27BaseMatchLength=3;f27MaxMatchOffset=1<<15;f27MaxStoreBlockSize=65535;f27MaxMatchLength=258;f27AllocHistory=f27MaxStoreBlockSize*5;f27BufferReset=(1<<31)-f27AllocHistory-f27MaxStoreBlockSize-1)
type f27Index interface{~int|~int32}
func f27LoadLE32[I f27Index](b []byte,i I)uint32{return binary.LittleEndian.Uint32(b[i:])}
func f27LoadLE64[I f27Index](b []byte,i I)uint64{return binary.LittleEndian.Uint64(b[i:])}
type f27Token uint32
type f27Tokens struct{n uint16;tokens [65536]f27Token;litHist [256]uint16}
func(t *f27Tokens)reset(){t.n=0;clear(t.litHist[:])}
func(t *f27Tokens)AddMatchLong(length int32,offset uint32){
 for length>0 {n:=length;if n>258{if n>258+f27BaseMatchLength{n=258}else{n=258-f27BaseMatchLength}};length-=n;t.tokens[t.n]=f27Token(1<<31|uint32(n)<<16|offset);t.n++}
}
func f27EmitLiterals(t *f27Tokens,b []byte){for _,v:=range b{t.tokens[t.n]=f27Token(v);t.litHist[v]++;t.n++}}
'''
(d/'frozen.go').write_text(head+rename(gen)+rename(helpers)+rename(body))
(d/'LICENSE-go.txt').write_bytes((g/'LICENSE').read_bytes())
(d/'source-sha256.txt').write_text('\n'.join(hashlib.sha256((g/'src/compress/flate'/n).read_bytes()).hexdigest()+'  '+n for n in ('deflatefast.go','level6.go','token.go'))+'\n')
