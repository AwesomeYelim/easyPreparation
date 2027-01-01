@echo off
rem Opens the auto-advance window; downloads what it needs first if something is missing
cd /d "%~dp0"
if not exist model\model.int8.onnx goto setup
fc /b requirements.txt .venv\requirements.txt >nul 2>nul && goto run
:setup
powershell -NoProfile -ExecutionPolicy Bypass -File setup.ps1
if errorlevel 1 (
  pause
  exit /b 1
)
:run
start "" .venv\Scripts\pythonw.exe auto.py
