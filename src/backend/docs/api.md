# ANTHEIA backend API

This document describes the HTTP API that the Go backend in `src/backend` serves today. Every route, field, limit and error code below exists in the code. The examples were taken from a running server. `TestAPIDocMatchesRouter` checks that the routes and methods listed here match the router.

Not available yet: recommendations, feedback, history, catalog and accounts. They are not described here. Photo analysis works with the baseline Python service in `src/ai-service`, which checks photo quality only and returns no colors or season yet. Without that service the analysis route answers 503.

## Basics

- Base URL for local runs: `http://localhost:8080`. Set another address with the `BACKEND_LISTEN_ADDR` environment variable, for example `BACKEND_LISTEN_ADDR=127.0.0.1:9000`.
- Request and response bodies are JSON (`application/json; charset=utf-8`). The only exception is the photo upload, whose body is the raw image file.
- Photo analysis uses the Python image service at `AI_SERVICE_BASE_URL`. If the variable is empty, analysis is off and only that route answers 503. If it is not a valid http or https URL, the server does not start.
- Data is kept in server memory. A restart deletes all guests and their data.
- All times are UTC in RFC 3339 format with whole seconds, for example `2026-12-27T10:08:56Z`.

### Guest session

There are no accounts. A client first calls `POST /api/v1/guests` and stores the returned `guestId`. Every route under `/api/v1/` except `POST /api/v1/guests` requires this header:

```
X-Guest-ID: 8e7c1249e39f61eccb869a3258c7ccb8
```

The ID is 32 lowercase hex characters. Treat it like a password: anyone who has it can read and change that guest's data. A guest sees only their own data. Another guest's item or photo answers 404, exactly as a missing one does.

| Problem | Status | Code |
|---|---|---|
| Header is missing | 401 | `missing_guest_id` |
| Wrong format or unknown ID | 401 | `invalid_guest_id` |

### Errors

Every error uses the same shape:

```json
{"error":{"code":"item_not_found","message":"closet item not found"}}
```

Clients should check `code`. `message` is a short English text for developers and can change. Validation errors also include `fields`, which maps a field name to its problem:

```json
{"error":{"code":"validation_failed","message":"some fields are invalid","fields":{"dislikedColors":"color \"red\" cannot be both preferred and disliked","sizes.top":"must be at most 16 characters"}}}
```

These errors can come from any route:

| Situation | Status | Code |
|---|---|---|
| Unknown path | 404 | `not_found` |
| Method not supported by the route. The `Allow` header lists the supported methods | 405 | `method_not_allowed` |
| Body is not valid JSON, or contains more than one JSON value | 400 | `invalid_json` |
| Body has a field the route does not know, for example `"isAdmin": true` | 400 | `unknown_field` |
| JSON body is larger than 64 KB | 413 | `body_too_large` |
| Unexpected server error. Details are never sent to the client | 500 | `internal_error` |

### Text normalization

Before saving, the server trims spaces around every text value. Styles, colors, closet categories and item styles are also lower-cased, so `" Casual "` is saved as `"casual"`. Sizes and region keep their case. Responses always return the saved, normalized values.

### Response headers

Every response, including errors, carries `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Cache-Control: no-store` and `Referrer-Policy: no-referrer`.

## Health

### GET /health

Shows that the server is running. No guest header is needed.

Response `200`:

```json
{"status":"ok"}
```

## Guests

### POST /api/v1/guests

Creates a guest session. No body, no guest header.

Response `201`:

```json
{"guestId":"8e7c1249e39f61eccb869a3258c7ccb8"}
```

| Status | Code | When |
|---|---|---|
| 503 | `guest_limit_reached` | The server already holds 10,000 guests |

## Style DNA

The guest's style preferences. Each guest has one profile.

| Field | Type | Rules |
|---|---|---|
| `styles` | array of strings | At most 20 items, each 1–40 characters, no duplicates |
| `preferredColors` | array of strings | Same rules as `styles` |
| `dislikedColors` | array of strings | Same rules. A color cannot be in both `preferredColors` and `dislikedColors` |
| `sizes` | object | `top`, `bottom`, `dress`, `shoes`: strings, each at most 16 characters, may be empty |
| `region` | string | At most 64 characters, may be empty |

All fields are optional. A missing field is saved as empty.

