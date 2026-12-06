# MA108 follow-up: keep the deterministic allocation improvement on encode

The 128-record-delayed reserve cut Loop walker allocation 14.59→3.05 MB and whole encode allocation 80.24→68.70 MB. It also cut full decode allocation, but the Loop whole-decode wall time was worse in the first five runs. Seven paired single-case repeats on two CPUs ranged from 0.55× to 1.56× old time with a 1.11× median ratio. This is too unstable to assume broad default benefit.

The preferred source enables metadata reservation only during the streaming encode's initial metadata walk. Decode and ordinary callers keep their original allocation policy. The selective variant matched 24 exact physical source/callback receipts and all 96 whole native wire/output cases. Final fresh encode/decode prices, targeted root tests and two fidelity race suites are pending. Keep the broad qualified alternative and the independent case-quartet/branch controls separate.
