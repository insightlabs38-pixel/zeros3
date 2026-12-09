"""Owned ext4 compatibility control: a live legacy writer never takes flock."""
import errno
import fcntl
import os
from pathlib import Path
import subprocess
import sys
import tempfile
BYTES=2<<20

def writer(root, take_lock):
    stage=root/"reserve.tmp"
    with stage.open("w+b") as f:
        if take_lock:
            fcntl.flock(f,fcntl.LOCK_EX)
        f.write(bytes(BYTES))
        f.flush()
        os.fsync(f.fileno())
        print("ready",os.fstat(f.fileno()).st_blocks*512,flush=True)
        if sys.stdin.readline().strip()!="check":
            raise ValueError("missing check barrier")
        st=os.fstat(f.fileno())
        print("held",st.st_nlink,st.st_blocks*512,flush=True)
        try:
            stage.rename(root/"reserve")
            print("published",flush=True)
        except FileNotFoundError:
            print("stage-missing",flush=True)

def qualified_reclaim(stage):
    with stage.open("rb") as f:
        try:
            fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB)
        except OSError as e:
            if e.errno in (errno.EAGAIN,errno.EWOULDBLOCK):
                return False
            raise
        if not os.path.samestat(os.fstat(f.fileno()),stage.lstat()):
            return False
        stage.unlink()
        return True

def run():
    for locked in (False,True):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d)
            p=subprocess.Popen([sys.executable,__file__,"child",d,str(int(locked))],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True)
            try:
                assert p.stdout.readline().strip()==f"ready {BYTES}"
                result=qualified_reclaim(root/"reserve.tmp")
                assert result is (not locked)
                raw,_=p.communicate("check\n",timeout=5)
                out=raw.splitlines()
                assert p.returncode==0
                assert out==([f"held 1 {BYTES}","published"] if locked else [f"held 0 {BYTES}","stage-missing"]),out
                assert (root/"reserve").is_file() is locked
                print("legacy" if not locked else "cooperating","reclaim",result,*out,sep=" | ")
            finally:
                if p.poll() is None:
                    p.kill()
                    p.wait()
                p.stdin.close()
                p.stdout.close()

if __name__=="__main__":
    if sys.argv[1:2]==["child"]:
        writer(Path(sys.argv[2]),sys.argv[3]=="1")
    else:
        run()
