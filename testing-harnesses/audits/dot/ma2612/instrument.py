from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
target='func prepareAuthorityReplicationBounded('
assert s.count(target)==1
s=s.replace(target,'var ma2612Prepared func(int64,*os.File)\n\n'+target)
target='return prepared, stats, false, nil'
assert s.count(target)==1
s=s.replace(target,'if file != nil && ma2612Prepared != nil {\n\t\tma2612Prepared(staged,file)\n\t}\n\t'+target)
Path(sys.argv[2]).write_text(s)
