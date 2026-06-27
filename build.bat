@echo off
setlocal
echo Building Dagoba...
if not exist "bin" mkdir bin
go build -o bin\dagoba.exe .\cmd\dagoba
if %errorlevel% neq 0 (
    echo Build failed!
    exit /b %errorlevel%
)
echo Build successful. Executable located in bin\dagoba.exe.
endlocal
