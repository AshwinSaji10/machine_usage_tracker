# Sample operator QR labels

PNG files encode the plain machine `asset_code`. The code in the image must match a machine assigned to the signed-in operator (see **Choose from list**).

| File | Payload | Notes |
|------|---------|--------|
| `SCB-014.png` | `SCB-014` | Current seeded battery scrubber |
| `VAC-027.png` | `VAC-027` | Current seeded wet/dry vacuum |
| `VAC-031.png` | `VAC-031` | Sunrise outpatient vacuum in the two-hospital demo |
| `SCB-042.png` | `SCB-042` | KIMS scrubber in the two-hospital demo |
| `VAC-048.png` | `VAC-048` | KIMS vacuum in the two-hospital demo |
| `SCTEST-SC01.png` | `SCTEST-SC01` | Legacy test sticker — stale after `relabel-demo` / current `setup-operator` |
| `SCTEST-SC02.png` | `SCTEST-SC02` | Legacy test sticker — stale after relabel |
| `UNKNOWN-999.png` | `UNKNOWN-999` | Not assigned — use to test unknown-code messaging |

Current seed asset codes from `setup-operator` / `relabel-demo`:

| Asset code | Machine name |
|------------|--------------|
| `SCB-014` | Battery scrubber – ward corridors |
| `VAC-027` | Wet/dry vacuum – OT annex |

Use a QR for the signed-in operator's hospital for a successful scan. A QR for the other hospital exercises the scope restriction.
