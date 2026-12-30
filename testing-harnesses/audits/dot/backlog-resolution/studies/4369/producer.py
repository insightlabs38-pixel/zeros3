# Use exact prior producer and alter only requested tile geometry.
import pathlib
s=pathlib.Path('studies/4188/model.py').read_text()
assert s.count('dims=(L*2)(64,64)')==1
s=s.replace('dims=(L*2)(64,64)','dims=(L*2)(128,32) if algo=="HCOMPRESS_1" else (L*2)(32,128)')
exec(compile(s,'<4188 producer, crossed geometry>','exec'))
