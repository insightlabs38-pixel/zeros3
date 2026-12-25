import struct,sys,glob,collections,lzma,os,json
N={0:'raw',1:'defl',2:'blk',3:'dict',4:'pre',6:'lzrc',10:'static',11:'num',12:'page',13:'ctx',14:'rel',15:'table',16:'code'}
for root in sys.argv[1:]:
    c=collections.Counter(); st=collections.Counter(); lo=collections.Counter(); np=0; tot=0
    for p in glob.glob(root+'/packs/*.pack'):
        b=open(p,'rb').read(); n,off=struct.unpack('<QQ',b[-64+8:-64+24]); np+=1; tot+=len(b)
        for i in range(n):
            e=b[off+i*52:off+i*52+52]; s,l=struct.unpack('<II',e[40:48]); k=N.get(e[48],e[48]); c[k]+=1; st[k]+=s; lo[k]+=l
    print(os.path.basename(root),'packs',np,'KB',tot//1000,{k:(c[k],st[k]//1000,lo[k]//1000) for k in st})
