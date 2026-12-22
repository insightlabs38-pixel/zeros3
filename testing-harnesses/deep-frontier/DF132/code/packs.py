import struct,sys,glob,os,collections
for root in sys.argv[1:]:
    print(root.split('/')[-2])
    for p in sorted(glob.glob(root+'/packs/*.pack'),key=os.path.getmtime):
        b=open(p,'rb').read(); n,off=struct.unpack('<QQ',b[-64+8:-64+24]); c=collections.Counter(); st=collections.Counter(); lo=0
        for i in range(n):
            e=b[off+i*52:off+i*52+52]; s,l=struct.unpack('<II',e[40:48]); c[e[48]]+=1; st[e[48]]+=s; lo+=l
        print('  %8d bytes %5d recs logical %9d  '%(len(b),n,lo), {k:(c[k],st[k]) for k in sorted(c)})
