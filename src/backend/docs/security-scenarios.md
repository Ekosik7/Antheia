# Backend security scenarios

Scope: the Go backend in `src/backend` (epics ANT-5 and ANT-11). Each scenario lists the threat, the protection that exists in the code, and the evidence for it. Evidence is either an automated test that passes with `go test ./...` or a manual check with its date. A scenario without evidence is listed under "Not covered", not in the table.

Status at the time of writing: all tests listed here pass. This document describes the current in-memory backend. It is not a penetration test or a legal privacy assessment.

## How to reproduce

```
cd src/backend
go test -count=1 -v ./...
```

Run one scenario's test with `go test -count=1 -v -run TestPhotoAccessIsPerGuest ./...`.

## Access model

There are no accounts. A client calls `POST /api/v1/guests` and receives a guest ID: 32 hex characters from 16 bytes of `crypto/rand`. Every other `/api/v1/` route requires that ID in the `X-Guest-ID` header. All data (Style DNA, closet items, photo consent, photos) is stored per guest ID, and the server reads the owner only from the validated header, never from the request body or URL.

## Scenarios

### Guest identity

| ID | Threat | Protection | Evidence | Requirement |
|---|---|---|---|---|
| S-01 | A request without a guest ID reads or changes data | `requireGuest` returns 401 `missing_guest_id` before any handler runs | `TestStyleDNARequiresGuestID`, `TestClosetRequiresGuestAndAllowedMethod`, `TestPhotoUploadIsProtected`, `TestPhotoAccessIsPerGuest` | NFR-05 |
| S-02 | A forged, malformed or unknown guest ID is accepted | The ID must match `^[0-9a-f]{32}$` and exist in the registry, otherwise 401 `invalid_guest_id`. Malformed and unknown IDs get the same answer | `TestStyleDNARequiresGuestID` (`bad id!`, `guest-aaaa-1111`, unknown ID), `TestClosetRejectsUnregisteredGuest`, `TestExistsRejectsUnknownID` | NFR-05 |
| S-03 | An attacker guesses another guest's ID | IDs carry 128 random bits from `crypto/rand` | `TestCreateIssuesUniqueRandomIDs` checks format and uniqueness of 100 IDs. Unpredictability comes from `crypto/rand`, not from a statistical test | NFR-05 |
| S-04 | Mass guest creation fills server memory | At most 10,000 guests, then 503 `guest_limit_reached` | `TestCreateStopsAtLimit`, `TestCreateGuestStopsAtLimit` | NFR-05 |

### Access to other guests' data (IDOR)

| ID | Threat | Protection | Evidence | Requirement |
|---|---|---|---|---|
| S-05 | Guest B reads guest A's Style DNA | Profiles are stored by owner, and the owner comes only from the header | `TestStyleDNAGuestsDoNotSeeEachOther` | NFR-05 |
| S-06 | Guest B lists, reads, changes or deletes guest A's closet item by its ID | Every lookup uses owner + item ID. A foreign item answers 404 `item_not_found`, and A's item is unchanged afterwards | `TestClosetGuestsCannotTouchEachOthersItems`, `TestMemoryRepositoryIsolatesOwners` | NFR-05 |
| S-07 | Guest B lists, reads or deletes guest A's photo | Every lookup uses owner + photo ID. A foreign photo and a missing photo give a byte-identical 404 `photo_not_found`, so B cannot learn that the photo exists | `TestPhotoAccessIsPerGuest`, `TestStoreIsolatesOwners`, `TestStoreDelete` | NFR-05, NFR-06 |
| S-08 | A client changes an item's ID through the request body | On update the server keeps the ID from the URL and ignores an ID in the body | `TestClosetFullLifecycle` (body ID `spoofed` is ignored) | NFR-05 |

### Request input

