from pathlib import Path
import sys
base,out=map(Path,sys.argv[1:]);s=base.read_text();a='const recordsUsage = `usage: zeros3 records COMMAND [-store DIR | -endpoint URL] ...';assert s.count(a)==1;s=s.replace(a,Path('studies/5227/native.inc').read_text()+'\n'+a,1)
a='  get ID KEY [-gen N]               the value, as it is, on standard output';assert s.count(a)==1;s=s.replace(a,a+'\n  prove-range ID [-gen N] [-from K] [-to K] [-prefix P]    local complete metadata proof (raw pages may expose adjacent inline values)\n  verify-range FILE -root-sha HEX [-from K] [-to K] [-prefix P]   verify local proof against trusted Contents, prints metadata',1)
a='cmd := args[0]\n\tif cmd == "index" {';assert s.count(a)==1;s=s.replace(a,'cmd := args[0]\n    if cmd=="prove-range"||cmd=="verify-range"{runRecordsRangeProof(args[1:],cmd=="verify-range");return}\n\tif cmd == "index" {',1);out.write_text(s)
