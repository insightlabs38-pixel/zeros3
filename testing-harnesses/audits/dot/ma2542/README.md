# MA2542: reuse a digest string only after exact canonical comparison

MA2540 isolates normalization. Decode and validate the same way first;
encode the canonical spelling into a small stack array and return the
input string only if it exactly matches. Uppercase still returns the
same lowercase value. Native coverage uses real signed descriptions and
negotiates the complete authentic rosters in lowercase and uppercase;
the signed responses must have the same exact missing bitmap. No hash,
validation, ordering or protocol changes.

Result: the complete signed release rosters produced the same native
missing bitmaps in lowercase and uppercase. Canonical normalization
of 80 curl rows went from 9.3–10.7 to 5.6 µs and 10.2 KB→zero; the
185-row CMake roster went from 23.1–23.8 to 12.8 µs and 23.7 KB→zero.
These are digest-method timings on actual rosters, not pipeline wall
times. Three focused and two race groups passed.
