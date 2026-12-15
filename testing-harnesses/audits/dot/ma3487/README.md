# MA3487: combined receiver keeps exactly the verified compressed prefix
The existing signer and framing sent a syntactically valid DEFLATE
member that decoded to wrong equal-length content. The expected SHA-256
check rejected it; the first correct decoded member persisted exactly,
the unverified two-member suffix remained absent, and the signed valid
retry read back all three exact bodies. Normal and race both passed
on the identical stamped MA3486 engine. No previous test or build was
repeated. This is a separate focused qualification, not a patch.
