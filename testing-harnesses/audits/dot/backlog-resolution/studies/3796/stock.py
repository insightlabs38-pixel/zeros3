import pathlib,sys
p=pathlib.Path(__file__).parent;s=pathlib.Path(sys.argv[1]).read_text()
a=s.index('func (r *VolumeReader) writeAndroidSparse(');b=s.find('\nfunc ',a+1);b=len(s) if b<0 else b
t=s[a:b].replace('func (r *VolumeReader) writeAndroidSparse(','func (r *VolumeReader) writeAndroidSparseStock3796(',1)
p.joinpath('stock_oracle_test.go').write_text('package main\nimport("context";"encoding/binary";"hash/crc32";"io";"math")\n'+t+'\n')
