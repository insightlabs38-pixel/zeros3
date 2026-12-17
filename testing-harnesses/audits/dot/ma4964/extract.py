from pathlib import Path
import hashlib
import sys
p,q=map(Path,sys.argv[1:])
raw=p.read_bytes()
assert hashlib.sha1(f'blob {len(raw)}\0'.encode()+raw).hexdigest()=="9ad1f5781e42094dc7573beacee8df0a469fac7a"
s=raw.decode()
a=s.index("func registerRemoteDir(")
b=s.index("\n}\n",a)
x=s[a:b]
start=x.index("\tif remoteBodyCount.Load() == 0 {")
x=x[start:]
assert x.count("remoteBodies.Range(")==1
x=x.replace("remoteBodies.Range(","bodies.Range(")
assert x.count("unregisterRemoteBody(p)")==1
# Inject into both arms only for isolated counting and final result collection.
x=x.replace("p := k.(string); strings.HasPrefix(p, prefix)", "p := k.(string); seen(p) && strings.HasPrefix(p, prefix)")
x=x.replace("unregisterRemoteBody(p)","drop(p)")
q.write_text('package main\nimport("sync";"path/filepath";"strings")\n'+
'''func ma4964Stock(dir string, live map[string]bool, bodies *sync.Map, has bool, seen func(string)bool, drop func(string)) {
'''+x.replace("remoteBodyCount.Load() == 0","!has")+'''
}
func ma4964Directory(dir string, live map[string]bool, roster map[string][]string, seen func(string)bool, drop func(string)){
  prefix:=dir+string(filepath.Separator)
  for _,p:=range roster[dir]{
    if seen(p)&&strings.HasPrefix(p,prefix)&&!live[p]{drop(p)}
  }
}
''')
