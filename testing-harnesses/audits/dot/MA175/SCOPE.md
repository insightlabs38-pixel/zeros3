# MA175: streaming metadata transport prototype

Encode a bounded 32 KiB metadata prefix as independent blocks while
leaving the complete native header, data and footer reconstructible
without alteration. Feed the unwrapped stream through the existing
native verifier/importer. Compare actual streamed sizes and CPU
against whole gzip, restore exact bytes from real releases, and
reject invalid length and truncated groups. Keep the transport
independent from core CLI and on-disk format.
