# ZeroS3 Dot research state

- MA44 active. Owner d3c5643915f02108fb6ff12b2eb69daa, heartbeat 2026-12-05T06:35:41Z, lease until 2026-12-05T07:20:41Z. Closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, normal authority body scope 80004–81496 through authDeltaBody.ReadAt. DF40 0a48b3cf remains active in journal seal work; read only.
- Last MA43 cc235c57c92d218e3a22519d93543796a20384e8, exactly equivalent xdelta trials, lifecycle and signed read proof. Last LR30 0d7138c4d0dac45ca26e0e584fa729c63cdbdb6a, mixed native Zstd.
- MA44 next: read complete body-record and read scope and measure serializer capacity, bounded parser reservation, lexical path construction, and sorted enumeration independently. Avoid redoing DF39/Duet authority fixes. No tested MA44 changes at claim.
