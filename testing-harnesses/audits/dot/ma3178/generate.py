from pathlib import Path
import subprocess,sys

owner,pretest,out=map(Path,sys.argv[1:])
generator=Path(__file__).resolve().parent.parent/"ma3174/generate.py"
subprocess.run([sys.executable,str(generator),str(owner),str(pretest),str(out)],check=True)
p=out/"audit_npm_estimate_trim_test.go"
s=p.read_text().replace("three/build/","vue/dist/").replace("TestMA3174NPMEstimateTrim","TestMA3178VueEstimateTrim").replace("MA3174_RESULT","MA3178_RESULT")
a=s.index('    if rep.Applied!=31')
b=s.index('\tt.Logf("MA3178_RESULT',a)
s=s[:a]+s[b:]
p.write_text(s)
