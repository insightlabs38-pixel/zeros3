from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func scanSegmentFile(')
j=s.index('// recoverSegments',i)
v=s[i:j]
left='if info, entries, perr := verifyPackFile(path); perr == nil {'
right='\tvar hdr [packHeaderSize]byte'
assert v.count(left)==1 and v.count(right)==1
v=v.replace(left,'''trySeal:=true
    if ma3425CheckFooter.Load() && remoteBodyAt(path)==nil {
        if sc.size<packHeaderSize+packFooterSize {
            trySeal=false
        }else{
            var magic [4]byte
            if _,err:=f.ReadAt(magic[:],sc.size-packFooterSize);err==nil&&string(magic[:])!=packFooterMagic{
                trySeal=false
            }
        }
    }
    if trySeal {
    '''+left)
v=v.replace(right,'    }\n'+right)
b.write_text(s[:i]+'var ma3425CheckFooter atomic.Bool\n\n'+v+s[j:])
