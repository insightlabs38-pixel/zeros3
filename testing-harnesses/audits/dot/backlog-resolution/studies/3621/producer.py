import pathlib,sys,subprocess,hashlib,json
base=pathlib.Path(sys.argv[1]);d=base/'zs-zstd-bound3621';d.mkdir(exist_ok=True);rows=[]
for name,data,args in [('empty-pipe',b'',[]),('tiny-pipe',b'bounded expected output\n'*7,[]),('tiny-fcs',b'bounded expected output\n'*7,['--stream-size='+str(len(b'bounded expected output\n'*7))])]:
 out=subprocess.check_output(['zstd','-q','-3','--check',*args,'-c'],input=data);assert subprocess.check_output(['zstd','-q','-dc'],input=out)==data
 p=d/(name+'.zst');p.write_bytes(out);rows.append(dict(name=name,path=str(p),wire=len(out),logical=len(data),wire_sha=hashlib.sha256(out).hexdigest(),plain_sha=hashlib.sha256(data).hexdigest()))
print(json.dumps(rows,indent=2))