### GET /api/v1/style-dna

Returns the guest's profile. A new guest gets an empty profile, not an error.

Response `200`:

```json
{"styles":[],"preferredColors":[],"dislikedColors":[],"sizes":{"top":"","bottom":"","dress":"","shoes":""},"region":""}
```

### PUT /api/v1/style-dna

Replaces the whole profile. Fields left out of the body become empty.

Request:

```json
{"styles":[" Casual ","minimal"],"preferredColors":["navy","beige"],"dislikedColors":["neon green"],"sizes":{"top":"M","bottom":"28","dress":"","shoes":"38"},"region":"Almaty"}
```

Response `200` returns the saved profile:

```json
{"styles":["casual","minimal"],"preferredColors":["navy","beige"],"dislikedColors":["neon green"],"sizes":{"top":"M","bottom":"28","dress":"","shoes":"38"},"region":"Almaty"}
```

| Status | Code | When |
|---|---|---|
| 400 | `validation_failed` | A field breaks a rule. Nothing is saved |

## My Closet

Garments the guest owns.

| Field | Type | Rules |
|---|---|---|
| `id` | string | Set by the server. An `id` in a request body is ignored |
| `category` | string | Required. One of `top`, `bottom`, `dress`, `shoes` |
| `colors` | array of strings | Required. 1–10 items, each 1–40 characters, no duplicates |
| `size` | string | Optional, at most 16 characters |
| `style` | string | Optional, at most 40 characters |

A guest can store at most 200 items.

### GET /api/v1/closet/items

Lists the guest's items, oldest first. An empty closet returns `{"items":[]}`.

Response `200`:

```json
{"items":[{"id":"28b97c1bc6a50f4ee41994c82aa21562","category":"top","colors":["white","navy"],"size":"M","style":"casual"}]}
```

### POST /api/v1/closet/items

Adds an item.

Request:

```json
{"category":"Top","colors":["White","navy"],"size":"M","style":"casual"}
```

Response `201` returns the saved item with its new `id`:

```json
{"id":"28b97c1bc6a50f4ee41994c82aa21562","category":"top","colors":["white","navy"],"size":"M","style":"casual"}
```

| Status | Code | When |
|---|---|---|
| 400 | `validation_failed` | A field breaks a rule |
| 409 | `closet_full` | The guest already has 200 items |

### GET /api/v1/closet/items/{id}

Returns one item, in the same shape as above.

| Status | Code | When |
|---|---|---|
| 404 | `item_not_found` | No item with this ID belongs to the guest |

### PUT /api/v1/closet/items/{id}

Replaces the item. The body has the same fields as for creation. The item keeps the ID from the URL. Response `200` returns the saved item.

| Status | Code | When |
|---|---|---|
| 400 | `validation_failed` | A field breaks a rule. The item is unchanged |
| 404 | `item_not_found` | No item with this ID belongs to the guest |

### DELETE /api/v1/closet/items/{id}

Deletes the item. Response `204` with an empty body.

| Status | Code | When |
|---|---|---|
| 404 | `item_not_found` | No item with this ID belongs to the guest, or it is already deleted |

## Photo consent

Whether the guest agrees to photo processing. A new guest has not consented. Photo upload is refused until consent is `true`.

### GET /api/v1/photo-consent

Response `200` for a new guest:

```json
{"photoProcessing":false,"updatedAt":null}
```

`updatedAt` is the time of the last change, or `null` if consent was never set.

### PUT /api/v1/photo-consent

Gives (`true`) or withdraws (`false`) consent. The field is required and must be a boolean.

Request:

```json
{"photoProcessing":true}
```

Response `200`:

```json
{"photoProcessing":true,"updatedAt":"2026-12-27T10:08:56Z"}
```

| Status | Code | When |
|---|---|---|
| 400 | `validation_failed` | `photoProcessing` is missing or `null` |

Withdrawing consent blocks new uploads. It does not delete photos that were already uploaded: delete those with `DELETE /api/v1/photos/{id}`.

## Photos

Photos are private to the guest. No route returns the image bytes, only their details:

| Field | Type | Meaning |
|---|---|---|
| `id` | string | Photo ID |
| `format` | string | `jpeg` or `png` |
| `width`, `height` | number | Size in pixels |
| `size` | number | Size in bytes of the stored file, after metadata removal |
| `createdAt` | string | Upload time |

