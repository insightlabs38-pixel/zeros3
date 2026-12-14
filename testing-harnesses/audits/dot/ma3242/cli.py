import hashlib,json,subprocess,sys
stock,candidate,fixture=sys.argv[1:]
scopes=[[],["-bucket","b"],["-bucket","b","-prefix","p/"],["-bucket","b","-key","history"],
        ["-bucket","empty"],["-bucket","missing"],["-bucket","other","-key","p/k00000"]]
for args in scopes+[["-bucket","b","-prefix","p/","TEXT"]]:
    text=bool(args and args[-1]=="TEXT")
    call=["stats","-store",fixture]+(args[:-1] if text else ["-json"]+args)
    a=subprocess.run([stock,*call],check=True,capture_output=True)
    b=subprocess.run([candidate,*call],check=True,capture_output=True)
    assert a.stdout==b.stdout and a.stderr==b.stderr,(args,len(a.stdout),len(b.stdout),a.stderr,b.stderr)
    if not text:json.loads(a.stdout)
    print(f"MA3242 exact CLI scope={args!r} bytes={len(a.stdout)} sha256={hashlib.sha256(a.stdout).hexdigest()}")
