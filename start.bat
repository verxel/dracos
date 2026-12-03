@echo off
rem Use UTF-8 for consistent console output.
chcp 65001 >nul 2>&1
rem DRACOS supervisor script (Windows).
rem
rem Usage:
rem   start.bat                  Run in the foreground (Ctrl-C to stop).
rem   start.bat -addr :9000      Pass extra arguments through to dracos.
rem
rem Start dracos.exe and decide whether to restart it based on its exit code.
rem
rem   0      Normal stop          -> exit the loop.
rem   75     Legacy restart code  -> restart immediately.
rem   other  Crash                -> exponential backoff (1->2->4... up to 60 seconds).
rem
rem This script does not download, verify, or replace binaries. Automatic
rem self-updates are disabled in DRACOS; see the start.sh notes.

setlocal enabledelayedexpansion
cd /d "%~dp0"

set "BIN=dracos.exe"
if not exist "%BIN%" (
	set "BIN=dracos.exe"
	if not exist "!BIN!" (
		echo [dracos] Executable not found: dracos.exe (or legacy dracos.exe) 1>&2
		exit /b 1
	)
)

set "RESTART_CODE=75"
set "MAX_DELAY=60"
set /a delay=1

:loop
"%BIN%" %*
set "code=!ERRORLEVEL!"

if "!code!"=="0" (
	echo [dracos] Exited normally.
	exit /b 0
)

if "!code!"=="%RESTART_CODE%" (
	rem Support the DRACOS supervisor restart code.
	echo [dracos] Restart requested.
	set /a delay=1
	goto loop
)

echo [dracos] Exited unexpectedly ^(code=!code!^); restarting in !delay!s. 1>&2
rem timeout can fail when the console is redirected; use ping as a fallback.
set /a pings=!delay!+1
ping -n !pings! 127.0.0.1 >nul 2>&1
set /a delay=!delay!*2
if !delay! gtr %MAX_DELAY% set /a delay=%MAX_DELAY%
goto loop
