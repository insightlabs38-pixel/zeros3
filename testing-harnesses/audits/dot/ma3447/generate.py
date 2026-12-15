from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3442/generate.py'),str(a),str(b)],check=True)
s=b.read_text();i=s.index('func ma3442CopySparseTail(');j=s.index('// txnRedo runs',i)
v=s[i:j]
x='end:=off+n\n    tmp,e:=os.CreateTemp'
assert v.count(x)==1
v=v.replace(x,'''end:=off+n
    planned:=ma3447Bounded.Load()
    var extents [64][2]int64
    used:=0
    if planned{
       if n<4<<20{return false,nil}
       var dense int64
       for at:=off;at<end;{
          first,e:=ext.Seek(at,seekData)
          if ma3442NoSeek.Load(){e=syscall.EINVAL}
          if errors.Is(e,syscall.ENXIO){break}
          if e!=nil{return false,nil}
          if first>=end{break}
          last,e:=ext.Seek(first,seekHole)
          last=min(end,last)
          if e!=nil||first<at||last<=first||used==len(extents){return false,nil}
          extents[used]=[2]int64{first,last}
          dense+=last-first
          if dense>n/2{return false,nil}
          used++;at=last
       }
    }
    tmp,e:=os.CreateTemp''')
x='    for at:=off;at<end;{\n        first,e:=ext.Seek(at,seekData)'
assert v.count(x)==1
v=v.replace(x,'''    copyExtent:=func(first,next int64)error{
        if _,e:=tmp.Seek(first-off,io.SeekStart);e!=nil{return e}
        _,e:=io.CopyN(tmp,io.NewSectionReader(src,first,next-first),next-first)
        return e
    }
    if planned{
        for _,span:=range extents[:used]{
            if e=copyExtent(span[0],span[1]);e!=nil{return true,e}
        }
    }else{
    for at:=off;at<end;{
        first,e:=ext.Seek(at,seekData)''')
x='''        if _,e=tmp.Seek(first-off,io.SeekStart);e!=nil{return true,e}
        if _,e=io.CopyN(tmp,io.NewSectionReader(src,first,next-first),next-first);e!=nil{return true,e}
        at=next
    }'''
assert v.count(x)==1
v=v.replace(x,'''        if e=copyExtent(first,next);e!=nil{return true,e}
        at=next
    }
    }''')
b.write_text(s[:i]+'var ma3447Bounded atomic.Bool\n\n'+v+s[j:])
