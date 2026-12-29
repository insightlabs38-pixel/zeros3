"""Source-pinned Parquet footer and selected column range compression geometry."""
import hashlib,json,pathlib,sys,zlib,lzma,zstandard as zstd
sha=lambda b:hashlib.sha256(b).hexdigest()
pins={x['name']:x for x in json.load(open(sys.argv[1]))}
meta=json.load(open(sys.argv[2]))
codecs={
 'deflate1':(lambda b:zlib.compress(b,1),zlib.decompress),
 'deflate3':(lambda b:zlib.compress(b,3),zlib.decompress),
 'deflate6':(lambda b:zlib.compress(b,6),zlib.decompress),
 'zstd1':(lambda b:zstd.ZstdCompressor(level=1).compress(b),lambda b:zstd.ZstdDecompressor().decompress(b)),
 'zstd3':(lambda b:zstd.ZstdCompressor(level=3).compress(b),lambda b:zstd.ZstdDecompressor().decompress(b)),
 'xz0':(lambda b:lzma.compress(b,preset=0),lzma.decompress)}
report=[]
for m in meta:
 pin=pins[m['file']];raw=pathlib.Path(pin['path']).read_bytes();assert sha(raw)==m['source_sha']
 def get(r):
  b=raw[r['offset']:r['offset']+r['length']];assert sha(b)==r['sha'];return b
 footer=b''.join(map(get,m['footer_ranges']))
 data=[b''.join(map(get,q['ranges'])) for q in m['queries']]
 assert len(footer)==m['footer_bytes']
 info={'file':m['file'],'footer':len(footer),'selected':sum(map(len,data)),'codecs':{}}
 for name,(enc,dec) in codecs.items():
  stats={}
  for block in (0,65536,262144):
   chunks=[footer] if block==0 else [footer[i:i+block] for i in range(0,len(footer),block)]
   wires=[enc(b) for b in chunks]
   assert b''.join(dec(b) for b in wires)==footer
   # 4-byte compressed-size framing per block, independent of codec; no
   # source/archive/native proof header or result framing included.
   stats[str(block or 'whole')]=dict(bytes=sum(len(b)+4 for b in wires),chunks=len(chunks),largest=max(map(len,wires)),decoded_largest=max(map(len,chunks)))
  selected=[enc(b) for b in data];assert all(dec(c)==v for c,v in zip(selected,data))
  stats['selected_queries']=dict(bytes=sum(len(b)+4 for b in selected),raw=sum(map(len,data)))
  info['codecs'][name]=stats
 report.append(info)
print(json.dumps(report,sort_keys=True,separators=(',',':')))
