from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text();core=Path('studies/5266/reader.go').read_text().split('type niSource interface',1)[1];core='type niSource interface'+core
a=core.index('type niDisk string');b=core.index('func niErr',a);core=core[:a]+core[b:]
old='func runTree(args []string) {';assert base.count(old)==1;base=base.replace(old,old+'\n if len(args)>0&&args[0]=="nifti-read"{runNiftiRead(args[1:]);return}\n')
usage='  check TREE | digest TREE\n';assert base.count(usage)==1;base=base.replace(usage,usage+'  nifti-read TREE PATH [-from a,b,... -to a,b,...] [-scaled-f64] [-receipt]  offline pinned numeric voxel selection\n')
Path('studies/5267/native.inc').write_text(core+'\n'+Path('studies/5267/native-glue.inc').read_text());Path(sys.argv[2]).write_text(base+'\n'+Path('studies/5267/native.inc').read_text())
