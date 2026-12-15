# MA3458: reuse the native sender's per-stream HMAC state
Current native sender repeats HMAC construction and materializes a
joined signing string for every record. Use the standard HMAC with
the same request key, exact message segmentation/digest and reset per
record, only in a single sender goroutine. The receiver, signature
validation, wire frame encoding and authorization are untouched.
Require long chained signatures byte-identical to the incumbent,
then price actual signed tiny and larger chunk transfers with the
same transport scratch on both arms; verify exact stored bodies.

Independent reference: [AWS published signed-stream example](https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sigv4-streaming.html)
provides three fixed payload signatures, including the terminator.
Both the native trial and an independent standard-library HMAC
calculation must match those public test values.
