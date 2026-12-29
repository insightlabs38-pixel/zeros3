"""Read-only SQLite reference VFS serving only explicit immutable bytes. No host file opens."""
import ctypes as C,ctypes.util,os,time
L=C.CDLL(ctypes.util.find_library('sqlite3'))
I=C.c_int;P=C.c_void_p;S=C.c_char_p;Q=C.c_longlong
F=C.CFUNCTYPE
class IOMethods(C.Structure):
 _fields_=[('iVersion',I)]+[(n,P)for n in ('xClose','xRead','xWrite','xTruncate','xSync','xFileSize','xLock','xUnlock','xCheckReservedLock','xFileControl','xSectorSize','xDeviceCharacteristics','xShmMap','xShmLock','xShmBarrier','xShmUnmap','xFetch','xUnfetch')]
class VFS(C.Structure):
 _fields_=[('iVersion',I),('szOsFile',I),('mxPathname',I),('pNext',P),('zName',S),('pAppData',P)]+[(n,P)for n in ('xOpen','xDelete','xAccess','xFullPathname','xDlOpen','xDlError','xDlSym','xDlClose','xRandomness','xSleep','xCurrentTime','xGetLastError','xCurrentTimeInt64','xSetSystemCall','xGetSystemCall','xNextSystemCall')]
L.sqlite3_vfs_register.argtypes=[C.POINTER(VFS),I];L.sqlite3_vfs_register.restype=I
L.sqlite3_vfs_unregister.argtypes=[C.POINTER(VFS)];L.sqlite3_vfs_unregister.restype=I
L.sqlite3_open_v2.argtypes=[S,C.POINTER(P),I,S];L.sqlite3_open_v2.restype=I
CB=F(I,P,I,C.POINTER(S),C.POINTER(S))
L.sqlite3_exec.argtypes=[P,S,CB,P,C.POINTER(P)];L.sqlite3_exec.restype=I
L.sqlite3_errmsg.argtypes=[P];L.sqlite3_errmsg.restype=S
L.sqlite3_close.argtypes=[P];L.sqlite3_close.restype=I
L.sqlite3_free.argtypes=[P];L.sqlite3_free.restype=None
L.sqlite3_libversion.restype=S
def version():return L.sqlite3_libversion().decode()
def query(size,sql,read):
 """read(offset,length) is the only data source; return exact rows and read trace."""
 keep=[];trace=[];errors=[]
 def setcb(obj,n,sig,fn):
  p=F(*sig)(fn);keep.append(p);setattr(obj,n,C.cast(p,P).value)
 io=IOMethods();io.iVersion=1
 def xread(f,d,n,off):
  try:
   trace.append((off,off+n));assert 0<=off and 0<=n
   if off+n>size:
    C.memset(d,0,n);k=max(0,size-off)
    if k:
     b=read(off,k);assert len(b)==k;C.memmove(d,b,k)
    return 522
   b=read(off,n);assert len(b)==n;C.memmove(d,b,n);return 0
  except Exception as e:
   errors.append(str(e));C.memset(d,0,n);return 266
 def filesize(f,out):out[0]=size;return 0
 def reserved(f,out):out[0]=0;return 0
 setcb(io,'xClose',(I,P),lambda f:0)
 setcb(io,'xRead',(I,P,P,I,Q),xread)
 setcb(io,'xWrite',(I,P,P,I,Q),lambda *a:8)
 setcb(io,'xTruncate',(I,P,Q),lambda *a:8)
 setcb(io,'xSync',(I,P,I),lambda *a:8)
 setcb(io,'xFileSize',(I,P,C.POINTER(Q)),filesize)
 setcb(io,'xLock',(I,P,I),lambda *a:0)
 setcb(io,'xUnlock',(I,P,I),lambda *a:0)
 setcb(io,'xCheckReservedLock',(I,P,C.POINTER(I)),reserved)
 setcb(io,'xFileControl',(I,P,I,P),lambda *a:12)
 setcb(io,'xSectorSize',(I,P),lambda f:4096)
 setcb(io,'xDeviceCharacteristics',(I,P),lambda f:0x2000)
 v=VFS();v.iVersion=1;v.szOsFile=C.sizeof(P);v.mxPathname=128;v.zName=b'dotproof'
 def xopen(vfs,name,file,flags,out):
  C.cast(file,C.POINTER(P))[0]=None
  if not name or name not in (b'/fixture.db',b'fixture.db') or not flags&0x100 or not flags&1 or flags&6:return 14
  C.cast(file,C.POINTER(P))[0]=C.addressof(io)
  if out:out[0]=1
  return 0
 def access(vfs,name,flags,out):
  out[0]=int(name in (b'/fixture.db',b'fixture.db') and flags==0);return 0
 def fullname(vfs,name,n,out):
  if name not in (b'fixture.db',b'/fixture.db') or n<12:return 14
  C.memmove(out,b'/fixture.db\0',12);return 0
 def random(vfs,n,out):C.memmove(out,os.urandom(n),n);return n
 def sleep(vfs,n):time.sleep(n/1e6);return n
 def current(vfs,out):out[0]=2440587.5+time.time()/86400;return 0
 setcb(v,'xOpen',(I,P,S,P,I,C.POINTER(I)),xopen)
 setcb(v,'xDelete',(I,P,S,I),lambda *a:8)
 setcb(v,'xAccess',(I,P,S,I,C.POINTER(I)),access)
 setcb(v,'xFullPathname',(I,P,S,I,P),fullname)
 setcb(v,'xRandomness',(I,P,I,P),random)
 setcb(v,'xSleep',(I,P,I),sleep)
 setcb(v,'xCurrentTime',(I,P,C.POINTER(C.c_double)),current)
 setcb(v,'xGetLastError',(I,P,I,P),lambda *a:0)
 assert L.sqlite3_vfs_register(C.byref(v),0)==0
 db=P();rows=[]
 @CB
 def row(ctx,n,argv,names):
  rows.append([None if argv[i]is None else argv[i].decode('utf-8') for i in range(n)]);return 0
 def execute(statement):
  err=P();code=L.sqlite3_exec(db,statement.encode(),row,None,C.byref(err))
  if code:
   message=L.sqlite3_errmsg(db).decode()
   if err.value:L.sqlite3_free(err)
   raise IOError((code,message,errors))
 try:
  code=L.sqlite3_open_v2(b'fixture.db',C.byref(db),1,b'dotproof')
  if code:raise IOError(('open',code,L.sqlite3_errmsg(db).decode() if db else 'none',errors))
  execute('PRAGMA query_only=ON; PRAGMA temp_store=MEMORY; PRAGMA mmap_size=0; PRAGMA cache_size=-64;')
  rows.clear();execute(sql)
  assert not errors
  return rows,trace
 finally:
  if db.value:assert L.sqlite3_close(db)==0
  assert L.sqlite3_vfs_unregister(C.byref(v))==0
