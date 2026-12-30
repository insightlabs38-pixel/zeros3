import urllib.request, pathlib,sys,json,hashlib,gzip
url='https://service.earthscope.org/fdsnws/dataselect/1/query?net=IU&sta=ANMO&loc=00&cha=BHZ&start=2010-02-27T06:30:00.000&end=2010-02-27T10:30:00.000'
p=pathlib.Path(sys.argv[1]);p.mkdir(exist_ok=True);f=p/'IU-ANMO-00-BHZ-20100227.mseed2'
if not f.is_file() and pathlib.Path(__file__).with_name('fixture.mseed2.gz').is_file():
    f.write_bytes(gzip.decompress(pathlib.Path(__file__).with_name('fixture.mseed2.gz').read_bytes()))
if not f.is_file():
    with urllib.request.urlopen(url,timeout=35) as r:
        mime=r.headers.get('Content-Type','');b=r.read(10*1024*1024+1);status=r.status
        assert status==200 and 0<len(b)<=10*1024*1024 and ('mseed' in mime or 'octet-stream' in mime), (status,mime,len(b))
    assert len(b)>=48 and b[6] in b'DRQM';f.write_bytes(b)
else:b=f.read_bytes()
assert hashlib.sha256(b).hexdigest()=='3e75184045676d1542815606890d67b4855dd69d1180c0fb86b4910aecf2f972'
print(json.dumps(dict(url=url,file=f.name,size=len(b),sha256=hashlib.sha256(b).hexdigest()),separators=(',',':')))
