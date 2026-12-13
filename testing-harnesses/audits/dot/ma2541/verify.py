"""Read-only source binding for the published DF86/87 close."""
import json
import re
from urllib.request import urlopen

BASE = "https://api.github.com/repos/insightlabs38-pixel/zeros3"
PREVIEW = "b51a46e774bd71e13486f32218390466a57d5fce"
CLOSED = "3031590e6ffd3abd6a4be234fd4e12ca5f10003f"
ENGINE = "537af41e4a1f5121cfc9756e4c127202643f7f05"

def fetch(path):
    with urlopen(BASE + path, timeout=30) as r:
        return json.load(r)

def files(sha):
    commit = fetch("/git/commits/" + sha)
    tree_sha = commit["tree"]["sha"]
    tree = fetch("/git/trees/" + tree_sha)
    assert not tree.get("truncated")
    entries = {v["path"]: (v["sha"], v["mode"], v["size"])
               for v in tree["tree"] if v["type"] == "blob" and
               (v["path"].endswith(".go") or re.fullmatch(r"go\.(mod|sum)", v["path"]))}
    return tree_sha, entries

old_tree, old = files(PREVIEW)
new_tree, new = files(CLOSED)
assert old == new and len(new) == 354
assert new["zeros3.go"][0] == ENGINE
print(json.dumps({"preview": PREVIEW, "closed": CLOSED, "preview_tree": old_tree,
                  "closed_tree": new_tree, "identical_root_go_and_module_entries": len(new),
                  "engine_blob": ENGINE}, indent=2))