### POST /api/v1/photos

Uploads one photo. The body is the image file itself, not JSON and not a multipart form:

```
curl -X POST -H "X-Guest-ID: <guestId>" --data-binary @photo.jpg http://localhost:8080/api/v1/photos
```

The server detects the type from the file content, not from its name or `Content-Type`.

Before storing, the server removes metadata without changing any pixel: EXIF (which can hold GPS coordinates, the camera model and the time the photo was taken), XMP, IPTC, comments, PNG text chunks and anything after the end of the image. The color profile is kept. Only the cleaned file is stored and sent for analysis, so `size` can be smaller than the uploaded file. The EXIF orientation is removed too, so a phone photo may be stored rotated.

Response `201`:

```json
{"id":"271a73c10556abed25dfeb585c4731a6","format":"jpeg","width":64,"height":48,"size":870,"createdAt":"2026-12-27T10:08:56Z"}
```

| Status | Code | When |
|---|---|---|
| 403 | `consent_required` | Photo consent is not `true`. The file is not read |
| 413 | `file_too_large` | The file is larger than 3 MB (3,145,728 bytes) |
| 415 | `unsupported_type` | The file is not JPEG or PNG, or is empty |
| 400 | `dimensions_too_large` | Width or height is over 6000 pixels |
| 400 | `corrupt_image` | The file cannot be decoded |
| 400 | `body_read_failed` | The upload broke off |
| 409 | `photo_limit_reached` | The guest already has 3 photos. Delete one first |
| 503 | `storage_full` | The server holds 256 MB of photos in total |

### GET /api/v1/photos

Lists the guest's photos, oldest first. With no photos: `{"photos":[]}`.

Response `200`:

```json
{"photos":[{"id":"271a73c10556abed25dfeb585c4731a6","format":"jpeg","width":64,"height":48,"size":870,"createdAt":"2026-12-27T10:08:56Z"}]}
```

### GET /api/v1/photos/{id}

Returns the details of one photo, in the same shape as an upload response.

| Status | Code | When |
|---|---|---|
| 404 | `photo_not_found` | No photo with this ID belongs to the guest |

### DELETE /api/v1/photos/{id}

Deletes the photo from server memory and frees its place in the guest's limit. Response `204` with an empty body.

| Status | Code | When |
|---|---|---|
| 404 | `photo_not_found` | No photo with this ID belongs to the guest, or it is already deleted |

### POST /api/v1/photos/{id}/palette-estimate

Asks the image service for a tentative color palette for one of the guest's photos. No request body. The result is a suggestion for the user to check and correct. It is not saved on the server. Field rules are in [palette-contract.md](palette-contract.md).

Consent is checked again on every call. If the guest withdrew consent after uploading, the photo is not analysed.

Response `200`:

```json
{"photoId":"271a73c10556abed25dfeb585c4731a6","estimate":{"modelVersion":"baseline-0","quality":{"usable":true,"flags":[]},"suggestedColors":["#1f3a5f"],"season":"autumn","uncertainty":0.7}}
```

If the photo is not good enough, `quality.usable` is `false`, `quality.flags` says why (for example `no_face`), `suggestedColors` is empty and `season` is `null`. This is still a `200` response.

| Status | Code | When |
|---|---|---|
| 403 | `consent_required` | Photo consent is not `true` |
| 404 | `photo_not_found` | No photo with this ID belongs to the guest |
| 503 | `palette_unavailable` | Analysis is off, or the image service did not answer within 8 seconds |
| 502 | `palette_failed` | The image service returned an error or an invalid answer |

In both 5xx cases the rest of the API keeps working: the client should offer the manual Style DNA flow.

## Limits

| Limit | Value | Error |
|---|---|---|
| Guests on the server | 10,000 | 503 `guest_limit_reached` |
| JSON body | 64 KB | 413 `body_too_large` |
| Closet items per guest | 200 | 409 `closet_full` |
| Photo file | 3 MB, JPEG or PNG, at most 6000 × 6000 pixels | 413, 415 or 400 |
| Photos per guest | 3 | 409 `photo_limit_reached` |
| Photo storage on the server | 256 MB | 503 `storage_full` |
