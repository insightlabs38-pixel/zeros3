# MA129 active: reuse opened pack and the checked index
Frozen upstream DF44 closed at f59a37a6a703ecfe893fb522540d822336de658b. Compose the verified MA128 source first and check SHA-256 25d308c262eef9d2114fb7ce84a6d441d0b5bab667d397fb0838e53a4c144c3f. Both patches apply independently to that source. Neither is selected at this checkpoint.

1. Same-handle lane: use the same open file for positional layout reads and streaming verification; verify identical body/codec proof with one fewer open.
2. Gate lane: let recompression's keep-unchanged check consume that layout rather than reopening and repricing the index metadata; verify rejection cannot run the body acceptance callback and that an accepted pack still passes the full body proof. Do not relax published filename, record geometry, order or canonical encoding constraints.
3. Measure regular verification, accepted incumbent and early skip separately. Test all raw/blocked/native formats locally, and proceed to root repack plus offloaded-pack verification. Source generator and counters are only laboratory instrumentation. Finish with a named completion checkpoint.
