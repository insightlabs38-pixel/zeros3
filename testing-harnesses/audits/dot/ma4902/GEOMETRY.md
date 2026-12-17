# MA4902 hosted size-control check

Independent JSON geometry check, including non-ASCII names, escaped
metadata, nil and empty lists, and a boundary at the native 16 MiB
request cap. 505 small cases matched the complete model encoder.
Canonical digest strings are validated by the existing Go planner;
this separate calculation does not prove Go wire parity or CPU gains.

| References | Encoded bytes | Fits |
|---:|---:|---|
| 180395 | 16777044 | yes |
| 180396 | 16777137 | yes |
| 180397 | 16777230 | no |

The native Go test independently matches the full typed encoder for
its own fixtures and signs the unchanged commit planning path.
