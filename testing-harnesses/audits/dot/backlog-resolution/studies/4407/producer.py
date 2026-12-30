"""Real weather source equivalent codec variants for AEC/PNG/JPEG2000."""
import pathlib
s=pathlib.Path('studies/4402/producer.py').read_text()
a="[('grid_simple',0),('grid_complex',0),('grid_complex_spatial_differencing',1),('grid_complex_spatial_differencing',2)]";assert a in s
s=s.replace(a,"[('grid_ccsds',0),('grid_png',0),('grid_jpeg',0)]")
exec(compile(s,'<alternate real-source exact codec producer>','exec'))
