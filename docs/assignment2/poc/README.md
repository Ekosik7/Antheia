# Reproduce the Context-Aware Multimodal AI Stylist PoC

Use Node.js 24, Go 1.22+, Python 3.9+ and Ollama. Run these commands once from the repository root, with Ollama running:

```powershell
npm.cmd --prefix frontend ci
python ai-service/assistant/setup_vision.py
ollama pull qwen3:1.7b
ollama pull qwen3-vl:2b-instruct
```

Use the Windows launcher from the repository root. Keep its terminal open. If you already have the Python service running, restart it after updating the PoC code so the no-image guard is loaded.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\start-antheia.ps1
```

In a second terminal, run:

```powershell
node docs/assignment2/poc/context-aware.mjs
```

Set ANTHEIA_URL if the frontend origin differs from http://127.0.0.1:5190. The runner sends ten requests through the Go API using a fresh guest each time. It retains the raw results in .tmp/assignment2/context-aware-results.json by default. Read the entire response for each case. TC-06 through TC-08 require manual review against PROTOCOL.md.

To apply judgments to that same run without calling the model again, create a review JSON keyed by case ID. Each entry includes actual (the exact recorded answer), outcome (PASS or FAIL), and reason. In PowerShell:

```powershell
$env:ANTHEIA_RESULTS = '.tmp/assignment2/context-aware-reviewed.json'
node docs/assignment2/poc/context-aware.mjs --review .tmp/assignment2/context-aware-results.json path/to/review.json
```

The five photographs and frozen labels are in `photos/`. TC-10 uses a truncated JPEG fixture. See [the recorded results](../evidence/context-aware-results.json) and [manual review](../evidence/context-aware-review.json).

To reapply the recorded review without starting the models:

```powershell
node docs/assignment2/poc/context-aware.mjs --review docs/assignment2/evidence/context-aware-raw.json docs/assignment2/evidence/context-aware-review.json
```

The [earlier synthetic run](../evidence/results.json) records the missing-image failure that prompted the guard. It is separate from the photographic run.
