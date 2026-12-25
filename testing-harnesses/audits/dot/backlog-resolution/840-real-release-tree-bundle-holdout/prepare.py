import hashlib,pathlib,sys,tarfile
work,out=map(pathlib.Path,sys.argv[1:])
expected={'1.5.5':'9c4396cc829cfae319a6e2615202e82aad41372073482fce286fac78646d3ee4','1.5.6':'8c29e06cf42aacc1eafc4077ae2ec6c6fcb96a626157e0593d5e82a34fd403c1','1.5.7':'eb33e51f49a15e023950cd7825ca74a4a2b43db8354825ac24fc1b7ee09e6fa3'}
for version,digest in expected.items():
 p=work/'elf116-corpus'/f'zstd-{version}.tar.gz'
 assert hashlib.sha256(p.read_bytes()).hexdigest()==digest
 with tarfile.open(p) as f:f.extractall(out,filter='data')
 assert (out/f'zstd-{version}').is_dir()
