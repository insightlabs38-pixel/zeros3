# MA4324: price direct continuation encoding independently of reserve
Avoid standalone token string and XML scan only when writing next
continuation to the existing final buffer. Separately account for
exact known token bytes in response reserve. Preserve opaque token
version, base64 alphabet, boundary decoding and full error handling.
All bytes across base64 alignment offsets, signed small and wide
pages, long Unicode/ASCII keys, and nontruncated control.
