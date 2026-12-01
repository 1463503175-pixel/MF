# MF v1.0.0 · Release verification

Published: 2026-12-01

- [Original Windows package](https://github.com/1463503175-pixel/MF/releases/download/v1.0.0/MF-Windows-x64.zip)
- ZIP SHA-256: `0ae360c190bf72436c5e7ff0495dd93b6f2c3340ddc637858b5f3a339f35f9b5`
- Original MF.exe SHA-256: `5dfdcd36cccad38e0ce321f32ae244d4d09eb6e1219bc74a14453b92051afd50`
- Original bundled manifest: 1002/1068 exact matches; 62 newline-only mismatches; 4 other mismatches. Original manifest retained unchanged; see inventory for details.
- Restored repository files: 951 changed (951 newline-only), 0 added, 0 removed from the previous runtime tree.
- Project Python syntax: 114 files; JavaScript syntax: 3 files.
- Source provenance: existing source tree from upload commit 1128c20b720d772520f9fc07886a543b1598dd82; not asserted to reproduce released binary.

The Windows executable and its adjacent fluent directory are an inseparable runtime distribution. Git stores their original release bytes without line-ending conversion. The source tree is separately recorded; no claim of byte-identical rebuild or actual ANSYS/Windows acceptance is made.

[Detailed inventory](release_inventory.json) · [File hashes](../SHA256SUMS.txt)
