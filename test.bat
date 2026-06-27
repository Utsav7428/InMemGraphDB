@echo off
echo Running Dagoba tests...
go test -v -cover .\internal\...
if %errorlevel% neq 0 (
    echo Tests failed!
    exit /b %errorlevel%
)
echo All tests passed successfully!
