import hashlib, json, pathlib, subprocess, sys
import numpy as np, pydicom, jpeg_ls
from pydicom.encaps import generate_frames
root=pathlib.Path(sys.argv[1])
out=pathlib.Path(sys.argv[2]); out.mkdir(exist_ok=True)
sha=lambda b: hashlib.sha256(b).hexdigest()
s=root/'zs-dicom4296/vendor/pydicom/data/test_files'
sources={}
for name,p in [('MR_small',s/'MR_small.dcm'),('MR2',root/'zs-dicom4308/MR2_UNCI.dcm'),('RG3',root/'zs-dicom4308/RG3_UNCI.dcm')]:
    d=pydicom.dcmread(p); a=pydicom.pixels.pixel_array(p,raw=True)
    assert a.ndim==2
    a=a.view(np.uint16) if a.dtype.kind=='i' else a.astype(np.uint16)
    sources[name]=(a.astype('<u2'),sha(p.read_bytes()))
cases=[]
for name,(a,h) in sources.items():
    cases.extend([(name+'_16',a,h),(name+'_8',((a>>4)&255).astype('u1'),h)])
rng=np.random.default_rng(4311)
for bits in [8,16]:
    dt='u1' if bits==8 else '<u2'; m=(1<<bits)-1
    cases.extend((f'{n}_{bits}',a.astype(dt),None) for n,a in [
       ('scalar',np.array([[m]])),('row',np.arange(257)[None,:]% (m+1)),
       ('col',np.arange(129)[:,None]% (m+1)),('zero',np.zeros((41,73))),
       ('constant',np.full((17,89),m)),('stripe',np.indices((35,97)).sum(0)%2*m),
       ('random',rng.integers(0,m+1,(61,83))),('runs',np.repeat(rng.integers(0,m+1,(29,17)),7,axis=1))])
rows=[]; producerLimits=[]
for name,a,h in cases:
    a=np.ascontiguousarray(a); raw=a.tobytes(); (out/(name+'.raw')).write_bytes(raw)
    height,width=a.shape; fmt='gray' if a.itemsize==1 else 'gray16le'
    for producer in ['charls','ffmpeg']:
        if producer=='charls':
            try: b=bytes(jpeg_ls.encode_array(a))
            except RuntimeError as exc:
                producerLimits.append(dict(name=name,producer=producer,reason=str(exc)));continue
        else:
            b=subprocess.run(['ffmpeg','-v','error','-f','rawvideo','-pixel_format',fmt,'-video_size',f'{width}x{height}','-i','pipe:0','-frames:v','1','-c:v','jpegls','-f','image2pipe','pipe:1'],input=raw,stdout=subprocess.PIPE,check=True).stdout
        recovered=np.asarray(jpeg_ls.decode(np.frombuffer(b,dtype='u1'))).astype(a.dtype).tobytes()
        if recovered!=raw:
            producerLimits.append(dict(name=name,producer=producer,reason='CharLS decoded words differed',rawSHA=sha(raw),decodedSHA=sha(recovered)));continue
        # Second decoder checks original stored words, not visualization.
        got=subprocess.run(['ffmpeg','-v','error','-f','image2pipe','-c:v','jpegls','-i','pipe:0','-f','rawvideo','-pix_fmt',fmt,'pipe:1'],input=b,stdout=subprocess.PIPE,check=True).stdout
        precision=b[b.index(bytes.fromhex('fff7'))+4]
        if precision<a.itemsize*8:
            words=np.frombuffer(got,dtype=a.dtype); shift=a.itemsize*8-precision
            if np.any(words & ((1<<shift)-1)):
                producerLimits.append(dict(name=name,producer=producer,reason='FFmpeg output not pure left shift'));continue
            got=(words>>shift).astype(a.dtype).tobytes()
        if got!=raw:
            producerLimits.append(dict(name=name,producer=producer,reason='FFmpeg decoded words differed',rawSHA=sha(raw),decodedSHA=sha(got)));continue
        f=name+'.'+producer+'.jls';(out/f).write_bytes(b)
        rows.append(dict(file=f,raw=name+'.raw',width=width,height=height,bits=a.itemsize*8,sourceSHA=h,rawSHA=sha(raw),wireSHA=sha(b),rawBytes=len(raw),wireBytes=len(b),producer=producer,precision=precision))
# Original independent producer byte-for-byte from actual public DICOM.
p=s/'MR_small_jpeg_ls_lossless.dcm';d=pydicom.dcmread(p);b=next(generate_frames(d.PixelData,number_of_frames=1))
raw=sources['MR_small'][0].tobytes();assert np.asarray(jpeg_ls.decode(np.frombuffer(b,dtype='u1'))).view('u2').astype('<u2').tobytes()==raw
(out/'MR_small.original.jls').write_bytes(b)
rows.append(dict(file='MR_small.original.jls',raw='MR_small_16.raw',width=64,height=64,bits=16,sourceSHA=sha(p.read_bytes()),rawSHA=sha(raw),wireSHA=sha(b),rawBytes=len(raw),wireBytes=len(b),producer='original-DICOM'))
print(json.dumps(dict(rows=rows,producerLimits=producerLimits,rawBytes=sum(r['rawBytes'] for r in rows),wireBytes=sum(r['wireBytes'] for r in rows),ffmpeg=subprocess.check_output(['ffmpeg','-version'],text=True).splitlines()[0],charls=jpeg_ls.__version__),separators=(',',':')))
