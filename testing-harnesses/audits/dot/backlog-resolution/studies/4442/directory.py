import json,hashlib,struct
src=json.load(open('studies/4441/out/result.json'))
rows=[]
for q in src['rows']:
 out=[]
 for v in q['variants']:
  pages=v['pages'];head=struct.pack('>4sIIIIIQQ32s',b'ARP2',q['width'],q['block'],q['rsi'],v['group'],len(pages),q['count'],q['wireBytes'],bytes.fromhex(q['wireSHA']))
  d=head+b''.join(struct.pack('>QQQQ32s32s',p['a'],p['b'],p['bit'],p['end'],bytes.fromhex(p['sha']),bytes.fromhex(p['codeSHA'])) for p in pages)
  out.append(dict(group=v['group'],directoryBytes=len(d),directorySHA=hashlib.sha256(d).hexdigest()))
 rows.append(dict(file=q['file'],sourceStudy=q['sourceStudy'],variants=out))
print(json.dumps(rows,separators=(',',':')))
