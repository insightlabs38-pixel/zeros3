import pathlib,sys,os,subprocess,json,hashlib
root=pathlib.Path(sys.argv[1]).absolute();tool=pathlib.Path(sys.argv[2]).absolute()/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8',TZ='UTC');sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
for q in json.load(open('studies/4662/out/acquire.txt')):
 p=root/q['file'];assert sha(p.read_bytes())==q['sourceSHA'];target=root/(p.stem+'.redup');out=subprocess.check_output([str(tool/'usr/sbin/zstream'),'redup',str(p)],env=env,stderr=subprocess.PIPE);target.write_bytes(out);dump=subprocess.check_output([str(tool/'usr/sbin/zstream'),'dump','-v',str(target)],env=env,stderr=subprocess.PIPE);assert b'Incorrect checksum' not in dump and b'Expected checksum differs' not in dump;rows.append(dict(file=q['file'],sourceSHA=q['sourceSHA'],expandedSHA=sha(out),expandedBytes=len(out),dumpSHA=sha(dump),dumpBytes=len(dump)))
print(json.dumps(rows,separators=(',',':')))
