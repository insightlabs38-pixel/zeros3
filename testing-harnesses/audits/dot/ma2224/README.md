# MA2224: Actual offload with inline and paged active multipart roots

Run the clean MA2218 planner with a grouped source journal and the supported multipart page feature. Upload one small inline part and one larger paged part through the signed endpoint. Move the cold packs, apply and verify offload, reopen, confirm both page forms are still recorded, then complete both uploads and read signed current objects.

Two physical packs offloaded and read back for verification (18,024,196 bytes). Completing/retrieving the two resumed objects used 69 origin GETs and returned the exact original input bytes. This isolates a root type not covered by the version/snapshot positive fixtures; no part or journal format change.
