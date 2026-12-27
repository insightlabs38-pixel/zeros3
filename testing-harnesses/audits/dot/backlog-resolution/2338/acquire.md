# Reproduce exact inputs
Official public repository LeMaterial/atompack commit 26cd667aa4b5dbf52508c281b29f09bfe8c566d9:
- docs/source/_static/data/catalysis-demo.atp SHA256 75db68bdc3ca9083b1c3ca9d8bbedd1245732971e6a26fc7e0c1171e61dc842e
- atompack-vscode/test/fixtures/groups.atp SHA256 9b31b761032aabd38ad2bc0cab3cb4460912ffdf8cd19417f681059874c59633
Read sources atompack/src/storage/header.rs, index.rs, mod.rs, soa.rs and examples/vscode_demo.py at this same commit. Do not copy their source or demo data into this audit.
Download PyPI packages atompack-db==0.4.1 (CPython 3.12 manylinux x86_64) and ase==3.30.0 (universal), both exact wheel hashes in manifest-header.json. Install atompack wheel to isolated target with --no-deps; direct native extension import avoids unrelated HF package. Backports.zstd from study2312 vendor, numpy available.
Run generate.py STUDY_DIR PATH_TO_ATOMPACK_EXTENSION with backports.zstd on PYTHONPATH and external demo binaries in STUDY_DIR. Two repeated producer runs identical. Canonical compact manifest SHA d51c4a9a11e9dc81670177029cb129054498996f2afffc2afec8fab1e8167d5f.
Split published JSON receipts permit independent comparison of every generated record. No raw scientific sample, wheel or external project source re-hosted.
