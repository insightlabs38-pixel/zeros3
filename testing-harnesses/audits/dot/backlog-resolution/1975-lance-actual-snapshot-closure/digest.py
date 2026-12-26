import hashlib,struct
def digest(t):
 t=t.sort_by([('id','ascending')]).combine_chunks()
 h=hashlib.sha256();h.update(str(t.schema).encode())
 for x in t.to_batches(max_chunksize=1024):
  for c in x.columns:
   for v in c.to_pylist():
    if isinstance(v,bytes):h.update(b'b'+struct.pack('<Q',len(v))+v)
    elif isinstance(v,list):h.update(b'v'+struct.pack('<Q',len(v))+struct.pack('<'+'f'*len(v),*v))
    elif isinstance(v,int):h.update(b'i'+struct.pack('<q',v))
    elif v is None:h.update(b'n')
    else:raise ValueError(type(v))
 return h.hexdigest()
