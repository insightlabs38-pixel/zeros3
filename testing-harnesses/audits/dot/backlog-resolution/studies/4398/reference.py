"""Same actual group page spans, compact digest-only durable directory."""
import pathlib
s=pathlib.Path('studies/4397/reference.py').read_text()
s=s.replace("encoded.extend(struct.pack('>IIQQQQ',at,end,p[2],p[3],lo,hi)+bytes.fromhex(p[6]))","encoded.extend(bytes.fromhex(p[6]))")
s=s.replace("encoded=bytearray(b'GCP1'+bytes.fromhex(w['wireSHA'])+struct.pack('>QQ',ng,pageGroups))","packing=struct.pack('>14qdd',w['points'],ng,w['refBits'],w['widthRef'],w['widthBits'],w['lengthBits'],w['lengthRef'],w['lengthInc'],w['lastLength'],1,0,0,w['binary'],w['decimal'],w['ref'],missingValue);encoded=bytearray(b'GCP2'+bytes.fromhex(w['wireSHA'])+bytes.fromhex(w['descriptorSHA'])+hashlib.sha256(packing).digest()+struct.pack('>QQQ',len(wire),ng,pageGroups))")
s=s.replace('assert len(encoded)==52+72*len(pages)','assert len(encoded)==124+32*len(pages)\n # Offsets derive from the independently proven descriptor, never from untrusted serialized arithmetic.\n for i,p in enumerate(pages):assert encoded[124+32*i:156+32*i]==bytes.fromhex(p[6])')
exec(compile(s,'<compact actual page reference>','exec'))
