# MA974: the short SQLite staging fix qualifies under signed reads

On pristine DF64, use a size of length + one only for native SQLite partial ranges at most 16 KiB. Exact-size bytes remain unobservable until the producer succeeds. Other kinds, whole objects, and longer ranges keep the existing 256 KiB staging. Two new integrity-checked SQLite page sizes exercised 32 exact signed native responses with 206 headers, two exact native whole replays, and direct local completion/error controls. Scoped race, producer identity, DF64 descriptor, zero-fuzz reapplication, Linux amd64 and arm64 standalone builds all passed. Patch SHA-256: 19370aa38d96e505b5609d260fa6026ed1fa1101932cc1189912887489ee79d6.

The signed A/B evidence is MA975, which also evaluates the separate synchronous alternative. No full suite or production integration.
