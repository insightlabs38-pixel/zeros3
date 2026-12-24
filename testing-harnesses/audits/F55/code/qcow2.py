#!/usr/bin/env python3
"""Independent qcow2 reader (research oracle, written from the QEMU qcow2 specification).

Reads only: header, L1/L2 tables, data and compressed clusters. Refuses backing files unless a raw base reader is
given, encryption, external data files, extended L2 and unknown incompatible features.
Usage as a tool:
  qcow2.py info IMG             header and cluster census (json)
  qcow2.py clusters IMG OUT     one json line per guest cluster: index, kind, logical sha256, host sha256, host span
  qcow2.py raw IMG OUT          write the logical disk to OUT as a sparse raw file; prints its sha256
"""
import hashlib, json, os, struct, sys, zlib

class Qcow2:
    def __init__(self, path):
        self.f = open(path, 'rb')
        h = self.f.read(112)
        if h[:4] != b'QFI\xfb':
            raise ValueError('not qcow2')
        (self.version, self.bf_off, self.bf_size, self.cbits, self.size, self.crypt, self.l1_size, self.l1_off,
         self.rt_off, self.rt_clusters, self.nb_snap, self.snap_off) = struct.unpack('>IQIIQIIQQIIQ', h[4:72])
        self.incompat = self.compat = self.autoclear = 0
        self.ctype = 0
        self.hlen = 72
        if self.version >= 3:
            self.incompat, self.compat, self.autoclear, self.rorder, self.hlen = struct.unpack('>QQQII', h[72:104])
            if self.hlen > 104:
                self.ctype = h[104]
        if self.version not in (2, 3): raise ValueError('version')
        if self.crypt: raise ValueError('encrypted')
        if self.incompat & ~0x3: raise ValueError('incompatible features %x' % self.incompat)  # dirty, corrupt only
        if self.incompat & 0x2: raise ValueError('marked corrupt')
        if self.bf_off: raise ValueError('backing file')
        if self.ctype != 0: raise ValueError('compression type %d' % self.ctype)
        self.cs = 1 << self.cbits
        self.f.seek(self.l1_off)
        self.l1 = struct.unpack('>%dQ' % self.l1_size, self.f.read(8 * self.l1_size))
        self.l2n = self.cs // 8
        self.ncl = (self.size + self.cs - 1) // self.cs
        self._l2cache = {}

    def l2(self, i):
        e = self.l1[i] & 0x00fffffffffffe00
        if not e:
            return None
        t = self._l2cache.get(e)
        if t is None:
            self.f.seek(e)
            t = struct.unpack('>%dQ' % self.l2n, self.f.read(self.cs))
            self._l2cache = {e: t}
        return t

    def entry(self, c):
        """kind in unalloc, zero, data, comp; host offset; host length"""
        i, j = divmod(c, self.l2n)
        if i >= len(self.l1):
            return ('unalloc', 0, 0)
        t = self.l2(i)
        if t is None:
            return ('unalloc', 0, 0)
        e = t[j]
        if e & (1 << 62):
            x = 62 - (self.cbits - 8)
            off = e & ((1 << x) - 1)
            nsec = ((e >> x) & ((1 << (62 - x)) - 1)) + 1
            return ('comp', off, nsec * 512 - (off & 511))
        off = e & 0x00fffffffffffe00
        if e & 1:
            return ('zero', off, 0)
        if not off:
            return ('unalloc', 0, 0)
        return ('data', off, self.cs)

    def read_cluster(self, c):
        kind, off, n = self.entry(c)
        if kind in ('unalloc', 'zero'):
            return kind, None, None
        self.f.seek(off)
        host = self.f.read(n)
        if kind == 'data':
            return kind, host, host
        d = zlib.decompressobj(-12)
        out = d.decompress(host, self.cs)
        if len(out) != self.cs:
            raise ValueError('short compressed cluster %d' % c)
        return kind, out, host

def main():
    cmd, path = sys.argv[1], sys.argv[2]
    q = Qcow2(path)
    if cmd == 'info':
        cen = {}
        for c in range(q.ncl):
            k = q.entry(c)[0]
            cen[k] = cen.get(k, 0) + 1
        print(json.dumps(dict(version=q.version, size=q.size, cluster=q.cs, l1=q.l1_size, ctype=q.ctype,
                              incompat=q.incompat, snapshots=q.nb_snap, census=cen)))
    elif cmd == 'clusters':
        with open(sys.argv[3], 'w') as o:
            for c in range(q.ncl):
                k, data, host = q.read_cluster(c)
                if k in ('unalloc',):
                    continue
                r = dict(c=c, k=k)
                if data is not None:
                    r['l'] = hashlib.sha256(data).hexdigest()[:32]
                    r['z'] = data.count(0) == len(data)
                    r['h'] = hashlib.sha256(host).hexdigest()[:32]
                    r['n'] = len(host)
                    r['o'] = q.entry(c)[1]
                o.write(json.dumps(r) + '\n')
    elif cmd == 'raw':
        h = hashlib.sha256()
        zero = bytes(q.cs)
        with open(sys.argv[3], 'wb') as o:
            o.truncate(q.size)
            for c in range(q.ncl):
                k, data, _ = q.read_cluster(c)
                n = min(q.cs, q.size - c * q.cs)
                if data is None or data.count(0) == len(data):
                    h.update(zero[:n])
                    continue
                o.seek(c * q.cs)
                o.write(data[:n])
                h.update(data[:n])
        print(h.hexdigest())

if __name__ == '__main__':
    main()
