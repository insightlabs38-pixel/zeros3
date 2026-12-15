from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('// exeRIPForm')
s=s[:lo]+'''// restorePclnClip checks the same complete native window as restorePcln
// but stops decoding the values of rows wholly after the emitted clip.
func (t *exeTables) restorePclnClip(ri int,buf []byte,st exePclnState,writeHi,checkHi int64) error {
    r:=t.regions[ri]
    base:=st.off
    decoded:=func(c []byte,pos int64,key int) {
      v:=exePclnDec(binary.LittleEndian.Uint32(c),st.prev[key])
      binary.LittleEndian.PutUint32(c,v)
      st.note(key,v)
    }
    skip:=func([]byte,int64,int){}
    for st.off<checkHi {
       write:=decoded
       if st.off>=writeHi{write=skip}
       n,err:=st.step(buf,base,r,write)
       if err!=nil{return repCorrupt("executable function table at %d: %v", r.off+st.off,err)}
       if n==0{return nil}
       st.u,st.off=st.u+1,st.off+n
    }
    return nil
}

'''+s[lo:]
lo=s.index('func (t *exeTables) readPcln(')
hi=s.index('// =============================================================================',lo)
p=s[lo:hi]
x='''		if err := t.restorePcln(ri, buf, p, q); err != nil {
			return err
		}'''
assert p.count(x)==1
p=p.replace(x,'''        if ma3812Use && hi-lo<=16<<10 && q-hi>=1024 {
           if ma3812Count{ma3812Hits++}
           if err := t.restorePclnClip(ri,buf,p,hi,q);err!=nil{return err}
        } else if err := t.restorePcln(ri, buf, p, q); err != nil {
           return err
        }''')
b.write_text(s[:lo]+p+s[hi:])
