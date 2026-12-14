#!/usr/bin/env python3
import subprocess
import sys
from pathlib import Path
import tempfile

original,template,dest=map(Path,sys.argv[1:4])
with tempfile.TemporaryDirectory(dir=dest.parent) as work:
    temp=Path(work)/"timing.go"
    subprocess.run([sys.executable,"ma3165/generate.py",str(original),"ma3165/native_test.go.in",str(temp)],check=True)
    s=temp.read_text()
a=s.index("func TestMA3165GroupedTiming(")
b=s.index("\n\trs,e:=remoteStoreFor",a)
v=s[a:b].replace("TestMA3165GroupedTiming(","TestMA3168GuardedGroupedTiming(",1)
assert v.count("var delay atomic.Int64")==1
v=v.replace("var delay atomic.Int64","var pattern, sent atomic.Int64",1)
v=v.replace('g1CDCSpecific(t, "cdcbaseline")','''g1CDCSpecific(t, "cdcbaseline")
	oldAdaptive := remoteAdaptive
	remoteAdaptive = false
	t.Cleanup(func(){ remoteAdaptive=oldAdaptive })''',1)
old="if ms:=delay.Load();r.Method==http.MethodGet&&ms>0 {"
new="if r.Method==http.MethodGet {\n ms:=ma3168Delay(pattern.Load(),sent.Add(1))"
assert v.count(old)==1
v=v.replace(old,new,1)
out=template.read_text()
assert out.count("/* REAL SIGNED FIXTURE */")==1
dest.write_text(out.replace("/* REAL SIGNED FIXTURE */",v+"\n"))
