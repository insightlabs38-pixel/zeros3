from pathlib import Path
import sys,subprocess
base=Path(sys.argv[1]).read_text();code=Path('studies/5248/native.inc').read_text();old='func runTree(args []string) {';new=old+'\n if len(args)>0&&args[0]=="neuroglancer-read"{runNeuroglancerRead(args[1:]);return}\n'; assert base.count(old)==1
usage='  check TREE | digest TREE\n';assert base.count(usage)==1;s=base.replace(old,new).replace(usage,usage+'  neuroglancer-read TREE [PATH] [-scale N] [-from X,Y,Z -to X,Y,Z] [-receipt]  offline pinned selected volume\n')+'\n'+code
Path(sys.argv[2]).write_text(s);r=subprocess.run(['diff','-u','--label','a/zeros3.go',sys.argv[1],'--label','b/zeros3.go',sys.argv[2]],capture_output=True);assert r.returncode==1;Path('studies/5248/native.patch').write_bytes(r.stdout)
