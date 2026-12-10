"""Offline lower bounds using validated local pack extents; never serves a range."""
import hashlib
from pathlib import Path
import statistics as st
import subprocess
import random

base=Path(__file__).resolve().parent.parent
sha1=base/'ma820/source/testing-harnesses/z3/gitz3/testdata'
sha256=base/'ma842/fixtures'
known_headers={b'\x78\x9c',b'\x78\x01',b'\x78\x5e',b'\x78\xda'}

def uvbytes(v):
    return max(1,(v.bit_length()+6)//7)

def percentile(xs,pct):
    xs=sorted(xs)
    return xs[(len(xs)-1)*pct//100]

for family in ('git','libarchive'):
  for algo in (1,256):
    width=20 if algo==1 else 32
    for flavor in ('ofs','ref'):
      name=f"{family}-{flavor}" if algo==1 else f"{family}-h256-{flavor}"
      loc=sha1 if algo==1 else sha256
      p=(loc/f'{name}.pack').read_bytes()
      argv=['git','verify-pack','-v',str(loc/f'{name}.idx')]
      if algo==256:
          argv[1:1]=['-C',str(base/'ma842/tmp'/family)]
      rows=[]
      for line in subprocess.check_output(argv,text=True).splitlines():
          fs=line.split()
          if len(fs) in (5,7) and len(fs[0])==2*width and fs[4].isdigit() and fs[3].isdigit():
              rows.append((int(fs[4]),int(fs[3])))
      rows.sort()
      assert len(rows)==1024 and p[:4]==b'PACK'
      hnew=hashlib.sha1 if algo==1 else hashlib.sha256
      assert p[-width:]==hnew(p[:-width]).digest()
      offsets={o:i for i,(o,n) in enumerate(rows)}
      overhead=1+1+uvbytes(int.from_bytes(p[4:8],'big'))+uvbytes(len(rows))
      entire=[]
      body=len(p)-width
      assert rows[0][0]==12
      for i,(o,n) in enumerate(rows):
          expected=rows[i+1][0] if i+1<len(rows) else body
          assert o+n==expected
          pos=o+1;b=p[o];kind=(b>>4)&7;decoded=b&15;s=4
          while b&128:
              b=p[pos];pos+=1;decoded|=(b&127)<<s;s+=7
          if kind==6:
              b=p[pos];pos+=1;distance=b&127
              while b&128:
                  b=p[pos];pos+=1;distance=((distance+1)<<7)|(b&127)
              overhead+=uvbytes(i-offsets[o-distance])
          elif kind==7:
              overhead+=width;pos+=width
          else:
              assert 1<=kind<=4
          overhead+=1+2*(p[pos:pos+2] not in known_headers)+uvbytes(decoded)+1
          entire.append((pos,expected,hashlib.sha256(p[pos:expected]).digest()))
      table=uvbytes(overhead)+overhead+uvbytes(len(rows))+sum(32+uvbytes(e-o) for o,e,_ in entire)
      full=sum(e-o for o,e,_ in entire)
      # Compact transient geometry candidate: uint32 output and metadata offsets per entry
      cache_geometry=(len(rows)+1)*8
      print(f'{name} pack={len(p)} checksum={width} streams={len(rows)} full_stream_bytes={full} recipe_table={table} dense_geometry={cache_geometry}')
      for window in (1024,4096,65536):
          rng=random.Random(3392+window)
          starts=[0,len(p)-window,len(p)-window-width]
          starts += [rng.randrange(0,len(p)-window+1) for j in range(384)]
          warm=[];cold=[];counts=[]
          for start in starts:
              stop=start+window
              if stop>body:
                  # Untouched existing reader regenerates and checks the original trailer.
                  lower=full; num=len(rows)
              else:
                  active={ident:e-o for o,e,ident in entire if o<stop and e>start}
                  lower=sum(active.values());num=len(active)
              warm.append(lower); cold.append(lower+table);counts.append(num)
          print('  window',window, 'warm_p50/p95/max',st.median(warm),percentile(warm,95),max(warm),
                 'cold_p50/p95/max',st.median(cold),percentile(cold,95),max(cold),
                 'components_p50/p95',st.median(counts),percentile(counts,95))
