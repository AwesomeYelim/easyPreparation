# 이지프렙 자동 넘김에 필요한 것(파이썬·라이브러리·소리 듣는 모델)을 이 폴더 안에 받는다. start.bat 이 부른다.
# PC 에 이미 있는 파이썬은 쓰지도 바꾸지도 않는다. 받다가 끊기면 다시 켜면 이어서 받는다.

$ErrorActionPreference = "Stop"
$ProgressPreference    = "SilentlyContinue"
[Console]::OutputEncoding = [Text.Encoding]::UTF8
Set-Location $PSScriptRoot

$UvUrl     = "https://github.com/astral-sh/uv/releases/download/0.14.0/uv-x86_64-pc-windows-msvc.zip"
$UvHash    = "4599e5fcab7f4eb1c1524c2ead0a95f825971b5d32015cdc22477193b4b7e27f"
$ModelUrl  = "https://huggingface.co/csukuangfj/sherpa-onnx-sense-voice-zh-en-ja-ko-yue-2024-07-17/resolve/main/model.int8.onnx"
$ModelHash = "c71f0ce00bec95b07744e116345e33d8cbbe08cef896382cf907bf4b51a2cd51"
$Model     = Join-Path $PSScriptRoot "model\model.int8.onnx"

function Test-Hash($Path, $Hash) { (Test-Path $Path) -and (Get-FileHash $Path).Hash -eq $Hash }

function Get-File($Url, $Path, $Hash) {
    for ($i = 0; $i -lt 10 -and -not (Test-Hash $Path $Hash); $i++) {
        if ($i) { Start-Sleep 3 }
        curl.exe -L --fail --progress-bar -C - -o $Path $Url
        if ($LASTEXITCODE -eq 0 -and -not (Test-Hash $Path $Hash)) { Remove-Item $Path }   # 다 받았는데 내용이 다르면 처음부터
    }
    if (-not (Test-Hash $Path $Hash)) { throw "내려받지 못했어요. 인터넷 연결을 확인해 주세요: $Url" }
}

function Invoke-Uv {
    & .tools\uv.exe @args
    if ($LASTEXITCODE) { throw "설치하지 못했어요. 인터넷 연결을 확인하고 다시 켜 주세요. (uv $args)" }
}

try {
    Write-Host "  이지프렙 자동 넘김을 준비해요. 처음 한 번만 몇 분 걸려요." -ForegroundColor Cyan
    New-Item -ItemType Directory -Force .tools | Out-Null

    Write-Host "  1/2 프로그램 받는 중..." -ForegroundColor Cyan
    if (-not (Test-Path .tools\uv.exe)) {
        Get-File $UvUrl ".tools\uv.zip" $UvHash
        Expand-Archive .tools\uv.zip .tools -Force
        Remove-Item .tools\uv.zip
    }
    $env:UV_PYTHON_INSTALL_DIR = Join-Path $PSScriptRoot ".tools\python"
    $env:UV_CACHE_DIR          = Join-Path $PSScriptRoot ".tools\cache"
    Invoke-Uv venv --clear --managed-python --python 3.11 .venv
    Invoke-Uv pip install -r requirements.txt
    Remove-Item -Recurse -Force .tools\cache

    if (-not (Test-Path $Model)) {
        Write-Host "  2/2 소리 듣는 모델 받는 중 (약 240MB)..." -ForegroundColor Cyan
        Get-File $ModelUrl "$Model.part" $ModelHash
        # 모델 속 신호도 같이 나오게 출력 하나를 더한다: 전체 길이를 적은 4바이트를 바꾸고 41바이트를 끼운다
        $b = [IO.File]::ReadAllBytes("$Model.part")
        $name = [Text.Encoding]::ASCII.GetBytes("/encoder/tp_norm/Add_1_output_0")
        $more = [byte[]](0x62, 0x27, 0x0a, 0x1f) + $name + [byte[]](0x12, 0x04, 0x0a, 0x02, 0x08, 0x01)
        $out = [IO.File]::Create("$Model.new")
        $out.Write($b, 0, 25); $out.Write([byte[]](0x91, 0xfc, 0x88, 0x72), 0, 4); $out.Write($b, 29, 238669296 - 29)
        $out.Write($more, 0, $more.Length); $out.Write($b, 238669296, $b.Length - 238669296); $out.Close()
        if (-not (Test-Hash "$Model.new" "4600d3c6ac527b715132fb20877b17fe079b3fe0ca590344c5c624b38819504d")) { throw "모델을 준비하지 못했어요." }
        Move-Item "$Model.new" $Model
        Remove-Item "$Model.part"
    }

    $link = (New-Object -ComObject WScript.Shell).CreateShortcut((Join-Path ([Environment]::GetFolderPath("Desktop")) "이지프렙 자동 넘김.lnk"))
    $link.TargetPath = Join-Path $PSScriptRoot "start.bat"; $link.WorkingDirectory = $PSScriptRoot; $link.Save()
    Copy-Item requirements.txt .venv\requirements.txt      # 여기까지 끝났다는 표시. start.bat 이 견주어 본다
    Write-Host "  준비가 끝났어요. 다음부터는 바탕화면의 '이지프렙 자동 넘김'으로 켜면 돼요." -ForegroundColor Green
} catch {
    Write-Host "  $_" -ForegroundColor Red
    exit 1
}
