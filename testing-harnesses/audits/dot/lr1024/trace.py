#!/usr/bin/env python3
"""PyArrow file-interface traces; signed/HTTP/device paths are not involved."""
import hashlib
import io
import json
from pathlib import Path
import struct
import subprocess
import sys
import tempfile
import zipfile

root=Path(__file__).resolve().parent.parent

class Traced(io.BytesIO):
    def __init__(self,b):
        super().__init__(b)
        self.fetches=[]
    def read(self,n=-1):
        at=self.tell()
        b=super().read(n)
        if b:
            self.fetches.append((at,len(b)))
        return b
    def readinto(self,b):
        at=self.tell()
        n=super().readinto(b)
        if n:
            self.fetches.append((at,n))
        return n

def sha(p):
    with p.open("rb") as f:
        return hashlib.file_digest(f,"sha256").hexdigest()

def fixture_data():
    for stage in ("ma4110","ma4162","ma4204"):
        d=root/stage
        for m in json.loads((d/"manifest.json").read_text()):
            if not m["file"].endswith(".parquet"):
                continue
            p=d/"data"/m["file"]
            assert p.stat().st_size==m["size"] and sha(p)==m["sha256"]
            yield stage,p,p.read_bytes()

def run(tmp):
    m=json.loads((root/"lr1024/reader.json").read_text())
    w=tmp/m["filename"]
    subprocess.run(["curl","-fsSL","--max-time","45","--max-filesize",str(m["size"]),m["url"],"-o",str(w)],check=True)
    assert w.stat().st_size==m["size"] and sha(w)==m["sha256"]
    with zipfile.ZipFile(w) as z:
        assert sum(x.file_size for x in z.infolist()) < 260_000_000
        assert all(not Path(x.filename).is_absolute() and ".." not in Path(x.filename).parts for x in z.infolist())
        z.extractall(tmp/"wheel")
    sys.path.insert(0,str(tmp/"wheel"))
    import pyarrow as pa
    import pyarrow.parquet as pq
    assert pa.__version__==m["version"]
    pa.set_cpu_count(1)
    pa.set_io_thread_count(1)
    for stage,path,raw in fixture_data():
        assert raw[:4]==raw[-4:]==b"PAR1"
        foot_len,=struct.unpack("<I",raw[-8:-4])
        foot_at=len(raw)-8-foot_len
        assert 4<=foot_at<len(raw)-8
        with pq.ParquetFile(path,pre_buffer=False) as base:
            names=base.schema_arrow.names
            expected=(base.metadata.num_rows,base.metadata.num_columns,base.metadata.num_row_groups,
                      base.metadata.serialized_size)
            assert expected[-1]==foot_len
            for pre in (False,True):
                for action,columns in (("metadata",[]),("first",names[:1]),("ends",list(dict.fromkeys((names[0],names[-1]))))):
                    tracked=Traced(raw)
                    with pa.PythonFile(tracked,mode="r") as f, pq.ParquetFile(f,pre_buffer=pre) as reader:
                        mid=len(tracked.fetches)
                        observed=(reader.metadata.num_rows,reader.metadata.num_columns,reader.metadata.num_row_groups,
                                  reader.metadata.serialized_size)
                        assert observed==expected and reader.schema_arrow.equals(base.schema_arrow,check_metadata=True)
                        if columns:
                            a=reader.read(columns=columns,use_threads=False)
                            b=base.read(columns=columns,use_threads=False)
                            assert a.equals(b,check_metadata=True)
                        first=tracked.fetches[:mid]
                        later=tracked.fetches[mid:]
                        assert first and all(0<=o<=len(raw)-n and n>0 for o,n in first+later)
                        ints=sorted((max(o,foot_at),o+n) for o,n in first if o+n>foot_at)
                        covered=foot_at
                        for s,e in ints:
                            assert s<=covered
                            covered=max(covered,e)
                        assert covered==len(raw)
                        print(json.dumps(dict(stage=stage,fixture=path.name,pre_buffer=pre,action=action,columns=columns,
                          extents_open=first,extents_query=later,footer=foot_len+8,object_size=len(raw),
                          open_bytes=sum(n for _,n in first),query_bytes=sum(n for _,n in later),result_exact=True)))
if __name__=="__main__":
    with tempfile.TemporaryDirectory(prefix="lr1024-arrow-",dir="/tmp") as t:
        run(Path(t))
