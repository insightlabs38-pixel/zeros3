#!/usr/bin/env python3
"""DF113 authentic multi-version Parquet histories (lab only). Usage: fetch113.py DATA FAMILY.
Each family is one file path at consecutive commits that changed it (oldest first); sha256 recorded."""
import hashlib, json, os, sys, urllib.request
UA = {'User-Agent': 'df113-lab'}
def get(u):
    with urllib.request.urlopen(urllib.request.Request(u, headers=UA), timeout=300) as r: return r.read()
def commits_touching(repo, title, n, skip=0):
    out, page = [], 0
    while len(out) < n + skip and page < 20:
        cs = json.loads(get(f'https://huggingface.co/api/datasets/{repo}/commits/main?p={page}'))
        if not cs: break
        until = os.environ.get('DF113_UNTIL')  # reproducible: only commits dated at or before this ISO time
        out += [c['id'] for c in cs if title in c['title'] and (not until or c.get('date', '') <= until)]
        page += 1
    return list(reversed(out[skip:skip + n]))  # oldest first
def hf_history(repo, path, n, skip, rd, rows, title=None):
    for i, c in enumerate(commits_touching(repo, title or path, n, skip)):
        b = get(f'https://huggingface.co/datasets/{repo}/resolve/{c}/{path}')
        p = os.path.join(rd, f'v{i}.parquet'); open(p, 'wb').write(b)
        rows.append((path, i, c[:12], hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p))); print(path, i, c[:12], len(b), flush=True)
FAM = {
  # dev: authentic daily uploads (huggingface_hub writer); held-out families are chosen before measuring dev.
  'd-blogs': lambda rd, r: hf_history('cfahlgren1/hub-stats', 'blogs.parquet', 6, 0, rd, r),
  'd-contents': lambda rd, r: hf_history('open-llm-leaderboard/contents', 'data/train-00000-of-00001.parquet', 6, 0, rd, r, 'Upload dataset'),
  'd-papers': lambda rd, r: hf_history('cfahlgren1/hub-stats', 'daily_papers.parquet', 4, 0, rd, r),
  # held-out (named before any held-out measurement): authentic daily uploads by the datasets library, five keys
  'h-issues': lambda rd, r: multi('open-source-metrics/issues', [f'data/{k}-00000-of-00001.parquet' for k in
        ('transformers', 'diffusers', 'gradio', 'datasets', 'accelerate')], 5, 0, rd, r, 'Upload dataset'),
  'd-posts': lambda rd, r: hf_history('cfahlgren1/hub-stats', 'posts.parquet', 6, 0, rd, r),
}
def multi(repo, paths, n, skip, rd, rows, title):
    cs = commits_touching(repo, title, n, skip)
    for i, c in enumerate(cs):
        for path in paths:
            b = get(f'https://huggingface.co/datasets/{repo}/resolve/{c}/{path}')
            p = os.path.join(rd, f'{os.path.basename(path)}.v{i}'); open(p, 'wb').write(b)
            rows.append((path, i, c[:12], hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p))); print(path, i, c[:12], len(b), flush=True)
def main():
    data, fam = sys.argv[1], sys.argv[2]
    rd = os.path.join(data, fam); os.makedirs(rd, exist_ok=True); rows = []
    FAM[fam](rd, rows)
    with open(os.path.join(data, fam + '.tsv'), 'w') as f:
        for r in rows: f.write('\t'.join(map(str, r)) + '\n')
main()
