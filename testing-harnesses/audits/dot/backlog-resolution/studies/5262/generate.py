from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text()
old='func runTree(args []string) {';assert base.count(old)==1;base=base.replace(old,old+'\n if len(args)>0&&args[0]=="neuroglancer-points"{runNeuroglancerPoints(args[1:]);return}\n')
usage='  neuroglancer-read TREE [PATH] [-scale N] [-from X,Y,Z -to X,Y,Z] [-receipt]  offline pinned selected volume\n';assert base.count(usage)==1;base=base.replace(usage,usage+'  neuroglancer-points TREE [PATH] -points JSON [-receipt]  ordered offline selected points\n')
# Reuse exact native path/size/verified range adapter rather than a second implementation.
a=base.index('func (r *FileTreeReader) NeuroglancerRead(');b=base.index('if opt.MaxQueryInputBytes == 0 {',a)
start=base.index('\n',a)+1;piece=base[start:b]
assert piece.endswith('\t')
piece=piece.replace('return nil, nil, ngErr("database directory")','return srcNG{}, ngErr("database directory")')
helper='func (r *FileTreeReader) ngNativeSource(dir string)(srcNG,error){\n'+piece+'return access,nil\n}\n'
base=base[:start]+'\taccess,e:=r.ngNativeSource(dir);if e!=nil{return nil,nil,e}\n\t'+base[b:]
core=Path('studies/5251/point.go').read_text().split('type keyPointNG struct',1)[1];core='type keyPointNG struct'+core
# A missing gzip chunk should never be cached as if it were physically stored.
core=core.replace('var e error\n\t\t\tif p.encodedOnly', 'var e error\n            missingBefore:=r.stats.Missing\n\t\t\tif p.encodedOnly')
core=core.replace('if !p.encodedOnly && cost <= p.decodedCap-p.decodedCharge {','if !p.encodedOnly && r.stats.Missing==missingBefore && cost <= p.decodedCap-p.decodedCharge {')
# Per-point geometry width is validated in native wrapper, raw selected bytes need no full-chunk semantic claim.
base+='\n'+helper+'\n'+core+'\n'+Path('studies/5262/native-glue.inc').read_text()
Path(sys.argv[2]).write_text(base)
