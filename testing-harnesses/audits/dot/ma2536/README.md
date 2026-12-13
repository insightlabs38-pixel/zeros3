# MA2536: explicitly requested large-describe gzip prototype

Apply to sealed MA2527 only in the audit checkout. The test request must
explicitly opt in as well as negotiate gzip; ordinary native clients
continue receiving the previous bytes. Responses below 128 KiB, error
responses, generic non-typed fallback and clients without compression
support keep the same path. Use the already checked full descriptor
response, retain its plain limit and verify byte-for-byte transparent
decoding and the client decoded limit. Pool writers without retaining
response-writer references. No production client enables this feature,
no persistence or new format, and no proposal to turn it on by default.

Result: both archives returned byte-identical decoded JSON, including
12 concurrent requests per archive. The old Go client path with no
explicit request stayed plain, as did a client without gzip support
and the small response control. Valid compressed responses still hit
the decoded limit at one byte below the complete body. Four focused
and two race groups passed. Go's automatic decoder is used only for
transport-added Accept-Encoding; clients setting it themselves still
have the ordinary responsibility to decode it.
