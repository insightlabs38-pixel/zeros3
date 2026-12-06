from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
dst.mkdir(parents=True,exist_ok=True)
for path in sorted(src.glob("*.log")):
    name=path.stem
    lines=path.read_text().splitlines(keepends=True)
    if not lines or not lines[0].startswith("PAIR\t"):
        (dst/path.name).write_text(''.join(lines))
        continue
    suite="bench" if name.startswith("cpu-") else "ablation"
    data={}
    for line in lines:
        if line.startswith("PAIR\t"):
            _, mode, cohort=line.strip().split('\t')
            assert name.endswith('-'+mode)
            key=f"{suite}-{mode}-{cohort}.log"
            assert key not in data
            data[key]=[]
        else:
            data[key].append(line)
    for key,txt in data.items():
        (dst/key).write_text(''.join(txt))
