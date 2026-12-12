type edit file "internal/auth/middleware.go"

avoid "Do not alter existing token signing algorithm or public Middleware type signature"

function RequireAuth:
    prompt("Enforce Bearer token validation and attach user ID to request context").proceed()
    verify "Missing or invalid Bearer token returns HTTP 401 JSON"
