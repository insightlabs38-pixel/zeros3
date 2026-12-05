from pathlib import Path
import sys, tarfile
root=Path(sys.argv[1])
def detect(b):
    if len(b) < 4096:
        return 0
    h=b[:512]
    for p in range(1,129):
        if h[p:]==h[:-p]:
            return p if memoryview(b)[p:]==memoryview(b)[:-p] else 0
    return 0
print("input\tobject_bytes\twhole_period\teligible_tar_members\tperiodic_tar_members\tfirst_member_examples\tstatus")
for name in ["lua.tar","lua-next.tar","nginx.tar","http-dense.tar","http-fast.tar","zstd-src-fragment.tar","mix-frames.tar","synthetic-repeat.tar","synthetic-unique.tar"]:
    path=root/name
    data=path.read_bytes()
    n=0
    yes=[]
    status="complete"
    try:
        with tarfile.open(path) as tf:
            for obj in tf:
                if not obj.isfile() or obj.size<4096: continue
                if obj.offset_data + obj.size > len(data): continue
                n+=1
                b=tf.extractfile(obj).read()
                if p:=detect(b): yes.append(f"{obj.name}:{p}")
    except tarfile.ReadError:
        status="fragment-complete-members-only"
    print(name,len(data),detect(data),n,len(yes),",".join(yes[:4]),status,sep="\t")
