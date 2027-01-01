from pathlib import Path
import sys
base,out=map(Path,sys.argv[1:]);s=base.read_text();a='// RecordsScan selects records: keys in [From, To) (To empty: no end) that begin with Prefix, after After (ascending) or before';assert s.count(a)==1;s=s.replace(a,Path('studies/5232/native.inc').read_text()+'\n'+a,1)
a='  get ID KEY [-gen N]               the value, as it is, on standard output';assert s.count(a)==1;s=s.replace(a,a+'\n  get-range ID KEY -offset N -length N [-gen N] [-receipt]   exact local byte range; partial chunk proof, not whole value verification',1)
a='cmd := args[0]\n\tif cmd == "index" {';assert s.count(a)==1;s=s.replace(a,'cmd := args[0]\n    if cmd=="get-range"{runRecordValueRange(args[1:]);return}\n\tif cmd == "index" {',1);out.write_text(s)
