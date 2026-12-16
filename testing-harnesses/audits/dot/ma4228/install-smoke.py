from pathlib import Path
from runpy import run_path
import tempfile
install=run_path(str(Path(__file__).with_name("restore.py")))["install_if_absent"]
with tempfile.TemporaryDirectory(prefix="ma4228-install-test-",dir="/tmp") as tmp:
    base=Path(tmp)
    install.__globals__["root"]=base
    src,dst=base/"source",base/"generated/go-input"
    src.write_bytes(b"exact test input")
    assert install(src,dst)=="restored"
    assert dst.read_bytes()==src.read_bytes()
    assert install(src,dst)=="already exact"
    dst.write_bytes(b"changed")
    try:install(src,dst)
    except RuntimeError:pass
    else:raise AssertionError("existing data was unexpectedly accepted")
    assert dst.read_bytes()==b"changed"
    dangling=base/"dangling"
    dangling.symlink_to(base/"absent")
    try:install(src,dangling)
    except RuntimeError:pass
    else:raise AssertionError("existing symlink was unexpectedly accepted")
    assert dangling.is_symlink()
print("Four install protections verified; working source was not modified.")
