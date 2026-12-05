import re,sys
from pathlib import Path
text=Path(sys.argv[1]).read_text().replace('package qcore','package main')
replace=['Type','Q4_0','Q4_1','Q5_0','Q5_1','Q8_0','Q2_K','Q3_K','Q4_K','Q5_K','Q6_K','IQ4_NL','IQ4_XS','IQ3_S','F16to32','F16',
         'Arith','Strict','GCCFMA','fusedPath','OutLen','Quantize','ErrAbort','Block','fma32']
for k in replace:
 p='ncQcore'+('_'+k if k in {'fusedPath','fma32'} else k)
 text=re.sub(r'\b'+k+r'\b',p,text)
Path(sys.argv[2]).write_text(text)
