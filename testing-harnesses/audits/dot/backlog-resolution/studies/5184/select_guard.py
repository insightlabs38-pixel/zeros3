from pathlib import Path
import hashlib
p=Path('owner251/zeros3_df45_test.go');b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='585702b1771198f891434700d70d4c93ba2406d5faf86ad4f515fc485bcbfffb'
s=b.decode();s=s[:s.index('// df45InBody inserts stmt')]
for x in ('maps','math/rand/v2','path/filepath','time'):
 s=s.replace('\t"'+x+'"\n','')
Path('studies/5184/producer_guard251_selected_test.go').write_text(s)
