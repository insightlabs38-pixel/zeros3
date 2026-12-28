from pathlib import Path
import sys,hashlib,subprocess
base=Path(sys.argv[1]).read_text()
s=base
a='type packBuilder struct {\n'
assert s.count(a)==1
s=s.replace(a,a+'\tproofHash2739 hash.Hash\n')
a='''func (s *Store) newPackBuilderAs(t tier, comp *packCompressor, capacity int, rooted bool) (*packBuilder, error) {
'''
b=a+'''\tif noWriteStage2739 && !rooted {
\t\tb:=&packBuilder{proofHash2739:sha256.New(),comp:comp,entries:make([]packEntry,0,capacity),off:packHeaderSize,v2:s.packFormatV2()}
\t\tvar hdr [packHeaderSize]byte
\t\tputPackHeaderV(hdr[:],b.v2)
\t\tb.proofHash2739.Write(hdr[:])
\t\treturn b,nil
\t}
'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\tb.w.Write(rec[:rh])
\tif b.tag {'''
b='''\tif b.proofHash2739 != nil {
\t\tb.proofHash2739.Write(rec[:rh])
\t\tb.proofHash2739.Write(payload)
\t\tb.entries=append(b.entries,e)
\t\tb.off=e.off+uint64(e.stored)
\t\tb.logical+=int64(logical)
\t\treturn
\t}
'''+a
assert s.count(a)==1;s=s.replace(a,b)
a='''\tb.w.Write(index)
\tif err := b.w.Flush(); err != nil {'''
b='''\tif b.proofHash2739!=nil {
\t\tb.proofHash2739.Write(index)
\t\tb.proofHash2739.Sum(b.sum[:0])
\t\tb.done=true
\t\treturn "",b.entries,nil
\t}
'''+a
assert s.count(a)==1;s=s.replace(a,b)
a='''\tb.done = true
\tb.w.close()
\tb.f.Close()
\tos.Remove(b.path)'''
b='''\tb.done = true
\tif b.proofHash2739!=nil{return}
\tb.w.close()
\tb.f.Close()
\tos.Remove(b.path)'''
assert s.count(a)==1;s=s.replace(a,b)
a='if err == nil && comp != nil && t != tierCold && arrivedCoded(entries) {'
assert s.count(a)==1;s=s.replace(a,'if err == nil && path != "" && comp != nil && t != tierCold && arrivedCoded(entries) {')
out=Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True);p=out/'zeros3.go';p.write_text(s)
subprocess.run(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w',str(p)],check=True)
