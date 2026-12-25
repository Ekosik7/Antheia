# AI use evidence

For Assignment 2, the student asked Codex to prepare an English report, conduct real tests, capture working screens and make simple diagrams. The sample report guided organization only. The student later requested that team names and board evidence be left editable.

Codex drafted sections and diagrams, created deterministic synthetic validation fixtures and test scripts, ran browser and API checks, captured actual UI screens, and assembled the report. Experimental diagnoses and timing come from the retained results. Qwen3 and Qwen3-VL are the models under test rather than authors of the report.

For the revised PoC, Codex inspected the supplied photographs, fixed the no-image response, added an executable API runner and predefined scoring criteria, manually applied the criteria to three recorded recommendations, and updated the existing Word report and PDF. Browser and terminal figures were captured from the running application and the recorded test output.

The student asked: “Can the local multimodal AI model correctly recognize clothing from an image and provide styling recommendations based on explicit user preferences and the requested occasion?” The exact model prompts for item recognition, Casual, Streetwear, the interview and the no-photo test are in [the test runner](poc/context-aware.mjs). The raw outputs and review decisions are in [the results](evidence/context-aware-results.json) and [review record](evidence/context-aware-review.json). The original synthetic run, including the unsupported image description, remains in [the historical results](evidence/results.json).

For the reference-based report revision, Codex reorganized sections A–E, reconciled requirement IDs with the test and backlog tables, produced C4 context/container and logical data views, and recalculated effort from the planned backlog. The student supplied the three responsibility areas and asked to keep two places for YouTrack screenshots. This revision preserved the earlier experiment and its original evidence.
