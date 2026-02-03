@echo off
echo Sensitive Filter Build Tool
echo ========================================
echo.

set "CURRENT_DIR=%cd%"
echo Current Directory: %CURRENT_DIR%
echo.

REM Parse command line arguments
set "BUILD_TARGET=windows"
if "%1"=="" goto :SHOW_TARGET

if /i "%1"=="linux" (
    set "BUILD_TARGET=linux"
    goto :SHOW_TARGET
)

if /i "%1"=="all" (
    set "BUILD_TARGET=all"
    goto :SHOW_TARGET
)

if /i "%1"=="help" (
    echo Usage:
    echo   build.bat           - Build Windows version (default)
    echo   build.bat linux     - Build Linux version
    echo   build.bat all       - Build both Windows and Linux versions
    echo   build.bat help      - Show this help message
    echo.
    pause
    exit 0
)

echo Unknown target: %1
echo Use 'build.bat help' for usage information
pause
exit 1

:SHOW_TARGET

echo Build target: %BUILD_TARGET%
echo.

REM Skip web build if already built
echo Checking web directory...
if exist "web\dist" (
    echo Web already built, skipping...
    echo.
    goto :GO_BUILD
)

if exist "web" (
    echo Found web directory, building web project...
    echo.
    
    cd web
    echo Changed to: %cd%
    echo.
    
    echo Node.js environment:
    node --version
    npm --version
    echo.
    
    echo Installing npm dependencies...
    call npm install
    
    if %errorlevel% neq 0 (
        echo Error: npm install failed!
        cd "%CURRENT_DIR%"
        pause
        exit 1
    )
    
    echo Dependencies installed
    echo.
    
    echo Building web project...
    echo Running: npm run build
    echo.
    
    call npm run build
    set BUILD_ERROR=%errorlevel%
    echo npm run build exit code: %BUILD_ERROR%
    
    if %BUILD_ERROR% neq 0 (
        echo Error: npm run build failed!
        cd "%CURRENT_DIR%"
        pause
        exit 1
    )
    
    echo Web project built successfully!
    echo.
    
    cd "%CURRENT_DIR%"
    echo Returned to: %cd%
    echo.
) else (
    echo Web directory not found, skipping web build
    echo.
)

:GO_BUILD
echo Checking Go environment...
echo.

echo Go version:
go version
echo.

echo Cleaning up...
go clean
if exist sensitivefilter.exe del sensitivefilter.exe
if exist sensitivefilter-linux-amd64 del sensitivefilter-linux-amd64
echo.

REM Build Windows version
if "%BUILD_TARGET%"=="windows" goto BUILD_WINDOWS
if "%BUILD_TARGET%"=="all" goto BUILD_WINDOWS
if "%BUILD_TARGET%"=="linux" goto BUILD_LINUX

:BUILD_WINDOWS
echo ========================================
echo Building Windows version...
echo.

echo Setting build environment for Windows...
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64

echo Building Windows application...
go build -v -ldflags="-s -w" -o sensitivefilter.exe ./cmd

if %errorlevel% neq 0 (
    echo.
    echo Windows build failed! Using verbose mode...
    echo.
    go build -x -v -o sensitivefilter.exe ./cmd
    pause
    exit 1
)

echo.
echo Windows build successful!
echo.

echo Checking generated Windows file...
dir sensitivefilter.exe
echo.

if "%BUILD_TARGET%"=="windows" goto TEST_WINDOWS
goto BUILD_LINUX

:BUILD_LINUX
echo ========================================
echo Building Linux version...
echo.

echo Setting build environment for Linux...
set CGO_ENABLED=0
set GOOS=linux
set GOARCH=amd64

echo Building Linux application...
go build -v -ldflags="-s -w" -o sensitivefilter-linux-amd64 ./cmd

if %errorlevel% neq 0 (
    echo.
    echo Linux build failed! Using verbose mode...
    echo.
    go build -x -v -o sensitivefilter-linux-amd64 ./cmd
    pause
    exit 1
)

echo.
echo Linux build successful!
echo.

echo Checking generated Linux file...
dir sensitivefilter-linux-amd64
echo.

if "%BUILD_TARGET%"=="linux" goto END_BUILD
goto TEST_WINDOWS

:TEST_WINDOWS
echo ========================================
echo Testing Windows application...
sensitivefilter.exe --help
if %errorlevel% neq 0 (
    echo.
    echo Windows test failed! Check error message
)

:END_BUILD
echo.
echo ========================================
echo Build process completed!
echo.
echo Generated files:
if exist sensitivefilter.exe (
    echo   - sensitivefilter.exe (Windows)
)
if exist sensitivefilter-linux-amd64 (
    echo   - sensitivefilter-linux-amd64 (Linux)
)
echo.
pause