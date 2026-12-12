# MA1856: Negative control for ordinary Verify versus physical scrub

On identical healthy sealed fixtures, the MA1844 physical-verifier buffer
change was effectively invisible in ordinary `Store.Verify(true)`.
18 paired native cases and 54 signed reads matched. Small raw allocated
25.00→25.00 MB, small DEFLATE 24.65→24.65 MB, wide 60.76→60.67 MB.
CPU and elapsed timings do not support a general change here.

The local deep command uses checkPackRecords for the sealed header
pass alongside its ordinary record/object checks, not the same full
physical-buffer verifier. An open metadata segment can be present in
that count. The corresponding native sealed-only scrub test is MA1860.
Do not treat one command's byte or CPU metric as evidence for the other.
