# MA794 — Bounded seal inflater reuse holds

After exact MA790, retain at most two reset DEFLATE readers per open sealed journal and detach the previous compressed input from a returned reader. Keep fresh owned decoded blocks and every existing limit, CRC and replay check. All native checkpoint-free reopens matched exactly.

The full insert/history reopen allocated 0.995×/0.992× bytes, with CPU 1.008×/0.973×. Reuse hits were observed, but neither actual multi-block fixture reaches the predeclared 8% gate. One-block control CPU was 1.090× median with timing variation; no-seal control bytes remained 1.000×. Do not add the pool to stock. MA790's right-sized verification scratch stands separately.
