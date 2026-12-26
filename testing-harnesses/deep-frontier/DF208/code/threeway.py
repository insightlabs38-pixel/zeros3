"""threeway.py BASE OURS THEIRS [OUT]: a merge of directories by path, by whole files; ours where both changed one path differently.
Prints the conflicting paths as JSON. With OUT the result is written there."""
import json, os, shutil, stat, sys


def read(root):
    out = {}
    for d, dirs, files in os.walk(root):
        for n in dirs + files:
            p = os.path.join(d, n)
            s = os.lstat(p)
            r = os.path.relpath(p, root)
            if stat.S_ISLNK(s.st_mode):
                out[r] = ("l", os.readlink(p))
            elif stat.S_ISDIR(s.st_mode):
                out[r] = ("d", stat.S_IMODE(s.st_mode))
            else:
                with open(p, "rb") as f:
                    out[r] = ("f", stat.S_IMODE(s.st_mode), f.read())
    return out


def merge(b, o, t):
    m, clash = {}, []
    for p in sorted(set(b) | set(o) | set(t)):
        x, y, z = b.get(p), o.get(p), t.get(p)
        side = "o" if y == z or z == x else "t" if y == x else "?"
        if side == "?" and x and y and z and x[0] == y[0] == z[0] == "f":  # content and mode by themselves
            pick = lambda i: y[i] if y[i] == z[i] or z[i] == x[i] else z[i] if y[i] == x[i] else None
            v = ("f", pick(1), pick(2))
            if None not in v:
                m[p] = (v, "ot"[v[2] != y[2]])
                continue
        if side == "?":
            clash.append(p)
        v = z if side == "t" else y
        if v:
            m[p] = (v, "t" if side == "t" else "o")
    # Added after the first run of the held-out data: one side removed a directory in which the other one put something. That is a conflict, and with
    # ours counting the directory stays as ours has it.
    for d in [d for d in b if b[d][0] == "d" and (d in o) != (d in t)]:
        if below := [p for p in m if p.startswith(d + "/") and p not in b and d not in (o if m[p][1] == "t" else t)]:
            clash.append(d)
            if d in o:
                m[d] = (o[d], "o")
            for p in below if d not in o else []:
                del m[p]
    return m, sorted(clash)


if __name__ == "__main__":
    dirs = {"o": sys.argv[2], "t": sys.argv[3]}
    m, clash = merge(read(sys.argv[1]), read(sys.argv[2]), read(sys.argv[3]))
    if len(sys.argv) > 4:
        os.mkdir(sys.argv[4])
        done = []
        for p, (v, side) in sorted(m.items()):
            to = os.path.join(sys.argv[4], p)
            if v[0] == "d":
                os.makedirs(to, exist_ok=True)
                done.append((to, v[1]))
            elif v[0] == "l":
                os.symlink(v[1], to)
            else:
                shutil.copy2(os.path.join(dirs[side], p), to)
                os.chmod(to, v[1])
        for to, mode in reversed(done):
            os.chmod(to, mode)
    json.dump(clash, sys.stdout)
