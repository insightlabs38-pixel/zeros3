import pathlib,json,hashlib,numcodecs
p=pathlib.Path(__file__).parent
q=(p/'encoded.bin').read_bytes();rows=json.loads((p/'encoded.json').read_text())
for r in rows:
 raw=bytes(numcodecs.Blosc().decode(q[r['Off']:r['Off']+r['Bytes']]))
 assert len(raw)==r['Plain'] and hashlib.sha256(raw).hexdigest()==r['SHA'],r
print('independent legacy NumCodecs consumer',numcodecs.__version__,'verified',len(rows),'actual encoded frames')
