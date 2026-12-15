from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('type repIXSortedRefSpool struct');j=s.index('func (s *repIXSortedRefSpool) flushRun(',i)
p=s[i:j]
x='return &repIXSortedRefSpool{dir: dir, index: make([]repIXsortRef, 0, capRecords), max: max, limit: limit}, nil'
assert p.count(x)==1
p=p.replace(x,'''if ma3986Mode&1!=0 {capRecords=min(capRecords,repIXspoolMem/48)}
    '''+x)
x='return s.flushRun() // the staged index (any length) becomes the first run'
assert p.count(x)==1
p=p.replace(x,'''if err:=s.flushRun();err!=nil{return err}
    if ma3986Mode&2!=0 && cap(s.index)>repIXsortRunRecords {
      s.index=make([]repIXsortRef,0,min(s.max,repIXsortRunRecords))
    }
    return nil''')
x='''if s.f == nil && s.memBytes()+len(b)+48 > repIXspoolMem {
		if e := s.spill(); e != nil {
			return e
		}
	}'''
assert p.count(x)==1
p=p.replace(x,'''if s.f==nil{
       fit:=s.memBytes()+len(b)+48<=repIXspoolMem
       if ma3986Mode&1!=0{fit=s.ma3986Reserve(len(b))}
       if !fit{if e:=s.spill();e!=nil{return e}}
    }''')
p+='''// Test-gated capacity pricing: bound actual retained capacity with
// the existing conservative index-byte charge before append.
func(s *repIXSortedRefSpool) ma3986Reserve(payload int) bool{
  wantI,wantM:=len(s.index)+1,len(s.mem)+payload
  i,m:=cap(s.index),cap(s.mem)
  if 48*max(i,wantI)+max(m,wantM)>repIXspoolMem{return false}
  if wantI>i{
     next:=min(max(wantI,i+max(1,i/4)),(repIXspoolMem-max(m,wantM))/48)
     v:=make([]repIXsortRef,len(s.index),next)
     copy(v,s.index)
     s.index=v;i=next
  }
  if wantM>m{
     next:=min(max(wantM,m+max(1,m/4)),repIXspoolMem-48*i)
     v:=make([]byte,len(s.mem),next)
     copy(v,s.mem)
     s.mem=v
  }
  return true
}

'''
b.write_text(s[:i]+p+s[j:])
