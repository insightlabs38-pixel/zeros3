from pathlib import Path
import sys,subprocess
base=Path(sys.argv[1]).read_text();code=Path('studies/5243/native.inc').read_text();old='func runRecords(args []string) {'
new=old+'\n if len(args)>0&&(args[0]=="prove-value-range"||args[0]=="verify-value-range"){runRecordValueProof(args[1:],args[0]=="verify-value-range");return}\n'
assert base.count(old)==1
usage='  get ID KEY [-gen N]               the value, as it is, on standard output\n';assert base.count(usage)==1
s=base.replace(old,new).replace(usage,usage+'  prove-value-range ID KEY -offset N -length N    offline raw selected value proof (may reveal adjacent bytes)\n  verify-value-range FILE KEY -root-sha HEX -offset N -length N [-receipt]   verify selected bytes locally\n')+'\n'+code
Path(sys.argv[2]).write_text(s);r=subprocess.run(['diff','-u','--label','a/zeros3.go',sys.argv[1],'--label','b/zeros3.go',sys.argv[2]],capture_output=True);assert r.returncode==1;Path('studies/5243/native.patch').write_bytes(r.stdout)
