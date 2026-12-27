#!/bin/zsh
set -eu
cd "${0:A:h}"
export PATH="$HOME/.local/share/antheia/go/bin:/opt/homebrew/bin:/usr/local/bin:$PATH"
if ! command -v node >/dev/null && [[ -s "$HOME/.nvm/nvm.sh" ]]; then
  source "$HOME/.nvm/nvm.sh"
fi
for tool in node npm go python3 ollama; do
  command -v "$tool" >/dev/null || { echo "Install $tool first."; exit 1; }
done
url=http://127.0.0.1:5173/stylist
for port in 5173 8080 8787; do
  if lsof -nP -iTCP:$port -sTCP:LISTEN >/dev/null; then
    echo "Port $port is busy. If Antheia is running, visit $url"
    exit 1
  fi
done
[[ -x frontend/node_modules/.bin/vite ]] || (cd frontend && npm ci)
[[ -f frontend/public/vision/face.task ]] || python3 ai-service/assistant/setup_vision.py
tmpdir=$(mktemp -d)
pids=()
cleanup() {
  for pid in "${pids[@]}"; do kill "$pid" 2>/dev/null || true; done
  rm -f "$tmpdir/server"
  rmdir "$tmpdir"
}
trap cleanup EXIT
trap 'exit 0' INT TERM
(cd src/backend && go build -o "$tmpdir/server" ./cmd/server)
if ! ollama list >/dev/null 2>&1; then
  ollama serve &
  pids+=($!)
  sleep 2
fi
(cd ai-service/assistant && exec python3 -B -c "from run import Local, ThreadingHTTPServer; ThreadingHTTPServer(('127.0.0.1',8787),Local).serve_forever()") &
pids+=($!)
AI_SERVICE_BASE_URL=http://127.0.0.1:8787 BACKEND_LISTEN_ADDR=127.0.0.1:8080 "$tmpdir/server" &
pids+=($!)
(cd frontend && exec node node_modules/vite/bin/vite.js --host 127.0.0.1 --port 5173 --strictPort) &
pids+=($!)
for attempt in {1..60}; do
  if curl -fs "$url" >/dev/null && curl -fs http://127.0.0.1:8787/ready >/dev/null && curl -s http://127.0.0.1:8080/ >/dev/null; then
    echo "$url"
    open "$url"
    wait
    exit 0
  fi
  sleep .5
done
echo "Antheia failed to start."
exit 1
