def transform(s):
 for a,b in [('hdf5AtomicNBitProfile(f.Parameters)','hdf5NBitTreeProfile(f.Parameters)'),('hdf5AtomicNBitDecode(ctx,v,f.Parameters','hdf5RecursiveNBitDecode(ctx,v,f.Parameters'),('hdf5AtomicNBitEncode(ctx,v,f.Parameters','hdf5RecursiveNBitEncode(ctx,v,f.Parameters')]:
  assert s.count(a)==1;s=s.replace(a,b)
 return s
