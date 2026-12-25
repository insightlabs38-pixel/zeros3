"""Only official pinned local package, owned scratch fixture; no install or network."""
import base64,hashlib,json,pathlib,subprocess,tarfile,tempfile,os,sys, shutil
here=pathlib.Path(__file__).parent
corpus=pathlib.Path('/tmp/zs-ts528-corpus')
versions=['2.0.9','2.1.4','3.9.10','4.0.8','4.3.3']
for version in versions:
    tar=corpus/(version+'.tgz')
    expected=json.loads((corpus/(version+'.json')).read_text())['dist']['integrity']
    assert expected=='sha512-'+base64.b64encode(hashlib.sha512(tar.read_bytes()).digest()).decode()
    with tempfile.TemporaryDirectory(prefix='zs622_ts_',dir='/tmp') as tmp:
        root=pathlib.Path(tmp)
        pkg=root/'package'
        pkg.mkdir()
        file_count=0
        with tarfile.open(tar,'r:gz') as tf:
            for member in tf:
                p=pathlib.PurePosixPath(member.name)
                if not member.isfile(): continue
                assert p.parts[0]=='package' and all(x not in ('..','') for x in p.parts)
                dest=root.joinpath(*p.parts)
                assert dest.is_relative_to(pkg)
                dest.parent.mkdir(parents=True,exist_ok=True)
                src=tf.extractfile(member);assert src is not None
                with src,dest.open('wb') as f:shutil.copyfileobj(src,f)
                assert dest.stat().st_size==member.size
                file_count+=1
        project=root/'example.ts'
        project.write_text('interface Row { value: number }\nfunction add(x: Row[]): number { return x.reduce((a,b)=>a+b.value,0); }\nconst values: Row[] = [{value:1},{value:2}];\nconst total: number = add(values);\n')
        for mode,lib in [('train','es5,dom'),('holdout-small','es5'),('holdout-wide','es2015,dom'),('holdout-default',None)]:
            trace=here/('trace-'+version+'-'+mode+'.json')
            if trace.exists(): raise RuntimeError('refuse to overwrite receipt')
            env=dict(os.environ,TS622_PACKAGE=str(pkg),TS622_TRACE=str(trace))
            args=['node','--require',str(here/'trace.js'),str(pkg/'lib/tsc.js'),'--noEmit','--target','ES5']
            if lib:args+=['--lib',lib]
            run=subprocess.run(args+[str(project)],cwd=root,env=env,text=True,capture_output=True,timeout=30)
            events=json.loads(trace.read_text()) if trace.exists() else []
            result={'version':version,'mode':mode,'lib':lib,'status':run.returncode,'files_installed_locally':file_count,'events':events,'stdout':run.stdout,'stderr':run.stderr}
            (here/('receipt-'+version+'-'+mode+'.json')).write_text(json.dumps(result,indent=2)+'\n')
            print(version,mode,run.returncode,len(events),sum(x['bytes'] for x in events),flush=True)
