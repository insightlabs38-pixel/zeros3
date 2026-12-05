from pathlib import Path
import hashlib, json, os, subprocess, sys
out=Path(sys.argv[1]).resolve()
out.mkdir(parents=True,exist_ok=True)
rows=[]
def add(name,p,supported=True):
    rows.append({'name':name,'path':p.name,'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'supported':supported})
for version in [1,2]:
    src=out/('src'+str(version))
    src.mkdir(exist_ok=True)
    (src/'go.mod').write_text('module ma69fixture\n\ngo 1.27\n')
    main=['package main','import ("fmt"; "os")']
    n=900
    for i in range(n):
        main.extend(['//go:noinline',f'func f{i:04d}(x uint64) uint64 {{',
                     f' y := (x+{29*i+11}) ^ (x << {i%11+1})'])
        if version==2 and i<98:
            main.append(f' for j:=0; j<{i%11+2}; j++ {{ y ^= (y >> 9) + uint64(j)*{i*333+1} }}')
        main.extend([f' return y*{i*389+911}', '}'])
    main.extend(['var table = []func(uint64) uint64{'+','.join(f'f{i:04d}' for i in range(n))+'}',
          'func main() { x := uint64(len(os.Args)); for _, fn := range table {x = fn(x)}; fmt.Println(x) }'])
    (src/'main.go').write_text('\n'.join(main)+'\n')
    for goos,arch,stripped in [('linux','amd64',False),('linux','amd64',True),('windows','amd64',False),('windows','amd64',True)]+([('linux','arm64',True)] if version==1 else []):
        key=f'{goos}-{arch}-v{version}-'+('stripped' if stripped else 'linked')
        env={**os.environ,'GOOS':goos,'GOARCH':arch,'CGO_ENABLED':'0','GOTOOLCHAIN':'local'}
        p=out/(key+'.bin')
        cmd=['go','build','-trimpath','-buildvcs=false','-ldflags='+('-s -w -buildid=' if stripped else '-w -buildid='),'-o',str(p),'.']
        subprocess.run(cmd,cwd=src,env=env,check=True)
        add(key,p,arch=='amd64')
gofmt=Path(sys.argv[2]).resolve()
p=out/'gofmt-holdout.bin'
p.write_bytes(gofmt.read_bytes());add('gofmt-holdout',p)
(out/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
for r in rows:print(r['name'],r['bytes'],r['sha256'])
