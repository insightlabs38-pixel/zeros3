#!/usr/bin/env python3
"""F39 corpus fetcher (lab only). Usage: fetch39.py DATA FAMILY...
Writes DATA/raw/FAMILY/<file> and DATA/FAMILY.tsv rows: key, version_index, version, sha256, size, path.
Only public package registries (RubyGems, Maven Central, PyPI, npm). Files are stored as data, never executed."""
import hashlib, os, sys, urllib.request, urllib.error, random
RG = 'https://rubygems.org/downloads/'
MVN = 'https://repo1.maven.org/maven2/'
PYPI = 'https://files.pythonhosted.org/packages/source/'
def gems(name, plat, vers):
    suf = '' if plat == 'ruby' else '-' + plat
    return [(name + suf + '.gem', v, RG + f'{name}-{v}{suf}.gem') for v in vers]
FAM = {
  # dev, authentic nested histories (chosen before any scoring; exploratory)
  'd-gemj': gems('nokogiri', 'java', ['1.19.4', '1.19.5', '1.19.6', '1.19.7']),             # tar > gzip > tar > jars (ZIP)
  'd-gemn': gems('nokogiri', 'x86_64-linux-gnu', ['1.19.4', '1.19.5', '1.19.6', '1.19.7']), # tar > gzip > tar > ELF
  'd-mvn': [('apache-maven-bin.tar.gz', v, MVN + f'org/apache/maven/apache-maven/{v}/apache-maven-{v}-bin.tar.gz')
            for v in ['3.9.13', '3.9.14', '3.9.15', '3.9.16']],                            # gzip > tar > jars
  'd-mvnzip': [('apache-maven-bin.zip', v, MVN + f'org/apache/maven/apache-maven/{v}/apache-maven-{v}-bin.zip')
            for v in ['3.9.13', '3.9.14', '3.9.15', '3.9.16']],                            # ZIP > jars
  'd-venv': [('virtualenv.tar.gz', v, PYPI + f'v/virtualenv/virtualenv-{v}.tar.gz')
            for v in ['21.7.9', '21.8.1', '21.9.0', '21.9.1']],                            # gzip > tar > wheels
  # nonnested control of the same gzip > tar route
  'd-ctl-npm': [('prettier.tgz', v, f'https://registry.npmjs.org/prettier/-/prettier-{v}.tgz')
            for v in ['3.6.0', '3.6.1', '3.6.2', '3.7.0']],
  # held-out (named in FROZEN.md; fetched only after the freeze commit)
  'h-gem': gems('sqlite3', 'x86_64-linux-gnu', ['2.9.5', '2.9.6', '2.10.0', '2.10.1']),
  # DF114 held-out (named in DF114 STATE before fetching)
  'h-pb': gems('google-protobuf', 'x86_64-linux', ['4.29.6', '4.30.0', '4.30.1', '4.30.2']),   # tar > gzip > tar > .so
  'h-jetty': [('jetty-home.tar.gz', v, MVN + f'org/eclipse/jetty/jetty-home/{v}/jetty-home-{v}.tar.gz')
            for v in ['12.0.39', '12.0.40', '12.0.41', '12.0.42']],                          # gzip > tar > jars
  # DF114 Part C held-out: the same jetty-home versions as ZIP (paired with h-jetty's tar.gz)
  'h-xfmt': [('jetty-home.zip', v, MVN + f'org/eclipse/jetty/jetty-home/{v}/jetty-home-{v}.zip') for v in ['12.0.41', '12.0.42']],
  'h-tomcat': [('tomcat.tar.gz', v, MVN + f'org/apache/tomcat/tomcat/{v}/tomcat-{v}.tar.gz')
            for v in ['10.1.60', '10.1.61', '10.1.62', '10.1.63']],
}
def get(url, p):
    if os.path.exists(p): return
    import time
    for i in range(6):
        try:
            return get1(url, p)
        except urllib.error.HTTPError as e:
            if e.code != 429 or i == 5: raise
            time.sleep(20 * (i + 1))
def get1(url, p):
    req = urllib.request.Request(url, headers={'User-Agent': 'df114-lab'})
    with urllib.request.urlopen(req, timeout=120) as r, open(p + '.part', 'wb') as f:
        while True:
            b = r.read(1 << 20)
            if not b: break
            f.write(b)
    os.rename(p + '.part', p)
def rand(data, fam):
    rd = os.path.join(data, 'raw', fam); os.makedirs(rd, exist_ok=True)
    rng = random.Random(3939); rows = []
    for i in range(3):
        p = os.path.join(rd, f'r{i}.bin')
        if not os.path.exists(p): open(p, 'wb').write(rng.randbytes(4 << 20))
        b = open(p, 'rb').read(); rows.append((f'rand{i}', 0, 'v0', hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p)))
    return rows
def main():
    data = sys.argv[1]
    for fam in sys.argv[2:]:
        if fam == 'ctl-rand':
            rows = rand(data, fam)
        else:
            rd = os.path.join(data, 'raw', fam); os.makedirs(rd, exist_ok=True); rows = []
            for vi, (key, v, url) in enumerate(FAM[fam]):
                p = os.path.join(rd, f'{v}-{os.path.basename(url)}')
                get(url, p)
                b = open(p, 'rb').read()
                rows.append((key, vi, v, hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p)))
        with open(os.path.join(data, fam + '.tsv'), 'w') as f:
            for r in rows: f.write('\t'.join(map(str, r)) + '\n')
        print(fam, len(rows), sum(r[4] for r in rows), flush=True)
main()
