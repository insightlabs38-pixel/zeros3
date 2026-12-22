"""F49: declared record schemas for authentic streams. Each stream is a list of records
(exact original bytes, newline included) with declared metadata: time (float seconds, parsed
from the record or its loghub structured row) and series (a declared field). Order is the
original line order; time never decides order. Research harness only."""
import csv, glob, os, re, calendar, datetime

MON = {m: i for i, m in enumerate(calendar.month_abbr) if m}
csv.field_size_limit(1 << 24)

def _ts(y, mo, d, h, mi, s):
    return calendar.timegm((int(y), int(mo), int(d), int(h), int(mi), 0)) + float(s)

def _num(x):
    return float(x.replace(',', '.'))

def loghub_time(name, row):
    g = row.get
    try:
        if name == 'HDFS':
            d, t = g('Date').zfill(6), g('Time').zfill(6)
            return _ts(2000 + int(d[:2]), d[2:4], d[4:], t[:2], t[2:4], t[4:])
        if name in ('Hadoop', 'Zookeeper', 'OpenStack', 'Windows'):
            y, mo, d = g('Date').split('-')
            h, mi, s = g('Time').split(':')[:3]
            return _ts(y, mo, d, h, mi, _num(s))
        if name == 'Spark':
            y, mo, d = g('Date').split('/')
            h, mi, s = g('Time').split(':')
            return _ts(2000 + int(y), mo, d, h, mi, s)
        if name in ('Linux', 'OpenSSH', 'Mac'):
            day = g('Date') if name != 'Linux' else g('Date')
            h, mi, s = g('Time').split(':')
            return _ts(2000, MON[g('Month')], day, h, mi, s)
        if name == 'Android':
            mo, d = g('Date').split('-')
            h, mi, s = g('Time').split(':')
            return _ts(2000, mo, d, h, mi, _num(s))
        if name in ('BGL', 'Thunderbird'):
            return float(g('Timestamp'))
        if name == 'HPC':
            return float(g('Time'))
        if name == 'HealthApp':
            d, rest = g('Time').split('-')
            h, mi, s, ms = rest.split(':')
            return _ts(d[:4], d[4:6], d[6:], h, mi, s) + int(ms) / 1000.0
        if name == 'Apache':
            m = re.match(r'\w+ (\w+) (\d+) (\d+):(\d+):(\d+) (\d+)', g('Time'))
            mo, d, h, mi, s, y = m.groups()
            return _ts(y, MON[mo], d, h, mi, s)
        if name == 'Proxifier':
            m = re.match(r'\[?(\d+)\.(\d+) (\d+):(\d+):(\d+)', g('Time'))
            mo, d, h, mi, s = m.groups()
            return _ts(2000, mo, d, h, mi, s)
    except Exception:
        return None
    return None

def loghub_series(name, row):
    for k in ('Component', 'Program', 'Level'):
        if row.get(k):
            return row[k]
    return '-'

def load_loghub(name, base='/home/user/f49data/loghub'):
    raw = open(os.path.join(base, name, name + '_2k.log'), 'rb').read()
    lines = raw.splitlines(keepends=True)
    rows = list(csv.DictReader(open(os.path.join(base, name, name + '_2k.log_structured.csv'), newline='', encoding='utf-8', errors='replace')))
    recs, last = [], 0.0
    for i, line in enumerate(lines):
        row = rows[i] if i < len(rows) else {}
        t = loghub_time(name, row)
        if t is None:
            t = last  # unparseable: declared time is the previous record's (labelled in stats)
        last = t
        recs.append((t, loghub_series(name, row), line))
    return recs

APACHE_TS = re.compile(rb'\[(\d+)/(\w+)/(\d+):(\d+):(\d+):(\d+) ')

def load_access(path):
    """elastic apache_logs / nginx_logs: series = client IP (first field)."""
    lines = open(path, 'rb').read().splitlines(keepends=True)
    recs, last = [], 0.0
    for line in lines:
        m = APACHE_TS.search(line)
        if m:
            d, mo, y, h, mi, s = m.groups()
            last = _ts(y, MON[mo.decode()], d, h, mi, s)
        recs.append((last, line.split(b' ', 1)[0].decode('latin-1'), line))
    return recs

def load_nab_family(fam, base='/home/user/f49data/nab/data'):
    """Authentic NAB series merged into one stream by timestamp (ties: file name order),
    record text 'timestamp,series,value\\n' with the original timestamp and value text."""
    rows = []
    for k, f in enumerate(sorted(glob.glob(os.path.join(base, fam, '*.csv')))):
        name = os.path.basename(f)[:-4]
        with open(f, newline='') as fh:
            r = csv.reader(fh)
            next(r)
            for i, (ts, val) in enumerate(r):
                dt = datetime.datetime.strptime(ts, '%Y-%m-%d %H:%M:%S')
                rows.append((calendar.timegm(dt.timetuple()), k, i, name, ts, val))
    rows.sort(key=lambda x: (x[0], x[1], x[2]))
    return [(t, name, ('%s,%s,%s\n' % (ts, name, val)).encode()) for t, k, i, name, ts, val in rows]

DEV = {'logs': ['Apache', 'HDFS', 'Hadoop', 'Linux', 'OpenSSH', 'Spark', 'Zookeeper', 'BGL'], 'access': ['apache_logs'],
       'nab': ['realAWSCloudwatch', 'realKnownCause']}
HOLD = {'logs': ['Android', 'HPC', 'HealthApp', 'Mac', 'OpenStack', 'Proxifier', 'Thunderbird', 'Windows'], 'access': ['nginx_logs'],
        'nab': ['realTraffic', 'realTweets', 'realAdExchange']}
SYN = {'nab': ['artificialNoAnomaly', 'artificialWithAnomaly']}

def streams(which):
    sel = {'dev': DEV, 'hold': HOLD, 'syn': SYN}[which]
    out = []
    for n in sel.get('logs', []):
        out.append(('lh-' + n, load_loghub(n)))
    for n in sel.get('access', []):
        out.append(('acc-' + n, load_access('/home/user/f49data/elastic/Common Data Formats/%s/%s' % (n, n))))
    for n in sel.get('nab', []):
        out.append(('nab-' + n, load_nab_family(n)))
    return out

if __name__ == '__main__':
    import sys
    for name, recs in streams(sys.argv[1] if len(sys.argv) > 1 else 'dev'):
        ts = [r[0] for r in recs]
        late = sum(1 for a, b in zip(ts, ts[1:]) if b < a)
        rep = sum(1 for a, b in zip(ts, ts[1:]) if b == a)
        print('%-24s recs %6d bytes %8d series %5d late %5d repeated-ts %5d span_s %.0f' % (
            name, len(recs), sum(len(r[2]) for r in recs), len(set(r[1] for r in recs)), late, rep, max(ts) - min(ts)))
