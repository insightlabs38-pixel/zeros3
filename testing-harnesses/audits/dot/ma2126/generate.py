from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *sealSegRef) index(')
b=s.index('// block returns the decoded',a)
idx=s[a:b]
old='defer f.Close()\n\thdr := make([]byte, sealSegHeaderSize)'
assert idx.count(old)==1
idx=idx.replace(old,'''defer f.Close()
 return s.readIndexFrom(store,f)
}

// readIndexFrom expects the caller to hold mu. It only publishes a
// retained index after the same header/structure validation as index.
func (s *sealSegRef) readIndexFrom(store [16]byte,f *os.File) ([]sealIndexEntry,error) {
 hdr := make([]byte, sealSegHeaderSize)''')
s=s[:a]+idx+s[b:]
a=s.index('func (st *sealState) verifySegments(');b=s.index('// openJournalLog',a)
q=s[a:b]
def x(old,new):
 global q
 assert q.count(old)==1,(old,q.count(old))
 q=q.replace(old,new)
x('todo := make(chan *sealSegRef, len(st.segs))\n\tfor _, s := range st.segs {\n\t\ttodo <- s\n\t}', '''mode:=ma2119Mode.Load()
 maxBytes:=int64(1)
 todo := make(chan *sealSegRef, len(st.segs))
 if mode&8!=0 {
   // Independent verification work can be scheduled largest-first;
   // this does not reorder the store's actual logical segment chain.
   var tiers [21][]*sealSegRef
   for _,s:=range st.segs {
    need:=min(int64(1<<20),max(int64(1),s.meta.Size-32))
    at:=bits.Len64(uint64(need-1))
    tiers[at]=append(tiers[at],s)
   }
   for at:=len(tiers)-1;at>=0;at--{
    for _,s:=range tiers[at]{todo<-s}
   }
 } else {
   for _, s := range st.segs {
    if mode&1!=0 {maxBytes=max(maxBytes,s.meta.Size-32)}
    todo <- s
   }
 }
 capBytes:=int64(1<<20)
 if mode&1!=0 {capBytes=min(capBytes,maxBytes)}''')
x('buf := make([]byte, 1<<20)','var buf []byte\n   if mode&4==0 { buf=make([]byte,capBytes) }')
x('for s := range todo {','''for s := range todo {
    if mode&4!=0 {
      need:=min(int64(1<<20),max(int64(1),s.meta.Size-32))
      if int64(len(buf))<need {
        capacity:=int64(1)<<bits.Len64(uint64(need-1))
        buf=make([]byte,capacity)
      }
    }
    if mode&2!=0 {
      errs[w]=s.verifyAndIndex(st.desc.Store,buf)
      if errs[w]!=nil {return}
      continue
    }''')
x('defer f.Close()\n\tfi, err := f.Stat()', '''defer f.Close()
 return s.verifyOpened(f,buf)
}

func (s *sealSegRef) verifyAndIndex(store [16]byte,buf []byte) error {
 f,err:=os.Open(s.path)
 if err!=nil {return sealDamage("segment %s: %v",filepath.Base(s.path),err)}
 defer f.Close()
 if err=s.verifyOpened(f,buf);err!=nil {return err}
 s.mu.Lock()
 defer s.mu.Unlock()
 s.idx=nil
 _,err=s.readIndexFrom(store,f)
 return err
}

func (s *sealSegRef) verifyOpened(f *os.File,buf []byte) error {
 fi, err := f.Stat()''')
p.write_text(s[:a]+'var ma2119Mode atomic.Int32\n\n'+q+s[b:])
