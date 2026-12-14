#!/usr/bin/env python3
"""F32 corpus fetcher: downloads pinned public release artifacts into DATA/raw/<family>/ and writes
DATA/<family>.tsv manifest rows: key, version_index, version, sha256, size, path.
Usage: fetch32.py DATA family [family...]   (families defined in FAM below)"""
import hashlib, io, json, os, sys, tarfile, urllib.request, zipfile
def get(u): return json.load(urllib.request.urlopen(u, timeout=120))
def dl(u, p):
    if not os.path.exists(p):
        tmp = p + '.part'
        with urllib.request.urlopen(u, timeout=600) as r, open(tmp, 'wb') as f:
            while True:
                b = r.read(1 << 20)
                if not b: break
                f.write(b)
        os.rename(tmp, p)
    return p
def npm(name, vs):
    d = get('https://registry.npmjs.org/' + name.replace('/', '%2f'))
    return [(v, d['versions'][v]['dist']['tarball']) for v in vs]
def pypi(name, vs, kind):
    out = []
    for v in vs:
        d = get(f'https://pypi.org/pypi/{name}/{v}/json')
        fs = [f for f in d['urls'] if (kind == 'sdist' and f['packagetype'] == 'sdist') or
              (kind == 'wheel' and 'manylinux' in f['filename'] and 'x86_64' in f['filename'] and f['filename'].startswith(name.replace('-','_')) and 'musllinux' not in f['filename'])]
        out.append((v, fs[0]['url']))
    return out
def hf(repo, rev, fn): return f'https://huggingface.co/{repo}/resolve/{rev}/{fn}'
FAM = {
 # dev families
 'd-tgz':    ('object', lambda: npm('prettier', ['3.9.8', '3.9.9', '3.9.10', '3.10.0']), 'prettier.tgz'),
 'd-sdist':  ('object', lambda: pypi('ruff', ['0.9.2', '0.9.3', '0.9.4', '0.9.5'], 'sdist'), 'ruff.tar.gz'),
 'd-gotgz':  ('object', lambda: npm('@esbuild/linux-x64', ['0.27.5', '0.27.6', '0.28.0', '0.28.1']), 'esbuild.tgz'),
 'd-goelf':  ('member:package/bin/esbuild', lambda: npm('@esbuild/linux-x64', ['0.27.5', '0.27.6', '0.28.0', '0.28.1']), 'esbuild'),
 'd-wheel':  ('object', lambda: pypi('ruff', ['0.9.2', '0.9.3', '0.9.4', '0.9.5'], 'wheel'), 'ruff.whl'),
 'd-model':  ('models', lambda: [('base', hf('prajjwal1/bert-tiny', 'main', 'pytorch_model.bin'), 'base/pytorch_model.bin'),
                                 ('ft1', hf('cross-encoder-testing/reranker-bert-tiny-gooaq-bce', '0d75677beaddce2ff048cbd96079c3e2ce0e984f', 'model.safetensors'), 'ft1/model.safetensors'),
                                 ('ft2', hf('marklkelly/bert-tiny-injection-detector', 'a599dc7ab2552bca0d097e2b4afa7cb584638da4', 'model.safetensors'), 'ft2/model.safetensors'),
                                 ('ft3', hf('ShantanuT01/BERT-tiny-RAID', 'cbc7e63d4749e8a84f2f07d23576639ef979d6fa', 'model.safetensors'), 'ft3/model.safetensors')], None),
 # held-out confirmation families (fetched only after FROZEN.md is committed)
 'c-tgz':    ('object', lambda: npm('eslint', ['10.13.0', '10.14.0', '10.15.0', '10.16.0']), 'eslint.tgz'),
 'c-sdist':  ('object', lambda: pypi('pip', ['9.0.0', '9.0.1', '9.0.2', '9.0.3'], 'sdist'), 'pip.tar.gz'),
 'c-gotgz':  ('object', lambda: npm('lefthook-linux-x64', ['2.2.1', '2.2.2', '2.2.3', '2.3.1']), 'lefthook.tgz'),
 'c-goelf':  ('member:package/bin/lefthook', lambda: npm('lefthook-linux-x64', ['2.2.1', '2.2.2', '2.2.3', '2.3.1']), 'lefthook'),
 'c-wheel':  ('object', lambda: pypi('uv', ['0.9.4', '0.9.5', '0.9.6'], 'wheel'), 'uv.whl'),
 'c-model':  ('models', lambda: [('base-st', hf('google/bert_uncased_L-2_H-128_A-2', '30b0a37ccaaa32f332884b96992754e246e48c5f', 'model.safetensors'), 'base/model.safetensors'),
                                 ('base-pt', hf('google/bert_uncased_L-2_H-128_A-2', '30b0a37ccaaa32f332884b96992754e246e48c5f', 'pytorch_model.bin'), 'base/pytorch_model.bin'),
                                 ('ft1', hf('NeuML/bert-tiny-sts-last-pooling', 'd13ecc9ebcdb628f3c556406cb22f9b33fbe46fa', 'model.safetensors'), 'ft1/model.safetensors'),
                                 ('ft2', hf('spatialgeography/bert-tiny-sst2-sentiment-demo', '17880ce23e14f356569bf67045e4def927630b89', 'model.safetensors'), 'ft2/model.safetensors'),
                                 ('ft3', hf('lindeberg/tiny-bert-sst2-distilled', '55a3d2336d7ea753795c2ac50a3097f8cf566478', 'pytorch_model.bin'), 'ft3/pytorch_model.bin')], None),
}
def main():
    data, fams = sys.argv[1], sys.argv[2:]
    for fam in fams:
        mode, src, key = FAM[fam]
        rd = os.path.join(data, 'raw', fam); os.makedirs(rd, exist_ok=True)
        rows = []
        for i, item in enumerate(src()):
            if mode == 'models':
                tag, url, k = item
                p = dl(url, os.path.join(rd, tag + '-' + os.path.basename(k)))
                v, path = tag, p
            else:
                v, url = item
                p = dl(url, os.path.join(rd, v + '-' + os.path.basename(url.split('?')[0])))
                path, k = p, key
                if mode.startswith('member:'):
                    mem = mode.split(':', 1)[1]
                    with tarfile.open(p) as t: b = t.extractfile(mem).read()
                    path = os.path.join(rd, v + '-' + key)
                    open(path, 'wb').write(b)
            b = open(path, 'rb').read()
            rows.append((k, i, v, hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(path)))
            print(fam, k, v, len(b), flush=True)
        with open(os.path.join(data, fam + '.tsv'), 'w') as f:
            for r in rows: f.write('\t'.join(map(str, r)) + '\n')
main()
