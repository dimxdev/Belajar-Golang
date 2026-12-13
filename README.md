**English** | [Bahasa Indonesia](README.id.md)

# Belajar Golang

A personal learning repository for the Go programming language, written while learning Go from scratch. It combines runnable example code with study notes (in Indonesian) and follows a path from language basics, to a plain `net/http` server, to the Gin web framework, to a database layer with GORM.

It is meant as a self-study log and as a reference to come back to, not as a finished application. The first example file records the start date of the learning, 2 August 2026.

## What is covered

Each numbered folder is its own Go module with example code, and most have a `docs/` folder of notes for each topic.

| Folder | Topic | Notes in `docs/` |
|---|---|---|
| `01-basic` | Go fundamentals | variables and types, functions, struct, slice, map, if/else, for and switch, error handling, methods, pointers (plain, in struct, in function, in method), goroutine and channel |
| `02-net` | A web server with the standard `net/http` package | what `net/http` is, GET, POST, HTTP status codes |
| `03-gin` | A REST API with the Gin framework | what Gin is, `gin.Context`, GET, POST, validation with the `binding` tag, middleware (logging and CORS), `database/sql` with PostgreSQL or MySQL, an introduction to GORM |
| `04-gorm` | Connecting to PostgreSQL with GORM | none yet, only a small connection test in `main.go` |
| `05-playground` | A plan for a layered Gin and GORM project | project structure, setup and connection, a walkthrough of each layer, and a step-by-step checklist |
| `docs/` | General notes | a story-style introduction to Go (history, goals, strengths, who uses it) and a cheat sheet of Go CLI commands |

Some details of what the example code does:

- `01-basic` has a `main.go` that calls one function per topic from the `src/` package and prints the results.
- `02-net` serves `/`, `/profile` (a JSON profile), `/user` (reads a JSON body), and `POST /product` (validates the body and returns different status codes) on port 1501.
- `03-gin` serves `/`, `/profile`, `/user/search`, `/user/me/:id`, `POST /admin/v1/product`, and `POST /admin/v2/register` (protected by a simple token header check) on port 8000. It also uses a custom logger, CORS for `http://localhost:3000`, and Swagger UI generated with `swaggo`.
- `05-playground` contains documentation only. It describes the target layout (`cmd/`, `internal/config`, `database`, `model`, `repository`, `service`, `handler`) for a project to be built step by step.

## Getting started

Prerequisite: [Go](https://go.dev/dl/). Each folder has its own `go.mod`, so run commands inside the folder (see each `go.mod` for the Go version it was written with).

```bash
git clone https://github.com/dimxdev/Belajar-Golang.git
cd Belajar-Golang

# Go basics: runs every topic in order
cd 01-basic && go run .

# net/http server on http://localhost:1501
cd ../02-net && go run .

# Gin API on http://localhost:8000 (Swagger UI at /swagger/index.html)
cd ../03-gin && go run .
```

`04-gorm` needs a running PostgreSQL database named `belajar_gorm`. Set the connection string in the `DATABASE_DSN` environment variable before running it, for example `host=localhost user=postgres password=... dbname=belajar_gorm port=5432 sslmode=disable`.

## Context

Personal self-study project. The notes are written in an informal Indonesian style, as study notes for the author.
