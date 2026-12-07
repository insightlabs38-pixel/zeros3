# MA382: Reuse owned metadata page emission buffers

The snapshot-page file writer and the namespace metadata archive writer both consume their encoded page synchronously. Let those two callers opt into an explicitly borrowed buffer whose header is reset before each page. Pre-size it from exact encoding costs, including every dictionary string. General callbacks still receive an independently owned page and may retain it. No layout, threshold, page digest, dictionary or check changes.

With 32,768 native rows in six paired in-memory builder samples per arm, page allocations fell 5.79→3.52 MB for narrow keys, 14.06→8.18 MB for wide dictionaries, and 11.44→7.45 MB for wide keys. Exact capacity sizing alone helped the wide dictionary case (14.06→11.15 MB) but did not improve either narrow shape's allocation. These are complete native page generation tests that retain a copy of output, not filesystem write benchmark claims. Every page and root byte is identical.

The selected patch has no experiment toggle, keeps the general callback lifetime, and passed native and race tests for snapshot pages, bundled paged retries, namespace archive, golden format, corruption and page limits, plus standalone build/vet and exact patch reconstruction. Apply after MA379.
