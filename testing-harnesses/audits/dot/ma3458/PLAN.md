# MA3458: reuse the native sender's per-stream HMAC state
Current native sender repeats HMAC construction and materializes a
joined signing string for every record. Use the standard HMAC with
the same request key, exact message segmentation/digest and reset per
record, only in a single sender goroutine. The receiver, signature
validation, wire frame encoding and authorization are untouched.
Require long chained signatures byte-identical to the incumbent,
then price actual signed tiny and larger chunk transfers with the
same transport scratch on both arms; verify exact stored bodies.
