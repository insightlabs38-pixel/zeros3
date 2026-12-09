#!/usr/bin/env python3
"""F25B validation fetch: the families of frozen_validation.py (unchanged), mapped onto fetch25/fetch25b fetchers.
usage: python3 -I fetchval.py OUT family..."""
import os, sys
sys.argv, ARGS = sys.argv[:2], sys.argv[2:]
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import fetch25b as B, frozen_validation as V
F = B.F
PRED = {"sdist .tar.gz": lambda f: f.endswith(".tar.gz"),
        "cp311-cp311-manylinux*x86_64 wheel": lambda f: "cp311-cp311-manylinux" in f and "x86_64" in f and f.endswith(".whl")}
for n in ARGS:
    spec = V.VALIDATION[n]
    if spec[0] == "files":
        F.FAM[n] = spec; F.run(n)
    else:
        if spec[0] == "pypi_files":
            spec = spec[:3] + (PRED[spec[3]],) + spec[4:]
        B.FAM[n] = spec; B.run(n)
