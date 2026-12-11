# LR440: smaller preset context helps a narrow native batch

**Decision: keep 16 KiB stock for broad batches; hold a 4 KiB candidate
for independent small-batch validation.** Data were real 512–4,096 byte
release files, with a size-matched generated body control. Five modes
and three runs per mode yielded 360 exact signed requests after reopen;
all 45 arms passed deep verification. Only training limit varied.

| Packed allocation | No preset | 4 KiB | 8 KiB | Stock 16 KiB | 32 KiB |
|---|---:|---:|---:|---:|---:|
| 1,260 curl files | 1,585,152 | 1,019,904 | 987,136 | **978,944** | 1,003,520 |
| 154 nginx + zlib files | 151,552 | **135,168** | 139,264 | 151,552 | 151,552 |
| Random curl-size bodies | 2,953,216 | **2,883,584** | 2,904,064 | 2,912,256 | 2,953,216 |

4 KiB saved 10.8% allocated bytes on the mixed small pack by actually
admitting a paid context while 16 KiB rejected. Paired median CPU there
was 1.234× stock; the no-preset control does only some cheap setup and no
context training. On the wider real pack, 8 KiB used about 0.8% more
space than stock with CPU near parity; wider was not better. Random
objects still have structured manifests; the 4 KiB total-store saving
does not show random body compression. LR442 will separate payload
and manifest attribution and probe narrowly scoped sizes. The initial
run failed to seal tiny segments; only the corrected fixture is timed.
