# MA2613: count actual source downloads in final ordered authority replication

The final DF88 ordered pipeline can stage an export before an
earlier alias changes CAS availability. Reported probe statistics
are adjusted to sequential accounting, which is not necessarily
actual source bytes. Hold out three real edited families and
three additional same-body aliases, with and without seeded
destination bases. Count signed source response bytes at the
client and actual ordered import requests; compare width one and
four while requiring equivalent reported stats, body and history.
This is a fixture audit, not evidence of a network-facing defect.

All 12 runs preserved exact signed body/history, import order,
and reported statistics. With destination bases, lookahead
one performed three successful source exports and read 17,004
bytes. Lookahead four did six and read 33,204 bytes in every
round, though both cases made three imports of 19,094 bytes
and reported zero probe bytes. Without bases neither mode
read a successful closure, but lookahead doubled export
requests (three to six). The latency data were mixed.
