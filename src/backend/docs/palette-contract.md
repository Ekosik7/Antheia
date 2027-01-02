# Palette estimate contract: Go backend → Python image service

Status: proposed contract. The Go client (`internal/palette`) follows it and is tested against a fake service. A baseline Python service (`src/ai-service`, `modelVersion` `baseline-0`) implements it. The baseline only checks photo quality (`low_resolution`, `too_dark`, `too_bright`) and always returns no colors, no season and `uncertainty` 1. No model has been trained or evaluated, so there are no accuracy figures, and nothing here claims that an estimate is correct.

This contract fills the row "Go → Python palette estimate" in `docs/architecture/contracts.md`: validated consented image in; quality flags, tentative colors, optional season and uncertainty out.

## Who does what

- **Go** checks consent and the image before calling the service. The image is a JPEG or PNG of at most 3 MB and 6000 × 6000 pixels that decodes completely. Go is the only caller. Browsers never reach the service.
- **Python** analyses the image it receives and answers. It stores nothing: no image, no derived data, no logs with image content.
- **The user** always sees the result as a suggestion they can correct. A failure of the service never blocks the manual flow (Style DNA and closet).

## Address

Go reads the service address from `AI_SERVICE_BASE_URL`, for example `http://127.0.0.1:8090`. The value must be an `http` or `https` URL without a user name, password, query or fragment. Go adds the path below to it. The service should listen on a private address only.

## Request

```
POST /v1/palette-estimates
Content-Type: image/jpeg        (or image/png)
Accept: application/json

<raw image bytes>
```

The body is the image file itself, not JSON or multipart. There is no user or guest identifier in the request. The service does not need one.

## Response

`200 OK`, `Content-Type: application/json`, at most 64 KB:

```json
{
  "modelVersion": "baseline-0",
  "quality": {"usable": true, "flags": ["color_cast"]},
  "suggestedColors": ["#1f3a5f", "#c9a227"],
  "season": "autumn",
  "uncertainty": 0.7
}
```

| Field | Type | Rules |
|---|---|---|
| `modelVersion` | string | Required, 1–64 characters. Names the exact model or rule set, so a result can be reproduced (NFR-09) |
| `quality.usable` | boolean | `false` if the photo is not good enough for any estimate |
| `quality.flags` | array of strings | Each value from the list below, no duplicates. At least one flag when `usable` is `false` |
| `suggestedColors` | array of strings | 0–12 unique colors in lowercase `#rrggbb` format |
| `season` | string or `null` | `spring`, `summer`, `autumn`, `winter` or `null` when the service does not commit to one |
| `uncertainty` | number | From `0` (sure) to `1` (no confidence) |

When `usable` is `false`, `suggestedColors` must be empty and `season` must be `null`.

Quality flags:

| Flag | Meaning |
|---|---|
| `too_dark` | Underexposed |
| `too_bright` | Overexposed |
| `blurry` | Out of focus or motion blur |
| `low_resolution` | Too few pixels for analysis |
| `no_face` | No face found |
| `multiple_faces` | More than one face |
| `face_too_small` | Face too small in the frame |
| `color_cast` | Strong tint from the lighting, so colors are less reliable |

Anything outside this contract is rejected by Go as a broken response: unknown fields, extra JSON values, values out of range. On purpose this includes attempts to return identity, ethnicity, health or body measurements, which the project must not infer (NFR-07). Adding a field or a flag means changing this document and the Go client together.

## Errors

The service answers with a non-`200` status when it cannot produce an estimate, for example `400` for an image it cannot read or `500` for an internal fault. Go does not read or log the error body, and it does not follow redirects, so the image is never sent to another address.

| What happens | Go error | Meaning for the user |
|---|---|---|
| `AI_SERVICE_BASE_URL` is not set | `ErrNotConfigured` | Photo analysis is switched off |
| No connection, or no answer within 8 seconds | `ErrUnavailable` | Analysis is temporarily unavailable, the manual flow still works |
| Status other than `200`, including redirects | `ErrServiceFailed` | Analysis failed for this photo |
| `200` with a body that breaks this contract | `ErrBadResponse` | Same as above. This is a bug in the service |
| The request was cancelled by its caller | `context.Canceled` or `context.DeadlineExceeded` | The client stopped waiting |

The 8-second timeout follows the NFR-02 target (p95 ≤ 8 seconds for an accepted photo up to 3 MB). It is a target, not a measured result.

## Evidence

The tests in `internal/palette/palette_test.go` run against a fake service:

| Test | What it shows |
|---|---|
| `TestEstimateSendsImageAndParsesResult` | Method, path, `Content-Type` and image bytes are sent as described, and the response is parsed |
| `TestEstimateAcceptsUnusablePhoto` | A valid "unusable" answer is accepted |
| `TestEstimateRejectsBrokenContract` | 16 kinds of broken response are rejected, including an extra `ethnicity` field |
| `TestEstimateServiceErrorHidesBody` | A service error body does not appear in the Go error |
| `TestEstimateUnavailable`, `TestEstimateTimesOut` | A missing or slow service gives `ErrUnavailable` |
| `TestEstimateStopsWhenCallerCancels` | Cancelling the caller's context stops the call |
| `TestEstimateDoesNotFollowRedirects` | The image is not sent to a redirect target |
| `TestEstimateRejectsBadImageBeforeSending` | An empty or non-JPEG/PNG image is not sent at all |
| `TestNewClientValidatesAddress` | Bad service addresses are refused |

## Open questions

- Which method the baseline uses (for example, color clustering of the face region) and which data it is checked on. This needs data and an agreed photo policy, see `docs/architecture/privacy-and-data.md`.
- Whether `suggestedColors` should carry a role (for example, "accent") or stay a flat list.
- Whether Go keeps the estimate, and for how long, once photo retention is agreed.
