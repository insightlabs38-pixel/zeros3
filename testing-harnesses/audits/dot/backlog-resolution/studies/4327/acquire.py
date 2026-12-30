import pathlib,sys,urllib.request,hashlib,zipfile
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
items=[('pymseed','a629be73e32bd3fdb7a16fee86be87456a8348998bd0c2d5e2dd313f4ab1613c','https://files.pythonhosted.org/packages/41/79/43562f6a90bbedb1b87c84446b8e98df6ff3176dc785def308b4f80f8ae0/pymseed-1.1.0-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl'),('simplemseed','7fe519b8c2f0049a66442e2ed00795032fe9f306616df7e77ef41cdae6f946f9','https://files.pythonhosted.org/packages/2c/43/f0638f25176c79cac0b8ad320edffac6ac552005314db18949d0fe069a53/simplemseed-1.0.2-py3-none-any.whl')]
for name,sha,url in items:
    p=root/url.split('/')[-1]
    if not p.is_file():p.write_bytes(urllib.request.urlopen(url,timeout=30).read())
    assert hashlib.sha256(p.read_bytes()).hexdigest()==sha
    target=root/'vendor';target.mkdir(exist_ok=True)
    with zipfile.ZipFile(p) as z:z.extractall(target)
    print(name,sha,p.stat().st_size,p.name)
