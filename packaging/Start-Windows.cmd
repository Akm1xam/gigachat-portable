@echo off
setlocal

title GIGA Portable

pushd "%~dp0" || exit /b 1

set "ARCH=%PROCESSOR_ARCHITECTURE%"

if defined PROCESSOR_ARCHITEW6432 (
    set "ARCH=%PROCESSOR_ARCHITEW6432%"
)

if /I "%ARCH%"=="AMD64" (
    set "BIN=gigachat-windows-amd64.exe"
) else if /I "%ARCH%"=="ARM64" (
    set "BIN=gigachat-windows-arm64.exe"
) else (
    echo [ERROR] Unsupported architecture: %ARCH%
    popd
    pause
    exit /b 1
)

if not exist "%BIN%" (
    echo [ERROR] Executable not found: %BIN%
    popd
    pause
    exit /b 1
)

"%BIN%" -config "%CD%\config.json" %*

set "EXIT_CODE=%ERRORLEVEL%"

popd

if not "%EXIT_CODE%"=="0" (
    echo.
    echo Application exited with code %EXIT_CODE%.
    pause
)

endlocal & exit /b %EXIT_CODE%
