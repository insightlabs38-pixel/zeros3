"""Isolated benign read-only compact-copy comparison on controlled source."""
import lmdb,sys,pathlib
src,dst=sys.argv[1:];pathlib.Path(dst).mkdir(exist_ok=True);e=lmdb.open(src,readonly=True,lock=False,max_dbs=8)
print(lmdb.version(),e.info(),flush=True);e.copy(dst,compact=True);print('completed',flush=True);e.close()