| ID | Threat | Protection | Evidence | Requirement |
|---|---|---|---|---|
| S-09 | Mass assignment through extra JSON fields, for example `"isAdmin": true` | `DisallowUnknownFields`, so 400 `unknown_field`, and nothing is saved | `TestDecodeRejectsUnsafeBodies` (`unknown field`) | NFR-05 |
| S-10 | An oversized or ambiguous JSON body | JSON bodies are capped at 64 KB (413 `body_too_large`). A body must hold exactly one JSON object (400 `invalid_json`) | `TestDecodeRejectsUnsafeBodies` (`too large`, `two objects`, `trailing garbage`), `TestStyleDNAPutRejectsInvalidJSON` | — |
| S-11 | Invalid or oversized field values are stored | Values are trimmed and lower-cased, then validated: list sizes, lengths, duplicates, allowed categories, and a color cannot be both preferred and disliked. Errors are returned per field | `TestStyleDNAPutReturnsFieldErrors`, `TestValidateRejectsInvalidFields`, `TestValidateRejectsInvalidItems`, `TestClosetCreateRejectsInvalidItem` | NFR-07 |
| S-12 | Unexpected methods or paths reach handler code | Each route lists its methods. Others get 405 with an `Allow` header. Unknown paths get a JSON 404 | `TestHealthRejectsOtherMethods`, `TestStyleDNARejectsOtherMethods`, `TestUnknownRouteReturnsJSONError`, `TestPhotoUploadIsProtected` | — |

### Photo consent and photo handling

| ID | Threat | Protection | Evidence | Requirement |
|---|---|---|---|---|
| S-13 | A photo is processed without consent | Consent defaults to "not consented". Upload checks consent first and returns 403 `consent_required` without reading a single byte of the photo | `TestPhotoUploadRequiresConsent` (asserts the body was never read), `TestConsentDefaultsToNotConsented`, `TestDefaultIsNotConsented` | FR-05, NFR-06 |
| S-14 | Consent is assumed from a missing or vague value | `photoProcessing` must be an explicit `true` or `false`, otherwise 400 | `TestConsentRequiresExplicitValue` | FR-05 |
| S-15 | Withdrawn consent still allows uploads | Upload checks the current consent on every request | `TestPhotoUploadRequiresConsent`, `TestConsentGrantThenWithdraw`, `TestSaveGrantAndWithdraw` | FR-05 |
| S-16 | One guest's consent is used for another guest | Consent is stored per guest | `TestPhotoUploadConsentIsPerGuest`, `TestConsentIsPerGuestAndProtected`, `TestConsentIsPerOwner` | FR-05 |
| S-17 | A malicious file: a renamed non-image, a broken image, an image that decodes to huge dimensions, or a file over the size limit | Read at most 3 MiB + 1 byte. The type is detected from content (JPEG or PNG only), dimensions (at most 6000 px) are checked before the full decode, then the whole image is decoded | `TestPhotoUploadRejectsInvalidFiles`, `TestValidateRejectsUnsupportedTypes`, `TestValidateRejectsCorruptImage`, `TestValidateRejectsHugeDimensions`, `TestValidateRejectsTooLargeFile` | NFR-06 |
| S-18 | Photo bytes are exposed through the API | Responses carry only metadata (ID, format, width, height, size, time). No endpoint returns the bytes | `TestPhotoUploadAcceptsJPEGAndPNG`, `TestPhotoListAndGet`, `TestStoreListHidesDataAndKeepsOrder` | NFR-06 |
| S-19 | A deleted photo stays retrievable | `DELETE` returns 204. Afterwards GET, a repeated DELETE and the list do not show the photo. The stored bytes are overwritten with zeros before the record is removed | `TestPhotoDelete`, `TestStoreDelete` (checks that the bytes are zeros) | FR-09, NFR-06 |
| S-26 | A photo is analysed after consent was withdrawn, or another guest's photo is analysed | The analysis route checks the current consent and the photo owner before calling the image service. A foreign photo answers the same 404 as a missing one | `TestPaletteEstimateRequiresCurrentConsent`, `TestPaletteEstimateOnlyForOwnPhoto` | FR-05, NFR-05, NFR-06 |
| S-27 | The image service sends back unexpected personal attributes or receives the photo at another address | Go accepts only the fields in the palette contract, rejects anything else, and does not follow redirects | `TestEstimateRejectsBrokenContract` (includes an `ethnicity` field), `TestEstimateDoesNotFollowRedirects` | NFR-07 |
| S-28 | An image service failure breaks the backend or leaks details | A missing or failing service gives 503 or 502 with a generic message. Other routes keep working. The log records only the error kind | `TestPaletteEstimateWhenServiceIsOff`, `TestPaletteEstimateMapsServiceErrors`, `TestPaletteEstimateLogsNoPersonalData`, `TestEstimateServiceErrorHidesBody` | NFR-06 |
| S-29 | A stored photo reveals where and when it was taken, or the device used | On upload the server keeps only the parts of a JPEG or PNG needed to show the image and its colors. EXIF (including GPS), XMP, IPTC, comments, PNG text chunks and data after the end of the image are removed. Pixels do not change. Only the cleaned file is stored and sent to the image service | `TestLoadRemovesMetadataFromRealFiles` (Pillow-made JPEG, progressive JPEG and PNG with GPS, camera model, XMP and text), `TestPhotoUploadStoresFileWithoutMetadata`, `TestStripDropsDataAfterTheImage`, `TestStripRejectsBrokenStructure`, `TestStripSurvivesDamagedFiles`. Manual check on 2027-01-02: Pillow reads 0 EXIF tags and identical pixels in the cleaned files; 30 s of `go test -fuzz FuzzStripMetadata` (5.4 million inputs) found no crash | NFR-06, NFR-07 |

