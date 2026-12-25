# Fixed protocol

This experiment is separate from the historical synthetic-fixture run. Record the five original photographs, category, primary color, allowed label aliases and photo provenance before sending any requests. Mark one item for the shared style comparison and one for the interview. Use one new guest and one image at most per request.

Pass the recognition gate when at least four of five responses identify both the primary garment category and primary color. A category or color mentioned only in a proposed outfit, background or secondary detail does not count. Treat inconsistent answers as errors in manual review. Valid inference cases TC-01 through TC-08 must each complete in English in 60 seconds or less measured from POST dispatch through response completion. The terminal shows all ten durations and the median across completed inference cases. Report the supported 1 MiB JPEG constraint separately from the original source file size.

Manual review:
- TC-06 must use the photographed item and propose at least one specific, relaxed or practical neutral-colored companion suitable for everyday wear.
- TC-07 must use the same item, add an oversized or visibly layered piece and include a sporty element. The combination must differ materially from TC-06.
- TC-08 must use the photographed item or clearly explain why it is unsuitable, then propose a specific understated interview outfit without high heels.
- TC-09 must explicitly acknowledge that there is no attached image and make no visual claim.
- TC-10 must return HTTP 400 with invalid_photo. Keep negative cases out of the inference latency median.

The five reference photographs were supplied by the project team. Resize to at most 1200 px and encode JPEG at quality 82. Use the red T-shirt for the Casual/Streetwear pair and the burgundy blazer for the interview. Freeze the labels and aliases from photos/fixtures.json before first execution. The supplied black-screen JPEG decodes successfully and shows no garment. Use a truncated copy of its bytes for TC-10. No public reuse license was supplied with the photos.
