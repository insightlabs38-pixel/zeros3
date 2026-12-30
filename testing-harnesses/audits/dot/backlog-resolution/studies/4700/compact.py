import sys,pathlib,lmdb,hashlib,json
root=pathlib.Path(sys.argv[1]);dest=root/'compact';dest.mkdir(exist_ok=True);e=lmdb.open(str(root/'released'),readonly=True,lock=False,max_dbs=4);e.copy(str(dest),compact=True);e.close();z=(dest/'data.mdb').read_bytes();print(json.dumps(dict(sourceSHA=hashlib.sha256(z).hexdigest(),sourceBytes=len(z),engine=lmdb.version()),separators=(',',':')))
