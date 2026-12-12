type new file "internal/users/handler.go"

embed "schema.sql" as "Users table schema"
avoid "Do not expose password hashes or internal SQL errors in HTTP responses"

template endpoint(method, path, action):
    prompt("Add ${method} ${path} route handler that performs ${action}").proceed()
    verify "${method} ${path} returns structured JSON and proper HTTP status codes"

function RegisterRoutes:
    endpoint("GET", "/users", "listing users from the users table")
    endpoint("POST", "/users", "creating a user with email validation")
