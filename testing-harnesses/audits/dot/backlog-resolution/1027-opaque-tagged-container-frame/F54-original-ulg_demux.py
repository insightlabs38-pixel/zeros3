# Oracle: split a ULog into the payloads of its data messages by msg_id (one file per id, fixed-size rows) and the rest.
import sys, struct, os, collections
src, out = sys.argv[1], sys.argv[2]
b = open(src, 'rb').read()
streams = collections.defaultdict(bytearray); rest = bytearray(b[:16])
i = 16
while i + 3 <= len(b):
    size, typ = struct.unpack_from('<HB', b, i)
    if i + 3 + size > len(b): break
    if typ == ord('D'):
        mid = struct.unpack_from('<H', b, i + 3)[0]
        streams[mid] += b[i + 5:i + 3 + size]
        rest += b[i:i + 5]  # the header stays with the rest
    else:
        rest += b[i:i + 3 + size]
    i += 3 + size
rest += b[i:]
base = os.path.basename(src)
open(os.path.join(out, base + '.rest'), 'wb').write(rest)
for k, v in streams.items():
    open(os.path.join(out, f'{base}.id{k:03d}'), 'wb').write(v)
print(base, len(b), 'rest', len(rest), 'streams', len(streams), 'data', sum(map(len, streams.values())))
