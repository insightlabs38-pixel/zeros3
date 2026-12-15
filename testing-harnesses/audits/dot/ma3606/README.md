# MA3606: delay the large part snapshot until early checks pass
Preflight first 32 part identities/ETags into a bounded local
array, then allocate and capture the rest. Check sizes only
after all identity checks. Raw snapshot equality, error order,
signed completeness, replacement and concurrent cases pass
ordinary and race. Wide prices are isolated native methods.

At 10,000 parts, valid scanned lock 596–597 to 141–147 us;
large snapshot allocation on success unchanged. Invalid at
the first or 32nd entry allocates ~100 B instead of ~82 KB,
with held lock below 3 us. At index 33 the candidate must
capture the rest and only then detect it: around 115–123 us
vs about 20–22 us stock in this fixture. No blanket claim for
errors or writer tail. MA3608 tests actual signed foreground
under controlled valid validation pressure.
