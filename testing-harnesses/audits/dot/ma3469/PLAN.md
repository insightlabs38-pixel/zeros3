# MA3469: signed 64 MiB bulk byte limit on the exact MA3463 source
The owner's standard TestBulkUpload_NearByteLimit explicitly skips
under -short. Independently run that one authenticated 64 MiB case
without -short, ordinary and race, on the identical stamped
bounded-scratch engine. This is an additional configured-byte-limit
receipt, not the previous full-record-count or small framing test.
