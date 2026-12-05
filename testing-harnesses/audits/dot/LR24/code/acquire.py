import argparse, hashlib, json, pathlib, subprocess

p = argparse.ArgumentParser()
p.add_argument("manifest", type=pathlib.Path)
p.add_argument("output", type=pathlib.Path)
a = p.parse_args()
a.output.mkdir(parents=True, exist_ok=True)
for x in json.loads(a.manifest.read_text()):
    o = a.output / x["Name"]
    if not o.exists():
        tmp = o.with_suffix(".part")
        subprocess.run(["curl", "--retry", "2", "-fLsS", "--max-time", "60", x["URL"], "-o", tmp], check=True)
        if hashlib.sha256(tmp.read_bytes()).hexdigest() != x["SHA256"]:
            raise ValueError(x["Name"])
        tmp.rename(o)
    if hashlib.sha256(o.read_bytes()).hexdigest() != x["SHA256"]:
        raise ValueError(x["Name"])
(a.output / "manifest.json").write_text(a.manifest.read_text())
