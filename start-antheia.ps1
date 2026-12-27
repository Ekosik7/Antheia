param(
    [int]$FrontendPort = 5190,
    [int]$BackendPort = 8083,
    [int]$StylistPort = 61138,
    [switch]$Check
)

$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot
$scratch = Join-Path $root '.tmp'
$started = @()
$ollamaUrl = 'http://127.0.0.1:11434'
$stylistUrl = "http://127.0.0.1:$StylistPort"
$backendUrl = "http://127.0.0.1:$BackendPort"
$frontendUrl = "http://127.0.0.1:$FrontendPort"

function Get-Status($url, $method = 'GET') {
    try {
        $response = Invoke-WebRequest -Uri $url -Method $method -UseBasicParsing -TimeoutSec 2
        return [int]$response.StatusCode
    } catch {
        if ($_.Exception.Response) { return [int]$_.Exception.Response.StatusCode }
        return 0
    }
}

function Start-ServiceProcess($name, $exe, $arguments, $directory) {
    $stdout = Join-Path $scratch "$name-startup.out.log"
    $stderr = Join-Path $scratch "$name-startup.err.log"
    Write-Host "Starting $name"
    $options = @{
        FilePath = $exe
        WorkingDirectory = $directory
        WindowStyle = 'Hidden'
        PassThru = $true
        RedirectStandardOutput = $stdout
        RedirectStandardError = $stderr
    }
    if ($arguments) { $options.ArgumentList = $arguments }
    Start-Process @options
}

function Wait-ForEndpoint($name, $url, $process) {
    for ($attempt = 0; $attempt -lt 60; $attempt++) {
        if ($process.HasExited) { throw "$name stopped. See .tmp/$name-startup.err.log." }
        if ((Get-Status $url) -eq 200) { return }
        Start-Sleep -Milliseconds 500
    }
    throw "Timed out starting $name. See .tmp/$name-startup.err.log."
}

try {
    New-Item -ItemType Directory -Path $scratch -Force | Out-Null
    if ((Get-Status "$ollamaUrl/api/version") -ne 200) {
        $ollama = Join-Path $scratch 'ollama-0.40.26/ollama.exe'
        if (!(Test-Path -LiteralPath $ollama)) {
            $ollamaCommand = Get-Command ollama.exe -ErrorAction SilentlyContinue
            if (!$ollamaCommand) { throw 'Start Ollama or add ollama.exe to PATH.' }
            $ollama = $ollamaCommand.Source
        } else {
            $env:OLLAMA_MODELS = Join-Path $scratch 'ollama-models'
        }
        $env:OLLAMA_HOST = '127.0.0.1:11434'
        $env:OLLAMA_MAX_LOADED_MODELS = '1'
        $env:CUDA_VISIBLE_DEVICES = '-1'
        $env:OLLAMA_VULKAN = '0'
        $p = Start-ServiceProcess 'ollama' $ollama 'serve' $root
        $started += $p
        Wait-ForEndpoint 'ollama' "$ollamaUrl/api/version" $p
    }

    $modelNames = (Invoke-RestMethod "$ollamaUrl/api/tags" -TimeoutSec 5).models.name
    foreach ($model in @('qwen3:1.7b', 'qwen3-vl:2b-instruct')) {
        if ($model -notin $modelNames) { throw "Ollama is missing $model. Pull it into the active model store before starting." }
    }

    $python = (Get-Command python.exe).Source
    $assistant = Join-Path $root 'ai-service/assistant'
    if ((Get-Status "$stylistUrl/ready") -ne 200) {
        if (!(Test-Path -LiteralPath (Join-Path $assistant '../../frontend/public/vision/face.task'))) {
            throw 'MediaPipe assets are missing. Run python ai-service/assistant/setup_vision.py first.'
        }
        $env:ANTHEIA_STYLIST_PORT = [string]$StylistPort
        $args = '-B -c "import os; from run import ThreadingHTTPServer, Local; ThreadingHTTPServer((''127.0.0.1'', int(os.environ[''ANTHEIA_STYLIST_PORT''])), Local).serve_forever()"'
        $p = Start-ServiceProcess 'python-stylist' $python $args $assistant
        $started += $p
        Wait-ForEndpoint 'python-stylist' "$stylistUrl/ready" $p
    }
    if ((Invoke-RestMethod "$stylistUrl/ready" -TimeoutSec 5) -ne $true) { throw 'Python stylist reports that the models are not ready.' }

    if ((Get-Status "$backendUrl/health") -ne 200) {
        $backend = Join-Path $root 'src/backend'
        $go = Join-Path $scratch 'go-toolchain/go/bin/go.exe'
        if (!(Test-Path -LiteralPath $go)) { $go = (Get-Command go.exe).Source }
        $exe = Join-Path $scratch "antheia-stack-$BackendPort.exe"
        Push-Location $backend
        try {
            & $go build -o $exe ./cmd/server
            if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
        } finally { Pop-Location }
        $env:BACKEND_LISTEN_ADDR = "127.0.0.1:$BackendPort"
        $env:AI_SERVICE_BASE_URL = $stylistUrl
        $p = Start-ServiceProcess 'backend' $exe @() $backend
        $started += $p
        Wait-ForEndpoint 'backend' "$backendUrl/health" $p
    }
    if ((Get-Status "$backendUrl/api/v1/stylist/messages" POST) -ne 401) { throw 'The running Go server does not expose the guest stylist route.' }

    if ((Get-Status $frontendUrl) -ne 200) {
        $frontend = Join-Path $root 'frontend'
        if (!(Test-Path -LiteralPath (Join-Path $frontend 'node_modules/vite/bin/vite.js'))) {
            throw 'Frontend dependencies are missing. Run npm.cmd --prefix frontend ci first.'
        }
        $env:BACKEND_PROXY_TARGET = $backendUrl
        $node = (Get-Command node.exe).Source
        $args = "node_modules/vite/bin/vite.js --host 127.0.0.1 --port $FrontendPort --strictPort"
        $p = Start-ServiceProcess 'frontend' $node $args $frontend
        $started += $p
        Wait-ForEndpoint 'frontend' $frontendUrl $p
    }
    if ((Get-Status "$frontendUrl/api/v1/stylist/messages" POST) -ne 401) { throw 'Vite is not proxying the guest stylist route. Check BACKEND_PROXY_TARGET.' }

    Write-Host "ANTHEIA is ready: $frontendUrl/stylist" -ForegroundColor Green
    if (!$Check -and $started.Count -gt 0) {
        Write-Host 'Keep this terminal open. Ctrl+C stops the processes launched here.'
        while ($true) {
            Start-Sleep -Seconds 2
            foreach ($p in $started) { if ($p.HasExited) { throw "A service stopped. Check .tmp/*-startup.err.log." } }
        }
    }
} finally {
    foreach ($p in ($started | Sort-Object Id -Descending)) {
        if (!$p.HasExited) { Stop-Process -Id $p.Id -ErrorAction SilentlyContinue }
    }
}
