from pathlib import Path
import sys,subprocess
base,dst,tmp=map(Path,sys.argv[1:])
s=base.read_text()
subprocess.run([sys.executable,"ma2573/generate.py",str(base),str(tmp)],check=True)
extra=tmp.read_text().split("type coverWorkspace struct",1)[1]
tag="func coverPackDict("
i=s.index(tag);j=s.index("\n}\n",i)+3
extra=extra.replace("if hbits == 20 && n <= 1<<20 {","if scratch != nil && hbits == 20 && n <= 1<<20 {",1).replace("if reuseJoined && n <= 1<<20 {","if scratch != nil && reuseJoined && n <= 1<<20 {",1)
wrapper="func coverPackDict(recs [][]byte, budget int) []byte {\n  return coverPackDictOwned(recs, budget, nil, false)\n}\n"
s=s[:i]+wrapper+"\ntype coverWorkspace struct"+extra+"\n"+s[j:]
tag="type packCompressor struct {"
assert s.count(tag)==1
s=s.replace(tag,tag+"\n\tpresetWork *coverWorkspace // optional, owned by the serial pack-build scope")
tag="\tdata := coverPackDict(sample(train, smallContextSample), smallContextBytes)"
assert s.count(tag)==1
s=s.replace(tag,'''	samples := sample(train, smallContextSample)
	var data []byte
	if comp.presetWork != nil {
		data = coverPackDictOwned(samples, smallContextBytes, comp.presetWork, true)
	} else {
		data = coverPackDict(samples, smallContextBytes)
	}''')
dst.write_text(s)
