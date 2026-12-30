import pathlib,urllib.request,hashlib,json,sys
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);repo='HDFGroup/hdf5';ref='0419178bd240309d97c35796720984a731d0feab'
known=[
 ('test/testfiles/deflate.h5','2f62e2599eee6a832a07f6048b0daba59bd8cf08'),
 ('test/testfiles/test_filters_be.h5','c4c127b340ed25ecfb773ff6bbb35492cf8424a5'),
 ('test/testfiles/test_filters_le.h5','ff8b846a5385ba2aa300322dc2612cce342be196'),
 ('tools/test/testfiles/h5repack_deflate.h5','4988491d0d2ee6239a1317008e95ad85d6d412fb'),
 ('tools/test/testfiles/h5repack_fletcher.h5','16ca4ef8d51bcedf03c9586f024487d87e91e1a0'),
 ('tools/test/testfiles/h5repack_filters.h5','eabade8a35911eaaec4e4aed8dc9699a23a56c01'),
 ('tools/test/testfiles/h5repack_shuffle.h5','c14e2cb52796699663c13cd8c699fc4eb001a61f'),
 ('tools/test/testfiles/h5repack_nbit.h5','ac71bee097b206e0b7bf98649cd6126fcbd0322d'),
 ('tools/test/testfiles/h5repack_soffset.h5','2acd867fbbbb09d533ead637fcc7d28b48123902'),
 ('tools/test/testfiles/h5stat_filters.h5','23d68a9b72b9bcf84799697846909d37086aae54')]
rows=[]
for p,h in known:
 f=root/pathlib.Path(p).name
 if not f.exists():f.write_bytes(urllib.request.urlopen(f'https://raw.githubusercontent.com/{repo}/{ref}/{p}',timeout=30).read())
 b=f.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==h;rows.append(dict(repo=repo,ref=ref,path=p,file=f.name,blob=h,sha=hashlib.sha256(b).hexdigest(),size=len(b)))
print(json.dumps(rows,separators=(',',':')))
