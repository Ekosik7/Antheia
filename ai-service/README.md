# Python image service

The [standalone stylist prototype](assistant/README.md) runs locally with Python, MediaPipe and Ollama. The planned service directories `app/` and `tests/` remain placeholders.

Planned responsibilities: optional consented image preprocessing, quality checks, color / visual feature extraction, tentative palette suggestions and uncertainty or quality warnings. User corrections take precedence. The complete photo-free journey bypasses this service.

No exact body analysis, physical fit prediction or guaranteed seasonal color accuracy is promised. Model selection and the usefulness of season labels remain research decisions. Outfit ranking and prices belong to Go.

[Contracts](../docs/architecture/contracts.md) and [privacy design](../docs/architecture/privacy-and-data.md). See the [prototype setup and browser test](assistant/README.md).
