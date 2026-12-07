import pathlib,sys
a,b=map(pathlib.Path,sys.argv[1:])
s=a.read_text()
start=s.index('def arrays():')
end=s.index('acc={}',start)
r='''def arrays():
    for p in sorted(ROOT.glob('*.f64')):
        marker(p)
        dat=p.read_bytes()
        assert len(dat)%8==0 and dat
        yield p.stem,[n for (n,) in U.iter_unpack(dat)]

'''
b.write_text(s[:start]+r+s[end:])
