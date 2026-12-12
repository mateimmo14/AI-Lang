type new file "cmd/${service}/main.go"

param service
param port = "8080"

rule "Use Go standard library net/http and structured logging"
avoid "Do not hardcode secrets or ignore returned errors"

function main:
    prompt("Create the ${service} HTTP service entrypoint listening on :${port}").proceed()
    prompt("Register /healthz and graceful shutdown on SIGINT/SIGTERM").proceed()
    run "go test ./cmd/${service}/..."
    verify "${service} starts cleanly on :${port} and /healthz returns 200 OK"
