type file "main.go"
mux = prompt("Set up a http.ServeMux to handle services, name it mux") # Declare a prompt as mux, can be executed later as mux.proceed(further instructions), instructions are optional
function main: #functions do not take variables, are just for orientation, completely optional
    mux.proceed()
    setup_api = prompt("Read API.md and set up using the mux ServeMux, http.Handle and http.HandleFunc declarations to set up the api, and include the given middlewares")
    setup_api.proceed("the functions, if not documented in API should be in the internal folder, inspect all of them, write a seperate Handle declaration for each endpoint") #Give the model further instructions on how to make it so if you give an algorithm itll do it exactly like that
