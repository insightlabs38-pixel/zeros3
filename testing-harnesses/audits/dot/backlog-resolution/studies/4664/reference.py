import pathlib,sys,os,subprocess,json,hashlib
root=pathlib.Path(sys.argv[1]).absolute();tool=pathlib.Path(sys.argv[2]).absolute()/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8',TZ='UTC');sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
for q in json.load(open('studies/4662/out/acquire.txt')):
 p=root/q['file'];assert sha(p.read_bytes())==q['sourceSHA'];out=subprocess.check_output([str(tool/'usr/sbin/zstream'),'dump','-v',str(p)],env=env,stderr=subprocess.PIPE);assert b'Incorrect checksum' not in out and b'Expected checksum differs' not in out;rows.append(dict(file=q['file'],sourceSHA=q['sourceSHA'],dumpSHA=sha(out),dumpBytes=len(out)))
print(json.dumps(rows,separators=(',',':')))
