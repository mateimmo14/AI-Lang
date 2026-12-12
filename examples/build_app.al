name "BUILD_APP"
type run

rule "Execute each phase and file target strictly from top to bottom"

step "Project Bootstrap":
    prompt("Ensure go.mod exists and internal/ packages compile cleanly").proceed()

# Embed file-typed .al specs directly into this run plan
add("http_server.al")
add("update_docs.al")

step "Final Verification":
    run "go test ./..."
    verify "Server endpoints and API.md are completely in sync"
