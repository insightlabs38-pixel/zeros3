"""Extend the exact 3490 CPU training sequence without changing its first two saved cuts."""
import pathlib
p=pathlib.Path(__file__).resolve().parent.parent/'3490/producer.py'
s=p.read_text();a='for cut in (4,5):';assert s.count(a)==1
s=s.replace(a,'for cut in range(4,17):')
exec(compile(s,str(p),'exec'),dict(__file__=str(p),__name__='__main__'))
