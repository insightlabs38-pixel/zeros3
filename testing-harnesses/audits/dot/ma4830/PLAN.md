# MA4830: exact portable string sizing without double escaped encoding

MA4826 eliminated most wide frame allocation but cost a second
counting/encoding pass, especially escaped input. Check exact
JSON string byte lengths against Go's encoder without producing
a second escaped copy. Separately test using known UUID/digest
string-safe properties that the actual paged decoder has already
validated/generated. Do not use that specialized path on arbitrary
input or relax any validation. Preserve the exact SHA-256 frame
including its length and CRC32C under both forms.

Test byte pairs, seeded inputs, special Unicode/escape cases and
retained portable identity. Compare stock contiguous, previous
bounded, generic sizing, and certified digest-field candidate on
the same native synthetic plain/sparse/dense rows, normal/race.
Plan real paged store replay only after useful CPU/memory evidence.
