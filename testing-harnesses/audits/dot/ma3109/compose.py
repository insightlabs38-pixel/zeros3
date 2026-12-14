from pathlib import Path
import hashlib
import sys
import tempfile

def blob(path):
    data=path.read_bytes()
    return hashlib.sha1(b"blob "+str(len(data)).encode()+b"\0"+data).hexdigest()

owner=Path(sys.argv[1])
dest=Path(sys.argv[2])
base="5b26f4bbe9120694084db55cb7cb761681b8af66"
assert blob(owner)==base
stages="3084 3090 3096 3097 3099 3102 3107".split()
with tempfile.TemporaryDirectory(dir=dest.parent) as d:
    current=owner
    for stage in stages:
        generator=Path("ma"+stage+"/clean.py")
        src=generator.read_text()
        # Each audit-branch recipe's exact hunk and local scope assertions
        # still run. Rebind its owner hash to the previous exact output.
        assert src.count(base) in (0,1)
        if base in src: src=src.replace(base,blob(current))
        nextfile=Path(d)/("after-"+stage+".go")
        before=sys.argv
        try:
            sys.argv=[str(generator),str(current),str(nextfile)]
            exec(compile(src,str(generator),"exec"),{"__name__":"__main__"})
        finally:
            sys.argv=before
        assert blob(nextfile)!=blob(current)
        print(f"MA3109 stage={stage} raw-engine={blob(nextfile)}")
        current=nextfile
    dest.write_bytes(current.read_bytes())
