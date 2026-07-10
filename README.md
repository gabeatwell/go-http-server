# Go HTTP Server Template

A clean, production-ready HTTP server template in Go using only the standard library. Perfect for quick APIs, microservices, or as a boilerplate for new projects.

## ✨ Features

- **Graceful shutdown** (handles SIGINT/SIGTERM cleanly)
- **Standard library only** (no external dependencies)
- **Environment-based configuration** (`PORT`)
- **Configurable timeouts** (read, write, idle)
- **Modular structure** with `internal/` package
- **Health check endpoint** included
- **Easy to extend** with middleware and more routes

## 🚀 Quick Start

```bash
git clone https://github.com/gabeatwell/go-http-server
cd go-server-template
go run main.go
```
