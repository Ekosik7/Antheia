# Model record: baseline-0

This record describes the analysis that the palette service returns as `"modelVersion": "baseline-0"`. It exists so that any result can be traced to the exact rules that produced it (NFR-09). `tests/test_model_record.py` checks that the values below match the code.

## Summary

| Item | Value |
|---|---|
| Version | `baseline-0` |
| Code | `palette_service/quality.py` |
| Type | Fixed rules. Not trained, no learned parameters |
| Randomness | None. The same image always gives the same result, so no seed is needed |
| Dependencies | Python, Pillow 12.3.0 (`requirements.txt`) |
| Evaluation | None yet. No accuracy, precision or latency figures exist |

To find the exact commit for this version, run `git log --format="%h %ad %s" -S 'MODEL_VERSION = "baseline-0"' -- src/ai-service/palette_service/quality.py`.

## Intended use

Tell the user, before any palette analysis exists, whether a photo is too small, too dark or too bright, so they can take a better one. The result is a hint. It never blocks the manual Style DNA flow.

Not for:

- choosing a color season or suggesting colors: the baseline always returns none;
- detecting faces or judging whether a photo shows a person;
- inferring identity, ethnicity, health, age, gender or body measurements. The project must not infer these (NFR-07), and the contract has no fields for them.

## Input and output

Input: one JPEG or PNG image of at most 3 MB and 6000 × 6000 pixels, already checked by the Go backend and checked again by the service.

Output, following [palette-contract.md](../backend/docs/palette-contract.md):

- `quality.flags`: the flags from the rules below, in that order;
- `quality.usable`: `true` only when there are no flags;
- `suggestedColors`: always `[]`;
- `season`: always `null`;
- `uncertainty`: always `1`, because the baseline makes no palette claim.

## Rules

| Flag | Rule | Constant in code |
|---|---|---|
| `low_resolution` | The shorter side of the image is under 256 pixels | `MIN_SIDE = 256` |
| `too_dark` | Average brightness is under 50 | `DARK_LUMA = 50.0` |
| `too_bright` | Average brightness is over 205 | `BRIGHT_LUMA = 205.0` |

Brightness is the mean of Pillow's `L` (luma) channel on a 0–255 scale. It is measured on a copy reduced to fit 512 × 512 pixels (`ANALYSIS_SIDE = 512`), which keeps processing fast and gives nearly the same mean as the full image. Images in other modes (grayscale, palette, RGBA, CMYK, 16-bit) are converted to RGB first. A photo can be both `low_resolution` and dark or bright, but not dark and bright at once.

Where the numbers come from: they are round starting values, not measurements. 50 and 205 are about 20% and 80% of the brightness range. None of them has been checked against real photos, because there is no agreed set of test photos yet.

## Known limitations

- The brightness check uses the whole image. A well-lit face on a dark background can be flagged `too_dark`, and a dark face against a bright wall may pass.
- The resolution check uses the whole image, not the face, so a large photo with a tiny face passes.
- The baseline does not detect blur, color casts, faces or multiple faces, although the contract has flags for them (`blurry`, `color_cast`, `no_face`, `multiple_faces`, `face_too_small`).
- Pure synthetic images were used in tests. Behaviour on real photos is unknown.

## What the next version needs

Before a version that suggests colors or a season can be built or claimed to work:

1. An agreed photo policy: consent wording, retention and deletion, see `docs/architecture/privacy-and-data.md`.
2. A dataset gathered under that policy, with its size, source and split recorded.
3. Labels: which photos are unusable and why, and, for palettes, reference colors from people the team agrees are qualified.
4. Metrics agreed in advance: precision and recall for each quality flag on held-out photos; agreement with the reference palettes; p95 processing time on at least 30 representative photos, compared with the NFR-02 target of 8 seconds.
5. A record like this one for the new version, with the measured results.

## Versioning rule

Any change to a rule, a threshold, the brightness method or the output is a new version (`baseline-1`, and so on). Change `MODEL_VERSION` in `quality.py`, add a new record, and keep this one unchanged, so earlier results stay traceable.

## History

| Version | Change |
|---|---|
| `baseline-0` | First version: quality checks only, no palette |
