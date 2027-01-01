from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text();core=Path('studies/5270/cifti.go').read_text().split('type cDoc struct',1)[1];core='type cDoc struct'+core
sel=Path('studies/5274/projection.go').read_text().split('type cSelector struct',1)[1];sel='type cSelector struct'+sel;sel=sel[:sel.index('func cProject(')].replace('cSelector','CiftiSelector')
old='func runTree(args []string) {';assert base.count(old)==1;base=base.replace(old,old+'\n if len(args)>0&&args[0]=="cifti-read"{runCiftiRead(args[1:]);return}\n')
usage='  nifti-read TREE PATH [-from a,b,... -to a,b,...] [-scaled-f64] [-receipt]  offline pinned numeric voxel selection\n';assert base.count(usage)==1;base=base.replace(usage,usage+'  cifti-read TREE PATH [-selectors JSON] [-scaled-f64] [-inspect] [-receipt]  pinned semantic matrix projection\n')
append=core+'\n'+sel+'\n'+Path('studies/5280/native-glue.inc').read_text();Path('studies/5280/native.inc').write_text(append);Path(sys.argv[2]).write_text(base+'\n'+append)
