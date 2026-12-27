import zarr,pathlib,numpy as np,hashlib
d=pathlib.Path(__file__).parent
for arm in ['true','false']:
 for n,expected in [(1,'08e94642de7dbe9727ce1bdbcf357f9199471d27b244bfe311c0b0aeba986267'),(2,'e665f1722c9a7e08eb479af804f97fc0bae4d7fecdd3e856c2628ca8f10b58b9')]:
  x=np.asarray(zarr.open_array(str(d/'out/extracted'/f'{arm}-{n}'),mode='r')[:]);assert hashlib.sha256(x.tobytes()).hexdigest()==expected;print(arm,n,x.shape)
