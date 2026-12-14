from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).parent.parent/"ma3282/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
s=s.replace("var ma3282DeferredDoor atomic.Bool\n\n","")
s=s.replace("ma3282ObserveSpan","observeSpanDoor")
s=s.replace("deferDoor := ma3282DeferredDoor.Load() && m.admit &&","deferDoor := m.admit &&")
i=s.index("deferDoor := m.admit &&",s.index("func (m *manifestReader) span("))
j=s.index("return nil, false // cached",i)
s=s[:i]+"""if _,hit:=m.cc.get(&sum);hit{return nil,false}
    deferDoor:=m.admit && hi-lo<=remoteHedgeMax && remoteBodyCount.Load()>0 &&
        remoteBodyAt(m.pr.st.packs[loc.pack].path)!=nil
    if m.admit && m.cc.observeSpanDoor(&sum,!deferDoor){
        """+s[j:]
assert "ma3282" not in s
b.write_text(s)
