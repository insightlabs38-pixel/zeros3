# MA2350: exact range-decoder select alternatives

Profile MA2348 attributed 10–16% flat CPU to rcSel and 47–75% inclusive CPU to LZRC decode in the measured lanes. The baseline amd64 assembly already emits conditional moves for rcSel; the experiment compares alternatives, not “removing a branch” the baseline necessarily had. One variant obtains borrow from bits.Sub32, the other from a widened unsigned subtraction. Both preserve the exact 32-bit range/code/probability arithmetic.

Dispatch only once per compressed block. Stock A/A, two candidates, selected warm signed request workloads and direct bit-model checks are staged. Byte, final model and valid/truncated fixture behavior must agree before interpreting timing. This is not a deployed patch.

NEGATIVE_WITH_EVIDENCE: 348,160 arithmetic state comparisons, direct codec/model checks including truncated controls, and 28,800 signed status/body checks passed. Both variants used about 5–33% more process CPU than the two stock labels on the measured requests; remote transfer and allocation counts stayed essentially unchanged. Keep the compiler's existing conditional moves on this target. This does not exclude an architecture-specific win on hardware not tested. MA2352 keeps the stock bit-select code and tests the independently observed tree traversal overhead.

Restore native log from ordered gzip/base64 parts, decode, gunzip and check SHA. Native commands in `run.sh`; analysis in `analyze.py`.
