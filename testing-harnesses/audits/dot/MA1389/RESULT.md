# MA1389: signed LIST URL encoding variants

Move the MA1384 byte table and clean-run append to an experimental XML-key rendering path only. No changes to signature verification, canonical request creation or key bytes. Both adaptive sizing and response reuse are held fixed. Five path shapes, 1/4 clients, seven paired rounds per variant. All 4,200 timed signed XML digests and lengths matched.

- Escaped-heavy: the byte table improved per-round p95 medians 3.52→2.93 ms (1 client; 5/7 wins) and 10.86→10.21 ms (4 clients; 6/7). Clean-run was less consistent.
- The byte table did not carry through uniformly. At four clients, skewed URL-safe p95 was 3.47→3.87 ms, long ASCII 5.82→6.40 ms, and escaped-tail 4.56→5.17 ms. Allocation was materially unchanged, as expected.
- Long-clean runs won the isolated MA1384 kernel but not end-to-end p95 on long ASCII. Neither candidate is selected globally. A plausible narrower experiment is to try the table only on pages already classified as densely escaped while keeping stock rendering for safe and sparse-tail pages.
