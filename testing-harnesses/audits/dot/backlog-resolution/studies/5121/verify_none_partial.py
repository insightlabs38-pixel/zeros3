from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text().replace("for name in ('sqlite','pypi'):","for name in ('sqlite',):").replace("for codec in ('none','snappy','zstd'):","for codec in ('none',):")
sys.argv=[str(p),sys.argv[2]]
exec(compile(s,str(p),'exec'),{'__file__':str(p),'__name__':'__main__'})
