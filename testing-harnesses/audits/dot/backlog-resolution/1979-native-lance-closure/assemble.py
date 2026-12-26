from pathlib import Path
d=Path(__file__).parent
p=Path('/tmp/zs-resume/studies/1977')
s=(p/'arrow-proof.txt').read_text()+'\n'+(p/'bitmap-proof.txt').read_text()
(d/'generated-core.txt').write_text(s.replace('1977','Native'))
