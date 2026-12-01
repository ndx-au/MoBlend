# Validate resource JSON against the exported schema

The schema command and the sidecar loader now use the same embedded resource schema. Check JSON data before decoding it into Go structs so field presence, explicit nulls, exact array lengths and case-sensitive keys survive validation. Integer-valued number literals are normalized before populating integer fields. Graph traversal, hashes, and the renderer's supported file roles remain separate checks.

The loader recognizes the Draft 2020-12 keywords used by the shipped resource schema. It rejects unknown schema keywords when loading the embedded contract, so extending the schema requires updating the loader and parity corpus. This keeps the release build offline with the existing standard-library toolchain.
