import pathlib,sys,json,hashlib,subprocess
import numpy as np,jpeg_ls
base=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
src=json.loads(pathlib.Path(sys.argv[3]).read_text());rows=[]
sha=lambda b:hashlib.sha256(b).hexdigest()
for name in ['MR_small.original.jls','random_16.charls.jls','runs_16.charls.jls']:
    r=next(v for v in src['rows'] if v['file']==name);b=(base/name).read_bytes();raw=(base/r['raw']).read_bytes();start=b.index(b'\xff\xf8\x00\x0d\x01')+5
    assert b[start:start+10].hex()=='ffff0012004301140040'
    for mask in [1,2,4,8,16,3,12,24,31]:
        p=bytearray(b)
        for j in range(5):
            if mask>>j&1:p[start+2*j:start+2*j+2]=b'\0\0'
        p=bytes(p);name2=name+'-default-'+str(mask)+'.jls'
        charls=jpeg_ls.decode(np.frombuffer(p,dtype='u1')).astype('<u2').tobytes()
        proc=subprocess.run(['ffmpeg','-v','error','-f','image2pipe','-c:v','jpegls','-i','pipe:0','-f','rawvideo','-pix_fmt','gray16le','pipe:1'],input=p,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
        row=dict(file=name2,source=name,sourceSHA=sha(b),rawFile=r['raw'],rawSHA=sha(raw),wireSHA=sha(p),rawBytes=len(raw),wireBytes=len(p),width=r['width'],height=r['height'],mask=mask,charlsExact=charls==raw,ffmpegExact=proc.returncode==0 and proc.stdout==raw)
        if row['charlsExact'] and row['ffmpegExact']:(out/name2).write_bytes(p)
        rows.append(row)
print(json.dumps(rows,separators=(',',':')))
