# MA4722: separate descriptor reuse from read scratch in signed verification

The MA4718 scratch arm also enabled the existing serving FD holder.
This test-only decomposition keeps stock A/A controls and adds an
FD-handle-only arm and an FD-handle-plus-scratch arm. Interleave eight
rounds per arm, sign every fresh/rerun batch, and keep exact outcome and
payload controls. Record pack opens, CPU, wall time and allocation
separately. Record buffer reuse and descriptor reuse do not change any
digest, byte check, virtual fallback or publication semantics.
