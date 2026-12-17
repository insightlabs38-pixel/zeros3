"""Measure follow-up passes with actual signed CLI and an hour-long interval."""
import json
import ctypes
import os
import struct
from contextlib import contextmanager
from pathlib import Path
import shutil
import sys
import tempfile
import time

stock,trial,stores=sys.argv[1:]
stores=Path(stores)
src=Path("ma5006/check.py").read_text().split('\nwith tempfile.TemporaryDirectory(dir=stores,prefix="cli-small-merge-") as temp:')[0]
def one(old,new):
    global src
    assert src.count(old)==1
    src=src.replace(old,new)
one("binary, stores = sys.argv[1:]","binary, stores = '', stores")
one("def serve(root,cap=None):","def serve(root,cap=None, stage=0, interval='0', layout='locality'):")
one('"-maintenance-interval","0"','"-maintenance-interval",interval')
one('    with tempfile.TemporaryFile(dir=stores) as log:',
    '    if cap is not None: cmd+=["-maintenance-layout",layout,"-maintenance-max-stage-mib",str(stage)]\n    with tempfile.TemporaryFile(dir=stores) as log:')
g={"__name__":"signed_fixture","stores":stores}
exec(compile(src,"ma5006/check.py (fixture definitions)","exec"),g)

@contextmanager
def watch_pack_creations(d):
    # Only the hot tier is selected in this fixture. Receive filesystem
    # events for our scratch store, not process tracing or device counters.
    api=ctypes.CDLL(None,use_errno=True)
    api.inotify_init1.argtypes=(ctypes.c_int,)
    api.inotify_add_watch.argtypes=(ctypes.c_int,ctypes.c_char_p,ctypes.c_uint)
    created,overflow=0x00000100,0x00004000
    fd=api.inotify_init1(os.O_NONBLOCK|os.O_CLOEXEC)
    if fd<0:
        err=ctypes.get_errno()
        raise OSError(err,os.strerror(err))
    try:
        wd=api.inotify_add_watch(fd,os.fsencode(d),created)
        if wd<0:
            err=ctypes.get_errno()
            raise OSError(err,os.strerror(err))
        row=struct.Struct("=iIII")
        def drain():
            names=[]
            while True:
                try:data=os.read(fd,65536)
                except BlockingIOError:return names
                ix=0
                while ix<len(data):
                    source,mask,_,length=row.unpack_from(data,ix)
                    ix+=row.size
                    name=data[ix:ix+length].split(b"\x00",1)[0]
                    ix+=length
                    assert not mask&overflow and ix<=len(data),"inotify overflow or incomplete event"
                    if source==wd and mask&created and name.startswith(b"pack-") and name.endswith(b".tmp"):
                        names.append(name.decode("ascii"))
        yield drain
    finally:os.close(fd)

with tempfile.TemporaryDirectory(dir=stores,prefix="ma5022-runner-") as t:
    root=Path(t)
    seed=root/"seed"
    g["binary"]=stock
    bodies={}
    words="stones write extent strings mutable manifest stat release gate cache condition".split()
    for i in range(12):
        k=f"s{i:02}"
        rng=g["random"].Random(108749+i)
        b=(" ".join(rng.choices(words,k=6500))+f"\n{i}").encode()
        with g["serve"](seed) as port:
            if i==0:g["request"](port,"PUT","/b")
            g["request"](port,"PUT","/b/"+k,b)
        g["cli"](seed,"repack","-apply","-recompress","-max-source-packs","1","-json")
        bodies[k]=b
    initial=g["packs"](seed)
    assert len(initial[0])==12
    for name,binary,cap,stage,layout in (
        ("stock",stock,1,0,"locality"),
        ("candidate",trial,1,0,"locality"),
        ("explicit-stage",trial,1,1,"locality"),
        ("digest",trial,1,0,"digest"),
        ("fit-eight",trial,8,0,"locality"),
    ):
        d=root/name
        shutil.copytree(seed,d)
        g["binary"]=binary
        with g["serve"](d,cap,stage,"1h",layout) as port, watch_pack_creations(d/"tmp") as drain:
            first,rep=g["turn"](port,0)
            assert first==1 and rep.get("small_merged",0)==8,rep
            rows=[]
            deadline=time.monotonic()+3.45
            while time.monotonic()<deadline:
                data=json.loads(g["request"](port,"GET",g["admin"]))
                if not data["running"] and (not rows or rows[-1][0]!=data["passes"]):
                    rows.append((data["passes"],data.get("continued",0),
                                 data["last"].get("bytes_written",0),bool(data.get("continue_at"))))
                time.sleep(.04)
            settle=time.monotonic()+.80
            while data["running"] and time.monotonic()<settle:
                data=json.loads(g["request"](port,"GET",g["admin"]))
                time.sleep(.02)
            assert not data["running"] and rows and data["passes"]<8,rows
            if rows[-1][0]!=data["passes"]:
                rows.append((data["passes"],data.get("continued",0),
                             data["last"].get("bytes_written",0),bool(data.get("continue_at"))))
            temp_names=drain()
            assert len(temp_names)>=sum(r[2]>0 for r in rows),(temp_names,rows)
        actual=g["packs"](d)
        if cap==1:assert actual==initial,(name,"pack geometry changed",actual)
        else:assert len(actual[0])<len(initial[0])
        if name=="stock":assert rows[-1][1]>=2 and all(r[2]>0 for r in rows),rows
        if name=="candidate":assert rows==[(1,0,0,False)] and not temp_names,(rows,temp_names)
        if name=="explicit-stage":assert rows[-1][1]>=2,rows
        with g["serve"](d) as port:
            for k,v in bodies.items():assert g["request"](port,"GET","/b/"+k)==v,k
        g["cli"](d,"verify","-deep","-json")
        print(json.dumps({"arm":name,"rows_pass_continued_writer_waiting":rows,
                          "packs":len(actual[0]),"ext4_alloc":actual[1],"signed":len(bodies),"actual_hot_stage_file_creates":len(temp_names)},sort_keys=True),flush=True)
        shutil.rmtree(d)
