# MA4828: qualified bounded wide snapshot show writer

Pristine DF123/124 owner f6020da0439d4ae0cfb017bd66b943afba88cefd;
standalone stamp 1fedab3fe7eab52925460022798f270045adf1ab. The wide path uses a
bounded response writer after the original complete descriptor
validation. Empty/small replies use their original one-write
path. The typed summary and row JSON bytes are unchanged.

Eight ordinary and eight race groups, three focused retire-all,
Linux amd64/arm64 and exact forward/inverse. Signed wide legacy
and paged responses exactly matched the stock canonical buffer.
Largest wide write in this fixture was bounded at 32 KiB.
Early reader close didn't change the next exact signed response;
TLS verified and HTTP/2 negotiated. Existing restore and witness
checks also passed. File copies for race and both Linux outputs
used checked regular alternate scratch paths where needed.

Separate MA4824 evidence supports lower allocation on real
signed response tests. Neither early-close handling nor body
parity implies a blanket throughput/RSS improvement. This is
a standalone audit patch, not a merge or a format change.
