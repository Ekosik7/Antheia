# ANTHEIA palette service (baseline)

A small Python service that the Go backend calls to analyse a photo. It follows the contract in [src/backend/docs/palette-contract.md](../backend/docs/palette-contract.md).

## What the baseline does

Version `baseline-0` checks photo quality only:

| Flag | Rule |
|---|---|
| `low_resolution` | The shorter side is under 256 pixels |
| `too_dark` | Average brightness is under 50 on a 0–255 scale |
| `too_bright` | Average brightness is over 205 |

A photo with no flags is `usable`. These thresholds are starting values, not calibrated on real photos. The full record of this version, with its limits and what the next version needs, is in [MODEL.md](MODEL.md).

The baseline does **not** detect faces, suggest colors or choose a season. It always returns `"suggestedColors": []`, `"season": null` and `"uncertainty": 1`. No model has been trained, because there is no agreed dataset or photo policy yet, so there are no accuracy figures.

## Privacy

- The service keeps the photo in memory only while answering, and stores nothing.
- The log holds only the method, the path without its query string, and the status. Client addresses, headers and image content are not logged.
- By default it listens on `127.0.0.1`, so only programs on the same machine can reach it. Only the Go backend should call it.

## Run

Tested with Python 3.14 and Pillow 12.3.0. From this folder:

```
python -m pip install -r requirements.txt
python -m palette_service.server --port 8090
```

Then start the Go backend with the service address:

```
cd ../backend
AI_SERVICE_BASE_URL=http://127.0.0.1:8090 go run ./cmd/server
```

In PowerShell, set the variable first: `$env:AI_SERVICE_BASE_URL="http://127.0.0.1:8090"`, then `go run ./cmd/server`.

## Test

From this folder:

```
python -m unittest discover -s tests -t . -v
```

`tests/helpers.py` checks every response against the contract rules, the same rules the Go client enforces.

## Endpoints

| Method and path | Purpose |
|---|---|
| `POST /v1/palette-estimates` | Body: a JPEG or PNG file of at most 3 MB and 6000 × 6000 pixels, with `Content-Type: image/jpeg` or `image/png`. Answer: the estimate from the contract |
| `GET /health` | Returns `{"status":"ok"}` |

Errors use the statuses `400` (unreadable image, or content that does not match `Content-Type`), `411` (no `Content-Length`), `413` (over 3 MB) and `415` (other content types), each with a JSON body `{"error": "..."}`. Go turns any of them into `palette_failed` without showing the body to the user.
