#!/usr/bin/env bash
# Development mode: run the backend (:8787), traffic proxy (:8788), and Next.js
# dev server (:5173) together. Frontend /api requests proxy to the backend;
# Ctrl-C stops all processes.
#
# For a single binary with an embedded frontend, see the README; this script is not used.
set -euo pipefail
cd "$(dirname "$0")"

# Stop all child processes (backend and frontend) on exit.
cleanup() { kill 0 2>/dev/null || true; }
trap cleanup EXIT INT TERM

# Backend (plain go run, frontend not embedded); configure worker concurrency in System Settings.
go run ./cmd/dracos -addr :8787 -proxy 127.0.0.1:8788 &

# Frontend with hot reload (Next.js dev server, /api proxies to :8787).
( cd web && npm run dev ) &

echo "[dev] Backend :8787 / Proxy :8788 / Frontend http://localhost:5173 (Ctrl-C to stop)"
wait
