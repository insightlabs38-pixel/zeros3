# MA3181 · Clean compact restore-session IDs with exact endpoint regressions

MA3179 replicated around 45% lower actual live heap on the wide
four-session fixture in all six paired rounds. Whole signed-read
allocation rose 0.24%; the original slow timing was not reproduced
and same-code control also had a large outlier. Qualify a clean
independent patch rather than generalizing a timing win.

Keep full snapshot decode, descriptor/pin/file checks, the same 4-session
and byte cap, lookup ordering, and exact signed reopen/fallback
responses. Store canonical binary manifest UUIDs, expanding only the
selected ID. Use both physical descriptor encodings and many distinct
stored manifests, with current objects overwritten after snapshot.
Retain the existing fuzz assertion via the public-to-the-index accessor;
no weakening or bypass. Require native signed tests, race, short fuzz,
both Linux builds and exact forward/inverse reapplication of both
files. Do not combine the key-arena experiment or change defaults on
the owner branches.
