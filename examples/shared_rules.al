# Reusable shared module imported by other .al specs
context "ARCHITECTURE.md" as "overall system architecture and package layout"
rule "Use Go standard library only unless an existing go.mod dependency is present"
rule "Wrap returned errors with contextual information using fmt.Errorf"

default_port = "8080"
health_handler = prompt("Add a /healthz GET endpoint returning HTTP 200 JSON {\"status\":\"ok\"}")
