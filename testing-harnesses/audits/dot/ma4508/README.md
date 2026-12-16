# MA4508: existing ratio gate prevents expensive rewrites, not all zero-block writes
Clone independently from each actual post-prune/GC cohort. At the 100%-live selection threshold, compare existing 2%, 5%, and 10% MinBenefit with the already-qualified MA4500 zero-benefit control. All exact signed reopen/deep checks and counters match ordinary/race. No production code change.

For Parquet append, even 2% avoids the 3.49 MB bulk rewrite, leaving 73,728 allocated bytes unrecovered and still writing a 1,921-byte replacement that saves no block. Vortex append still writes 1,057 bytes with no allocation saved at all three ratio gates. Both scattered-update cases retain their useful rewrites at every tested percentage. At 10%, both single-field cases avoid the larger rewrites but forfeit 196,608/159,744 bytes of possible allocation recovery. Smaller percentage knobs are therefore not a substitute for checking absolute bytes and whether consolidation is expected to be beneficial.

The existing gate used no extra compression-probe bytes on these settings. This tests a supported internal option; it does not speak to every CLI path or authorize changing a default.
