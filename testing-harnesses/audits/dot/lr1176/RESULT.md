# LR1176 result: keep buffered receive on wide replies

Go 1.27.0 default build exposes encoding/json/v2 (13 files). The controlled
comparison used the experiment setting for both controls and the stream
arm; the stream uses the v1 compatibility options. Thirteen canonical/
compatibility inputs agreed in all three runs, including duplicate keys,
case matching, malformed JSON, invalid UTF-8 and trailing values. This was
typed equality or agreement on acceptance, not error-message equality.

Both stock controls use the exact extracted readPeerBody with known length
and then json.Unmarshal. Candidate uses UnmarshalRead with the v1 options
and bounded reader. These are isolated local parser/allocation results,
not peak heap, complete peer behavior, or an application change.

| Refs | Reader fragment | Buffered median MB | Stream median MB | Buffered ms | Stream ms |
|---:|---:|---:|---:|---:|---:|
| 128 | 1024 | 0.029 | 0.016 | 0.059 | 0.059 |
| 128 | 16384 | 0.029 | 0.016 | 0.056 | 0.058 |
| 3073 | 1024 | 0.724 | 1.486 | 1.271 | 1.547 |
| 3073 | 16384 | 0.724 | 1.486 | 1.481 | 1.781 |
| 8193 | 1024 | 2.011 | 3.337 | 5.187 | 9.101 |
| 8193 | 16384 | 2.010 | 3.337 | 4.745 | 4.495 |
| 32768 | 1024 | 8.992 | 14.323 | 19.472 | 15.828 |
| 32768 | 16384 | 8.991 | 14.323 | 13.594 | 14.779 |

Small inputs saved one buffer; medium/large cases allocated substantially
more. The wide allocation outcome reverses the premise, so no production
receiver substitution. The next useful question is which internal buffers
grew on array nesting, before considering a different parser design.
