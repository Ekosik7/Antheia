# ANTHEIA design notes

The local Figma export contains the exact canvas referenced by node `47:3959`. The desktop frames are 1440 × 1000. The accompanying PNG exports those frames at 2× and serves as the visual comparison reference. The shared Figma URL returned HTTP 403 in this environment.

## Style DNA

- “Today, October 18”, “Astana · 8°C” and the initial 12 favorites are fixture values. The favorite count includes any additional selections made in this browser.
- The Style Preferences tile opens the editor for the current guest. Body type shows “Coming soon” on activation. The Color type tile and “COLOR & STYLE →” open the same prototype flow.
- The browser renders local Inter and system fallbacks for the Figma text glyphs. Glyph outlines, text antialiasing and image resampling can differ slightly from the Figma PNG.

## My Shop

- The initial “Clothing” chip is dark and all four Figma products are visible, including “Leather sneaker”. Activating a category explicitly applies the filter. The fixture retains the exact brands, prices and match percentages.
- Store chips and the budget cap filter the four local products. A store or category with no match displays a short empty state. Favorite buttons over marketplace photos appear on hover, focus and selection, and are visible on touch devices.
- “CHECK ITEM” opens the Figma Add Item modal. Product details and “View all” have no target frame and show “Coming soon”.

## AI Stylist

- The initial prompt and answer reproduce the fixture, including the 47 680 ₸ example. Later answers use local templates and survive navigation within the current session.
- “ADVICE ON ITEM” opens Add Item, “GENERATE OUTFITS” returns to Style DNA and “Explore color & image” opens the color journey. The camera glyph in the composer has no linked action in the prototype and shows “Coming soon”.
- The send pill is blank in the idle PNG. Its arrow is visible with a nonempty draft. The button has an accessible name in both states.

## My Closet

- The prototype fixture shows 7 / 20 and category totals of 4, 3, 2 and 2. In the integrated screen, the numerator and supported categories use the Go item list. “ITEMS UPLOADED” remains the design label and counts metadata records. The goal of 20, the Accessories count and outfit-tab totals (3, 2 and 4) are fixture values.
- Only the “Cream tailored set” outfit is drawn. “Weekend” and “Work” switch to an empty state. The solid lilac tile in the Everyday outfit is intentional.
- The main “ADD ITEM” button opens Add Item. Supported wardrobe categories open a modal with the saved items. Dresses appear under Upper Body. “Open outfit” still shows “Coming soon”.

## Add Item

- When opened from any section, the modal uses the prototype's active Add Item navigation and dimmed My Shop shell. The underlying section and its state are restored on dismissal. The frame has no close glyph.
- Upload and camera capture open a local preview in the same modal. Search and product-link preview use only the four known catalog fixtures. A valid product link is matched by fixture slug or known store domain and is never opened or fetched.
- After preview, Item details accepts the four metadata fields from the Go API. Saving refreshes the live wardrobe totals. Photos remain local. Returning to the method list or closing the modal discards previews and stops any active camera stream.

## Color & Style

- The prototype links connect Style DNA and AI Stylist to the color introduction, then to the Deep Winter example and either image goal. “Change image goal” returns to the palette and “Explore outfit ideas” returns to Style DNA.
- All four frames use the same example profile. The standalone “Continue” component samples sit outside the four frames.

- The Color & Style entry screen includes a separate Manage photos action. Uploaded photos and example palette screens remain separate flows.
- AI Stylist labels the example conversation “Demo chat”. With a configured loopback URL, it also offers a link to the standalone stylist.
