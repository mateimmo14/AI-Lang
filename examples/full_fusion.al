name "SERVICE_SPEC"
type file "cmd/server/main.go"
import "shared_rules.al"

context "API.md" as "HTTP endpoints, payloads, and middleware order"
port = "9090"

step "Package & Imports":
    code "go":
        package main

        import (
            "log"
            "net/http"
            "os"
        )

function main:
    note "Bind address defaults to :${port} unless PORT env var is set"
    mux = prompt("Create an http.NewServeMux() named mux and wire health and API routes")

    health_handler.with("API.md").expect("GET /healthz returns 200 OK").proceed()
    mux.proceed("Read PORT from os.Getenv(\"PORT\"), fallback to ${port}")

    if "TLS_CERT and TLS_KEY environment variables are non-empty":
        prompt("Start the server with http.ListenAndServeTLS using those paths").proceed()
    else:
        prompt("Start the server with http.ListenAndServe and log.Fatal on error").proceed()

step "Validation":
    for "each route registered on mux":
        verify "Route method, path, and middleware match API.md"
    run "go test ./..."
    verify "Server starts cleanly and /healthz responds with 200 OK"
