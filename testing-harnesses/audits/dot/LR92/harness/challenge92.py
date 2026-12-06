#!/usr/bin/env python3
"""Independent rejection-stress corpus, selected solely by byte histogram."""
import collections, hashlib, math, pathlib, sys
out=pathlib.Path(sys.argv[1])
base=pathlib.Path('/usr/share')
files=[
 ('woff2',base/'blender/datafiles/fonts/Noto Sans CJK Regular.woff2'),
 ('woff2',base/'blender/datafiles/fonts/Inter.woff2'),
 ('woff2',base/'blender/datafiles/fonts/NotoEmoji-VariableFont_wght.woff2'),
 ('ttf',base/'fonts/truetype/dejavu/DejaVuSans.ttf'),
 ('ttf',base/'fonts/truetype/noto/NotoSans-Regular.ttf'),
 ('pdf',base/'texlive/texmf-dist/tex/latex/hwemoji/hwemoji-assets.pdf'),
 ('pdf',base/'texlive/texmf-dist/tex/latex/twemojis/all-twemojis.pdf'),
 ('pdf',base/'texmf/doc/fonts/lm/lm-info.pdf'),
 ('pdf',base/'texlive/texmf-dist/tex/latex/euromoney/euromoney-100euro.pdf'),
 ('elf-shared',pathlib.Path('/usr/lib/x86_64-linux-gnu/libLLVM-17.so.1')),
 ('elf-shared',pathlib.Path('/usr/lib/x86_64-linux-gnu/libzstd.so.1')),
]
out.mkdir(parents=True,exist_ok=True)
width=64<<10
counts=collections.Counter()
print('split\tfamily\tname\tbytes\tsha256')
for family,path in files:
    if not path.is_file():
        print(f'# unavailable {family} {path.name}')
        continue
    n=path.stat().st_size//width
    indexes=range(n) if n<=160 else sorted({int(i*n/160) for i in range(160)})
    filtered=0
    with path.open('rb') as f:
        for j in indexes:
            f.seek(j*width);data=f.read(width)
            assert len(data)==width
            h=-sum(x/width*math.log2(x/width) for x in collections.Counter(data).values())
            if h<7.902:continue
            tag=path.name.replace(' ','_')+f'-{j:05d}'
            sha=hashlib.sha256(data).hexdigest()
            (out/(tag+'.bin')).write_bytes(data)
            print('challenge',family,tag,len(data),sha,sep='\t')
            print(f'# source {path.name}; window {j}; H0 {h:.8f}')
            counts[family]+=1;filtered+=1
            if filtered>=8:break
print('# selected families',dict(counts))
