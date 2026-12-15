from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3405/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
p='var ma3405EarlyNotify atomic.Bool\n\n'
assert s.count(p)==1
s=s.replace(p,'')
old='''    leadEnd,released:=0,0
    if ma3405EarlyNotify.Load(){
        leadEnd=1
        for leadEnd<len(batch)&&batch[leadEnd].lead==nil{leadEnd++}
        released=leadEnd
    }
    signalFollowers:=func(processed int){
        if leadEnd==0{return}'''
new='''    leadEnd:=1
    for leadEnd<len(batch)&&batch[leadEnd].lead==nil{leadEnd++}
    released:=leadEnd
    signalFollowers:=func(processed int){'''
assert s.count(old)==1
s=s.replace(old,new).replace('ma3405NotifyLimit','rootFollowerCompletePrefix')
assert 'ma3405' not in s
b.write_text(s)
