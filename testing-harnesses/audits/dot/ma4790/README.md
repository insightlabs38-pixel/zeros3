# MA4790: current-owner real publication-unit predecessor

Pristine DF123/124 test-only A/B/A2, all 72 signed live-delete
samples passed across ordinary and race. All retained 32-byte
suffixes matched a direct pread at the actual journal end;
complete signed XML, retained history, deep reopen matched.
The first race fixture stopped at the ext4 write-admission
floor (507), before any trial; after exact capacity recovery
only the missing race lane was rerun.

Ordinary 512-key median allocation: 1.685/1.714→1.669 MB;
race: 1.779/1.779→1.705 MB. The candidate used less memory
than both stock controls in 6/6 at 512 in each lane; 64-key
results were within the noise/control span. Ordinary elapsed
beat both controls in 4/6 wide trials and race in 3/6: **not
a robust request-latency result.**

The durable successor itself kept a detached 32-byte backing
array (cap 32 on all candidate samples). Wide stock suffix
slice cap was ~3.5 KB after its interior offset, *not* total
backing array retained: it pointed into the copied full group,
roughly 70 KB of frames before that suffix. No change in
visibility format, durability, frame hash, or device-write
claim. MA4794 independently qualifies a clean patch.
