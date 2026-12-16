#!/usr/bin/env python3
"""Emit function-level pprof tables, not paths, profiles, timestamps or IDs."""
from pathlib import Path
import re
import sys
p=Path(sys.argv[1])
for scope in ("direct","serialized"):
    for metric in ("alloc_objects","alloc_space"):
        path=p/f"{scope}-{metric}.log"
        raw=path.read_text()
        assert re.search(rf"^Type:\s*{metric}\s*$",raw,re.M),path
        lines=raw.splitlines()
        index=next(i for i,l in enumerate(lines) if re.match(r"^\s*flat\s+flat%\s+sum%\s+cum\s+cum%\s*$",l))
        caption=next(l.strip() for l in lines if l.lstrip().startswith("Showing nodes accounting for"))
        rows=lines[index+1:]
        assert rows
        assert all(re.fullmatch(r"\s+\S+\s+[\d.]+%\s+[\d.]+%\s+\S+\s+[\d.]+%\s+[\w.()/\[\]*·~$-]+(?:\s+\(inline\))?\s*",l) for l in rows), path
        assert all(not re.search(r"\s(?:/|[A-Za-z]:\\)",l) for l in rows)
        print(scope,metric)
        print(caption)
        print(lines[index])
        print("\n".join(rows))
