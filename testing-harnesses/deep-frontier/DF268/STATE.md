# DF268 state

- Status: ACTIVE. Contributor slot 1 of DF268-DF271; DF271 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df268-bdf863ac268f. Lease claimed 2027-01-02T12:02:08Z, expires 2027-01-02T16:02:08Z.
- Baseline pin: research/next cd62e7e792a79ee058d6b00142d87c5ba508c3fa (DF264_COMPLETE DF265_COMPLETE DF266_COMPLETE DF267_COMPLETE DF264_DF265_DF266_DF267_INTEGRATED, all leases released),
  engine blob 08ae5dfe8dfbe46c8d827c5d97676c5ae8282722. Gates there (DF267 raw/gate.txt): fast 217 s and authority 1149 s, both PASS on d4848e63.
- Predecessor slot DF264: DF264_READY 65326a2c, released, integrated in the pin. No recovery needed. Launched 2027-01-02 (America/New_York), within EX-2026-12-22-01.

## Selected scope (section 16zz30; 16zz31-16zz33 are left to DF269-DF271)
1. A type `document` of fields of typed collections (16zz6): any JSON value in one canonical binary form with directories, so that equal values have equal bytes and a path is followed without parsing the rest. Transactions, forks, merges, archives, diff and retention are those of typed collections.
2. Paths (a part of RFC 9535, RFC 6901 pointers) with the places of [*] steps, so that what is true of one element is never put together from two; large documents are read by verified chunks.
3. `zeros3 document`: import (duplicate names refused, first or last; the original bytes kept beside the document on request), put, get, project, scan, generation-pinned export and check. Conditions by paths in the expressions of 16zz18.
Baseline: the JSON text as an opaque field, and typed rows. Invariant: bytes are a function of the value alone; numbers are exact. Independent: code/zdoc.py (Python json with exact numbers, and the stored form from its description).

## For the group
- SQL functions over documents are DF271's. A document column casts to text (its canonical JSON), so that functions over text take it; names here begin with doc or Doc; TypedDocument is type 14.

## Progress
- The form, its reader and the paths were prototyped in scratch while DF267 was open; nothing was put into an engine before the pin.
- Next: the section on the pin, tests, lab, report, READY.
