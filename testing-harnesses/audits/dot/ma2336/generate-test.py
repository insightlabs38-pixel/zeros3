from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2333'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('MA2333SignedRemoteBlockTables','MA2336SignedRemoteBlockTables').replace('MA2333SmallBlockTableAllocations','MA2336SmallBlockTableAllocations').replace('MA2333 row','MA2336 row').replace('MA2333 parser','MA2336 parser')
old='''var scratch ma2333BlockScratch
    v,e:=parsePackBlocksScratch(packCodecNative,tbl,n,logical,&scratch,lim)'''
assert s.count(old)==1
s=s.replace(old,'v,e:=ma2336Parse(packCodecNative,tbl,n,logical,lim)')
d.write_text(s)
