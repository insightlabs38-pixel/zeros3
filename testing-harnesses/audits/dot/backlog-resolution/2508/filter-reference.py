import pathlib,struct,blosc2
p=pathlib.Path(__file__).parent
for path in [p.parent/'2504/data/fashion-bitshuffle.b2nd',p.parent/'2504/data/sift-bitshuffle.b2nd']:
 x=blosc2.open(str(path),mode='r');b=x.schunk.get_chunk(0);n,bs,c=struct.unpack_from('<III',b,4);offs=struct.unpack_from('<'+'I'*(n//bs),b,32);o=offs[0];end=sorted(offs)[1];h=bytearray(b[:32]);h[16:22]=bytes(6);struct.pack_into('<III',h,4,bs,bs,36+end-o);filtered=blosc2.decompress2(bytes(h)+struct.pack('<I',36)+b[o:end]);want=blosc2.decompress2(b)[:bs];ts=b[3];elems=len(filtered)//ts;g=elems//8;out=bytearray(len(filtered))
 for j in range(ts):
  for bit in range(8):
   for i in range(g):
    v=filtered[(j*8+bit)*g+i]
    for k in range(8):out[(i*8+k)*ts+j]|=((v>>k)&1)<<bit
 out[g*8*ts:]=filtered[g*8*ts:];assert bytes(out)==want;print(path.name,'typesize',ts,'actual elements',elems,'tail elements',elems%8,'raw filtered differs',filtered!=want,'exact independent inverse',bytes(out)==want)
