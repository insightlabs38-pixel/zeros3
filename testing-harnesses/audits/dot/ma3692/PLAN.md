# MA3692: reset only written DEFLATE head slots for tiny units

Even a 1 KiB unit clears the predictor's 256 KiB hash-head
table. Compare a dedicated small-window pool for units at
offset zero and ≤4 KiB, only for the simple non-bucket
profile. Keep the full hash width and exact link/selection
logic; track first write to each head and zero those on
release. No plaintext or predictor pointer escapes the
existing lifetime. Large, warmed, emulated and bucket
paths stay unchanged. Measure real wheel whole/interior
replay against two stocks; test consecutive window reuse
and exact source bytes. Keep only if it beats both controls
without shifting cost to other layouts.
