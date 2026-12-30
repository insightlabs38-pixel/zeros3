import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil,struct,math,collections
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);bin=base/'root/usr/lib/postgresql/17/bin';share=base/'root/usr/share/postgresql/17';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();cluster=dest/'throwaway';assert not cluster.exists()
p=subprocess.run([str(bin/'initdb'),'-D',str(cluster),'--no-locale','--encoding=UTF8','-A','trust','-L',str(share),'--wal-segsize=1','--data-checksums'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
sql(["CREATE EXTENSION vector;"],dest/'setup.log');out=[]

source=pathlib.Path(sys.argv[3]);spec=json.load(open('studies/3350/out/source.json'));corpus_receipt=[]
for m in spec:
 name=m['corpus'];raw=(source/(name+'.gz')).read_bytes();assert sha(raw)==m['archive_sha'];lines=gzip.decompress(raw).splitlines();D,W,N=map(int,lines[:3]);rows=[[]for _ in range(D)]
 for l in lines[3:]:
  d,w,c=map(int,l.split());rows[d-1].append((w,c))
 assert sum(map(len,rows))==N
 held=set(m['heldout']);freq=collections.Counter(w for i,r in enumerate(rows) if i not in held for w,c in r)
 # Stratified heldout documents plus high-density actual rows. No original text
 # is available or used; identifiers are anonymized UCI row ordinals.
 extra=[i for i in sorted(range(D),key=lambda i:(-len(rows[i]),i)) if i not in held][:16]
 ids=sorted(held|set(extra));sd=dest/name;sd.mkdir(exist_ok=True);rel='real_'+name
 cmd=[f"CREATE TABLE {rel}(k bigint NOT NULL,v sparsevec) WITH(autovacuum_enabled=false);"];expected={}
 for i in ids:
  row=rows[i];vals=[c*(math.log((1+D-len(held))/(1+freq[w]))+1) for w,c in row];norm=math.sqrt(sum(x*x for x in vals));vals=[struct.unpack('<f',struct.pack('<f',v/norm))[0] for v in vals] if norm else [];terms=','.join(f'{w}:{v!r}' for (w,c),v in zip(row,vals))
  send=struct.pack('>III',W,len(row),0)+b''.join(struct.pack('>I',w-1)for w,c in row)+b''.join(struct.pack('>f',v)for v in vals);expected[i+1]=send
  cmd.append(f"INSERT INTO {rel} VALUES ({i+1},'{{{terms}}}/{W}'::sparsevec);")
 cmd+= ["CHECKPOINT;",copy(f"SELECT ctid::text,k,encode(sparsevec_send(v),'hex') wire,pg_column_size(v) size,pg_column_compression(v) compression FROM {rel} ORDER BY k",sd/'oracle.csv'),copy(f"SELECT 'base' n,pg_relation_filepath('{rel}') path,oid FROM pg_class WHERE oid='{rel}'::regclass UNION ALL SELECT 'toast',pg_relation_filepath(reltoastrelid),reltoastrelid FROM pg_class WHERE oid='{rel}'::regclass",sd/'paths.csv'),"CHECKPOINT;"];sql(cmd,sd/'sql.log')
 for x in csv.DictReader(open(sd/'oracle.csv')):assert bytes.fromhex(x['wire'])==expected[int(x['k'])]
 fs=[]
 for a in csv.DictReader(open(sd/'paths.csv')):
  path=cluster/a['path'];assert path.is_file();shutil.copyfile(path,sd/(a['n']+'.bin'))
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);archive=f'{name}-{f.name}.gz';(fixture/archive).write_bytes(g);fs.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=archive,gzipSHA=sha(g)))
 out.append(dict(stage=name,files=fs));corpus_receipt.append(dict(corpus=name,archiveSHA=sha(raw),rows=len(ids),dim=W,nonzeros=sum(len(rows[i])for i in ids),heldout=len(held),densitySupplement=len(extra),normalization='smooth IDF fit disjoint source; L2; exact f32 round'))
shutil.rmtree(cluster);(pathlib.Path(__file__).with_name('out')/'corpus.json').write_text(json.dumps(corpus_receipt,separators=(',',':')));print(json.dumps(out,separators=(',',':')))
