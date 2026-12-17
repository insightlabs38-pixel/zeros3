#!/usr/bin/env python3
"""Exercise eviction ordering on independent fake cache directories."""
import contextlib
import io
from pathlib import Path
import runpy
import shutil
import sys
import tempfile
from unittest.mock import patch

script = Path(__file__).with_name("cache-reclaim.py")
with tempfile.TemporaryDirectory() as d:
    root = Path(d) / "cache"
    sub = root / "00"
    sub.mkdir(parents=True)
    full = sub / ("0" * 64 + "-d")
    with full.open("wb") as f:
        for _ in range(34):
            f.write(b"x" * 1048576)
    small = sub / ("0" * 63 + "1-a")
    small.write_bytes(b"x" * 4096)
    link = sub / ("0" * 63 + "2-d")
    link.symlink_to(small)
    other = sub / "unrelated"
    other.write_bytes(b"keep")
    for dry in (True, False):
        command = [str(script), str(root), "--large-first", "--age-hours", "0",
                   "--min-free", str(16 << 20)]
        if dry:
            command += ["--dry-run"]
        result = io.StringIO()
        with patch.object(shutil, "disk_usage", return_value=shutil._ntuple_diskusage(1, 1, 0)), \
             patch.object(sys, "argv", command), contextlib.redirect_stdout(result):
            runpy.run_path(script, run_name="__main__")
        assert "across 1 stale entries" in result.getvalue(), result.getvalue()
        assert full.exists() == dry
        assert small.is_file() and link.is_symlink() and other.read_bytes() == b"keep"
print("Dry run and real fake-cache eviction preserve small, symlink and unrelated files.")
