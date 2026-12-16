# MA4316: factor URL-encoded LIST sizing and ASCII runs

Independently compare a bounded reserve informed by evenly spaced
key lengths and encoded-byte samples, and a contiguous unreserved
span append in LIST only. No change to the signer, publisher,
namespace ordering, cursor or XML escaping semantics. Use 128-key
pages plus real continuation, plain XML, short ASCII, long ASCII,
long multibyte/escape-heavy and mixed text. Retain the prior
adversarial UTF-8/controls URL suite. Report any CPU reversals,
not only heap allocation on the expensive page.
