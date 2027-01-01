from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();old='func runTree(args []string) {';assert s.count(old)==1;s=s.replace(old,old+'\n if len(args)>0&&args[0]=="zstd-seek-read"{runZstdSeekableRead(args[1:]);return}\n');usage='  check TREE | digest TREE\n';assert s.count(usage)==1;s=s.replace(usage,usage+'  zstd-seek-read TREE PATH [-offset N -length N] [-receipt]  verified standard seekable-Zstd decoded range\n');Path(sys.argv[2]).write_text(s+'\n'+Path('studies/5285/native.inc').read_text())
