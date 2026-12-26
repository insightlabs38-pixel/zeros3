from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func hcLz4z3_replayFrame(');b=s.index('\n}',a)+2;old=s[a:b]
f=old
f=f.replace('var content []byte\n\tvar lr hcLz4z3_linkRun','''var content []byte
 var frameBytes int64
 checksum:=hcLz4z3_newXXH32(0)
 var lr hcLz4z3_linkRun''')
assert f.count('int64(len(content))+int64(n)')==1
f=f.replace('int64(len(content))+int64(n)','frameBytes+int64(n)')
needle='''start := len(content)
		content = append(content, p...)
		lr.ends = append(lr.ends, len(content))'''
new='''start := len(content)
        frameBytes+=int64(n)
        if d.indep {
         if d.ccks {checksum.add(p)}
        } else {
         content = append(content, p...)
         lr.ends = append(lr.ends, len(content))
        }'''
assert f.count(needle)==1;f=f.replace(needle,new)
needle='c = hcLz4z3XXH32(content, 0)';assert f.count(needle)==1
f=f.replace(needle,'if d.indep {c=checksum.sum32()} else {c=hcLz4z3XXH32(content,0)}')
s=s[:a]+f+s[b:]
# Add streaming state beside existing fixed algorithm.
a=s.index('func hcLz4z3XXH32(');b=s.index('\n}',a)+2
helper='''

// Incremental xxHash32 preserves the same four-lane state, total byte count
// and incomplete 16-byte suffix as the original one-shot implementation.
type hcLz4z3_xxh32State struct {
 seed,v1,v2,v3,v4 uint32
 total uint64
 tail [16]byte
 used int
}
func hcLz4z3_newXXH32(seed uint32) hcLz4z3_xxh32State {
 return hcLz4z3_xxh32State{seed:seed,v1:seed+hcLz4z3_p32a+hcLz4z3_p32b,v2:seed+hcLz4z3_p32b,v3:seed,v4:seed-hcLz4z3_p32a}
}
func (x *hcLz4z3_xxh32State) block(b []byte) {
 x.v1=bits.RotateLeft32(x.v1+binary.LittleEndian.Uint32(b)*hcLz4z3_p32b,13)*hcLz4z3_p32a
 x.v2=bits.RotateLeft32(x.v2+binary.LittleEndian.Uint32(b[4:])*hcLz4z3_p32b,13)*hcLz4z3_p32a
 x.v3=bits.RotateLeft32(x.v3+binary.LittleEndian.Uint32(b[8:])*hcLz4z3_p32b,13)*hcLz4z3_p32a
 x.v4=bits.RotateLeft32(x.v4+binary.LittleEndian.Uint32(b[12:])*hcLz4z3_p32b,13)*hcLz4z3_p32a
}
func (x *hcLz4z3_xxh32State) add(b []byte) {
 x.total+=uint64(len(b))
 if x.used>0 {
  n:=copy(x.tail[x.used:],b);x.used+=n;b=b[n:]
  if x.used<16 {return}
  x.block(x.tail[:]);x.used=0
 }
 for len(b)>=16 {x.block(b[:16]);b=b[16:]}
 x.used=copy(x.tail[:],b)
}
func (x *hcLz4z3_xxh32State) sum32() uint32 {
 var h uint32
 if x.total>=16 {h=bits.RotateLeft32(x.v1,1)+bits.RotateLeft32(x.v2,7)+bits.RotateLeft32(x.v3,12)+bits.RotateLeft32(x.v4,18)}else{h=x.seed+hcLz4z3_p32e}
 h+=uint32(x.total)
 b:=x.tail[:x.used]
 for ;len(b)>=4;b=b[4:] {h=bits.RotateLeft32(h+binary.LittleEndian.Uint32(b)*hcLz4z3_p32c,17)*hcLz4z3_p32d}
 for _,c:=range b {h=bits.RotateLeft32(h+uint32(c)*hcLz4z3_p32e,11)*hcLz4z3_p32a}
 h^=h>>15;h*=hcLz4z3_p32b;h^=h>>13;h*=hcLz4z3_p32c;h^=h>>16
 return h
}
'''
s=s[:b]+helper+s[b:]
Path(sys.argv[2]).write_text(s)
original=Path(sys.argv[1]).read_text();a=original.index('func hcLz4z3ReplayFrames(');b=original.index('\n}',a)+2
oracle=original[a:b].replace('func hcLz4z3ReplayFrames(', 'func stockLZ4ReplayFrames1881(').replace('hcLz4z3_replayFrame(', 'stockLZ4ReplayFrame1881(')+'\n'+old.replace('func hcLz4z3_replayFrame(', 'func stockLZ4ReplayFrame1881(')
Path(sys.argv[3]).write_text('package main\nimport ("io";"encoding/binary")\n'+oracle)
