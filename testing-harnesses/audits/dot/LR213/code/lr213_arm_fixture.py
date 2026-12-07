#!/usr/bin/env python3
"""Generate/build benign local Go release fixtures, without executing them."""
import os
from pathlib import Path
import subprocess
import sys

go=sys.argv[1]
base=Path(sys.argv[2])
for rev in range(3):
    root=base/f"r{rev}"
    root.mkdir(parents=True,exist_ok=True)
    (root/"go.mod").write_text("module lr213fixture\n\ngo 1.22\n")
    parts=["package main\nimport (\"fmt\";\"os\")\n", "//go:noinline\nfunc aaGrow(n uint64) uint64 {\n"]
    for k in range((2,230,301)[rev]):
        parts.append(f" n = (n*{3+2*(k%65)} + {k+15}) ^ (n >> {1+k%18})\n")
    parts.append("return n\n}\n")
    for k in range(100):
        b=((k+5)%100)
        parts.append(f"//go:noinline\nfunc f{k:03}(n uint64) uint64 {{ return n*{2*k+7} ^ (n >> {1+k%10}) }}\n")
        parts.append(f"//go:noinline\nfunc g{k:03}(n uint64) uint64 {{ return f{k:03}(n)+f{b:03}(n+11) }}\n")
    parts.append("func main() {\n n:=aaGrow(uint64(len(os.Args)))\n")
    for k in range(100): parts.append(f" n ^= g{k:03}(n+{k*17})\n")
    parts.append("fmt.Println(n)\n}\n")
    (root/"main.go").write_text("".join(parts))
    for arch in ("arm64", "amd64"):
        env=os.environ.copy()
        env.update(GOOS="linux",GOARCH=arch,CGO_ENABLED="0",GOTOOLCHAIN="local",GOPROXY="off")
        subprocess.run([go,"build","-trimpath","-ldflags=-w","-o",str(root/f"fixture-{arch}"),"."],
                       cwd=root, env=env,check=True)
