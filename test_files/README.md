# Sample operator QR labels

PNG files encode the plain machine `asset_code`. The code in the image must match a machine assigned to the signed-in operator (see **Choose from list**).

| File | Payload | Notes |
|------|---------|--------|
| `SCTEST-SC01.png` | `SCTEST-SC01` | Matches current local DB assignment for operator testing |
| `SCTEST-SC02.png` | `SCTEST-SC02` | Second assigned sample machine |
| `UNKNOWN-999.png` | `UNKNOWN-999` | Not assigned — use to test unknown-code messaging |

`setup-operator` still seeds `SC-001` / `VC-002` in a fresh database. If you use that seed, generate QR images for those codes instead (or re-seed to match these files).
