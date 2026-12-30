import pathlib,sys,hashlib,lzma,json
base=pathlib.Path(__file__).parent;z=(base/'fixtures/multi-clone-src-v4.8.2.stream.xz').read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest()
assert hashlib.sha1(b'blob '+str(len(z)).encode()+b'\0'+z).hexdigest()=='34c14ed596f8b31948b4f3606a7ae79df85d2a1f'
assert sha(z)=='cf15c61cf823e530dc994f83921638c2998ace3739d1fe2ec0daaad9b1a396e6';raw=lzma.decompress(z);assert sha(raw)=='287e316e554a0199c22aaf11d5951e4b1a367519b50c447f4a9e7f30c3e07129'
pathlib.Path(sys.argv[1]).write_bytes(raw);print(json.dumps(dict(url='https://raw.githubusercontent.com/kdave/btrfs-progs/v6.14/tests/misc-tests/016-send-clone-src/multi-clone-src-v4.8.2.stream.xz',treeSHA='5ad147c9ec00e657393c85b195c9bcc0f4c35a54',blobSHA='34c14ed596f8b31948b4f3606a7ae79df85d2a1f',compressedSHA=sha(z),compressedBytes=len(z),streamSHA=sha(raw),streamBytes=len(raw)),separators=(',',':')))
