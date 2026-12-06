#!/usr/bin/env python3
"""Native shape and cold/warm basis charges for clearly named artifact prices."""
from price63 import *
if __name__=='__main__':
 print("scope\tbase\ttarget\tmode\tbasis_alone\tpatch\twarm_bytes\tnew_basis_total\tbase_sha256")
 for scope,b,x in cases():
  s,t=(A/(u+'.dll') for u in (b,x))
  for name in ('raw','packed','vertical'):
   st,tt=load(s,name),load(t,name)
   base_charge,base_used,a,l,bs=zip_parts(st,[b'']*len(st),9)
   hdr=4+1+len(U(len(st)))+32
   bbytes=len(base_charge)+hdr
   blob,use,_,_,_=zip_parts(tt,st,9)
   z=len(blob)+hdr+32*use
   print(scope,b,x,name,bbytes,z,z,z+bbytes,H((s/'raw').read_bytes()).hex(),sep='\t')
 print("selection\ttarget\tbase\tkind\tframe_bytes\tpub_posture")
 for x,bs in [('Newtonsoft.Json-13.0.4',['Newtonsoft.Json-13.0.3','Newtonsoft.Json-13.0.2','System.Collections.Immutable-10.0.4']),
              ('System.Collections.Immutable-10.0.4',['System.Collections.Immutable-10.0.3','System.Collections.Immutable-9.0.4','System.Collections.Immutable-9.0.3','Newtonsoft.Json-13.0.3'])]:
  t=A/(x+'.dll')
  for i,b in enumerate(bs):
   s=A/(b+'.dll')
   for n in ('raw','packed','vertical'):
    tt,base=load(t,n),load(s,n)
    z,use,_,_,_=zip_parts(tt,base,9)
    dec=unzip_parts(z,base)
    if dec!=tt:raise ValueError('exact alternate basis')
    if n=='vertical' and vertical_to_packed(dec)!=(t/'packed').read_bytes():raise ValueError('repack')
    print('selection',x,b,n,4+1+len(U(len(tt)))+32+32*use+len(z),'adjacent' if i==0 else ('unrelated' if i==len(bs)-1 else 'older'),sep='\t')
