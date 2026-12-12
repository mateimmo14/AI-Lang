name "GLOB_BUILD"
type run

rule "Follow every file target and template step from top to bottom"
avoid "Do not skip verification gates or modify unrelated packages"

step "Implement Modular Specs":
    add("specs/*.al")

step "Test Suite":
    run "go test ./..."
    verify "All user and auth tests pass"
