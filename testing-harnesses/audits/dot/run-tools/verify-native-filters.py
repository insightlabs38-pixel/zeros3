#!/usr/bin/env python3
"""Lint literal native test selectors before a compiler run."""
from pathlib import Path
import argparse
import re

p=argparse.ArgumentParser(description=__doc__)
p.add_argument("stages",nargs="+")
p.add_argument("--override",help="validate a proposed / historical Go -run regex instead")
p.add_argument("--owner",type=Path,default=Path("ma3382/upstream"))
p.add_argument("--owned-count",type=int)
a=p.parse_args()
names=re.compile(r"(?m)^func\s+(Test[A-Z]\w*)\s*\(")
official=set()
for f in a.owner.glob("zeros3*_test.go"):
    official.update(names.findall(f.read_text()))
for d in a.stages:
    if not re.fullmatch(r"ma[0-9]+",d):p.error(f"invalid stage: {d}")
    root=Path(d)
    if root.is_symlink():p.error(f"linked stage: {d}")
    fixture=root/(d+"_test.go")
    if not fixture.is_file() or fixture.is_symlink():p.error(f"missing local witness: {d}")
    test_names=set(names.findall(fixture.read_text()))
    run=(root/"run.sh").read_text()
    pattern=a.override
    if pattern is None:
        literals=re.findall(r"(?m)^(?:targets|runtime)='([^'\n]+)'\s*$",run)
        if len(literals)!=1:p.error(f"{d}: not a single literal selector; pass --override")
        pattern=literals[0]
    if re.search(r"\$\{?\w|/",pattern):
        p.error(f"{d}: expanded or subtest selector needs separate validation")
    try:
        rg=re.compile(pattern)
    except re.error as e:
        p.error(f"{d}: invalid selector: {e}")
    local=sorted(x for x in test_names if rg.search(x))
    extra=sorted(x for x in official if rg.search(x) and x not in test_names)
    if not local or (a.owned_count is not None and len(local)!=a.owned_count):
        p.error(f"{d}: {len(local)} local witness test(s), found {local}")
    print(f"{d}: {len(local)} local and {len(extra)} owner runtime witnesses: {', '.join(local+extra)}")
