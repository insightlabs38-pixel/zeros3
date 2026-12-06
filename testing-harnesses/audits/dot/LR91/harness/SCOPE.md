# LR91 candidate: bounded staging for ordered whole-pack recall

MA151 showed verification scratch accounts for substantial heap but not all
elapsed time. Test, do not assume, whether whole-pack restoration is slower
because a single serial command waits on remote transfer and then local sync
and full verification. This is full recall and original-order publication,
not LR88's authenticated individual span coalescing, DF47 layout changes,
or DF48 reachability. Search several recent primary studies on bounded
prefetch, restore/read pipelines and cloud object transfer; map actual
mechanisms to the ZeroS3 function before considering prototype code.

Use a frozen corpus covering many/few packs, physically adjacent and shuffled
bundles, a small/larger peer RTT, explicit memory/disk budgets, and a separate
clean loopback plus benign damaged/staged-write failure. Compare ordering only,
a small future-read window without staging, and (only if justified) private
upload-free staging while checksum and publish still require the original
queue's oldest verified pack. No changes to visible retirement order, report
meaning, or full-file physical/logical proof; retain ordinary serial default
unless native evidence eventually justifies a qualified change. Measure
wasted GET/bytes/staged temporary footprint after earlier failure, and make
the filesystem and network costs explicit.

First source inspection changes experiment order: recall's openPackScan
deliberately bypasses cached-page reads, so warming that cache cannot help
the present path. Its generic 32 KiB io.Copy buffer instead bounds nearly
every direct ranged GET despite an existing 8 MiB protection ceiling.
Before adding concurrent staging, screen bounded serial copy quantums
32–1,024 KiB with actual write/sync/full-proof and exact local/remote bytes.
Do not transfer modern checkpoint/API results directly; isolate request
count, storage overhead, shifted startup latency and fault behavior.
