"""Actual official OpenZFS zstream recompress producer, plain fixture only."""
import pathlib,sys,os,subprocess,hashlib,json,gzip
root=pathlib.Path(sys.argv[1]).absolute();tool=pathlib.Path(sys.argv[2]).absolute()/'root';archives=pathlib.Path(__file__).with_name('fixtures');archives.mkdir(exist_ok=True);env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8',TZ='UTC');sha=lambda b:hashlib.sha256(b).hexdigest()
z=(root/'dedup.redup').read_bytes();assert sha(z)=='4bd0137207a4b79af5bdd7a3939b0b89adc405ed88d6b6adf8a3aae28f2bba55'
def run(*a,data):return subprocess.run([str(tool/'usr/sbin/zstream'),*a],input=data,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=True).stdout
rows=[]
for name,args in [('lz4',['lz4']),('zstd3',['-l','3','zstd']),('zstd9',['-l','9','zstd']),('zle',['zle']),('lzjb',['lzjb']),('gzip6',['gzip-6'])]:
 out=run('recompress',*args,data=z);back=run('recompress','off',data=out);assert back==z
 file='plain.'+name+'.zsend';(root/file).write_bytes(out);archive=gzip.compress(out,compresslevel=4,mtime=0);(archives/(file+'.gz')).write_bytes(archive)
 rows.append(dict(file=file,args=args,sourceSHA=sha(z),sha=sha(out),bytes=len(out),gzipBytes=len(archive),gzipSHA=sha(archive),reversedSHA=sha(back)))
print(json.dumps(dict(rows=rows),separators=(',',':')))