### Resource exhaustion

| ID | Threat | Protection | Evidence | Requirement |
|---|---|---|---|---|
| S-20 | One guest fills memory with data | 200 closet items per guest (409 `closet_full`), 3 photos per guest (409 `photo_limit_reached`). Deleting a photo frees its slot | `TestClosetReturnsConflictWhenFull`, `TestMemoryRepositoryStopsAtItemLimit`, `TestPhotoUploadLimitPerGuest`, `TestPhotoDeleteFreesGuestLimit` | — |
| S-21 | Many guests together fill photo memory | 256 MiB of photos in total, then 503 `storage_full`. Deleting frees space | `TestStoreLimits`, `TestStoreDelete` | — |

### Errors, logs and secrets

| ID | Threat | Protection | Evidence | Requirement |
|---|---|---|---|---|
| S-22 | Internal error details reach the client | Internal errors and panics return only 500 `internal_error` | `TestPanicReturnsGenericError`, `TestInternalErrorHidesDetails` | NFR-04 |
| S-23 | Logs record secrets or personal data | A panic log holds the method, the route pattern (for example `/api/v1/photos/{id}`) and only Go runtime error text. The request path, query, body, `X-Guest-ID` and custom panic values are not logged. Successful and rejected requests write no log lines | `TestPanicLogHidesRequestData`, `TestPanicLogHidesUnusualMethod`, `TestPanicLogKeepsRuntimeErrors`, `TestNormalRequestsWriteNoLogs` | NFR-04, NFR-07 |
| S-24 | Browser-side attacks: MIME sniffing, clickjacking, caching of personal data, referrer leaks | Every response, including errors, carries `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Cache-Control: no-store`, `Referrer-Policy: no-referrer` | `TestSecurityHeadersOnEveryResponse` (200, 401, 404 and 405 responses) | — |
| S-25 | Secrets are committed to Git | The backend reads no secrets (only `BACKEND_LISTEN_ADDR`). `.gitignore` excludes `.env`, `.env.*`, `*.pem` and `*.key` | Manual check on 2026-12-25 at commit `04886d2`: all 15 commits on all branches scanned for AWS, GitHub, PEM private key, OpenAI, Slack and Google key formats, with no matches. `git check-ignore` confirms the patterns. Repeat this check before release | NFR-04 |

## Not covered

These are known gaps. None of them is claimed as done.

- **HTTPS/TLS (NFR-04).** The server listens on plain HTTP. TLS belongs to deployment (ANT-12).
- **Slow clients.** `cmd/server/main.go` sets read-header, read, write and idle timeouts. No automated test confirms them.
- **The guest ID works like a password and never expires.** Anyone who has the ID has full access to that guest's data. Accounts and passwords are not implemented.
- **No per-client rate limiting.** Only the global caps in S-04, S-20 and S-21 exist.
- **No CORS policy.** No browser front end is connected yet, so browsers apply their default same-origin rule.
- **Storage is in memory.** A restart loses all data. When PostgreSQL (ANT-6) replaces the memory repositories, the owner-scoped lookups and the "no user values in error text" rule must hold, and S-05 to S-07 and S-19 must be re-run against it.
- **Photo policy (FR-05, FR-31).** Not agreed yet: the consent text, the retention period, and whether withdrawing consent deletes stored photos.
- **Photo orientation.** Removing EXIF also removes the orientation tag, so a phone photo may be stored rotated. This does not affect the quality checks, and no route returns the photo, but a future preview would need to handle it.
- **Derived image artefacts (FR-09).** None exist yet. When image processing (ANT-7) produces any, deletion must cover them.
- **Backups (NFR-06).** None exist yet, so there is no backup deletion policy.
- **No automated secret scan in CI** (ANT-12). S-25 is a manual check.
- **Race detector.** `go test -race` needs cgo, which is not available on the development machine. Concurrent access is protected by mutexes but has not been race-tested.
