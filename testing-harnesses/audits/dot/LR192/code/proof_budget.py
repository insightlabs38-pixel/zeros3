"""Count sealed raw-pack proof reads, not fsyncs or network I/O."""
import pathlib,sys,math
from index_model import native,ROW
MAGIC=16
FOOTER=64
A=256*1024
EXACT_ROWS=(32*1024)//ROW.size
print("fixture\trows\tall_raw\tpack_file_bytes\tindex_B\tmetadata_B\told_read_B\tsingle_ledger_read_B\tmetadata_reread_B\tmetadata_reread_pct\tsecond_index_windows")
for i,p in enumerate(sys.argv[1:]):
    entries,nfile=native(pathlib.Path(p))
    n=len(entries)//ROW.size
    raw=all(e[4]==0 and e[2]==e[3] for e in ROW.iter_unpack(entries))
    idx=len(entries)
    rec=sum(44+e[2] for e in ROW.iter_unpack(entries))
    meta=MAGIC+FOOTER+idx
    assert nfile==rec+meta
    if raw:
        row=[nfile+meta,nfile,meta,round(100*meta/(nfile+meta),5),math.ceil(n/EXACT_ROWS)]
    else:
        row=["ineligible"]*5
    print(i,n,int(raw),nfile,idx,meta,*row,sep="\t")
