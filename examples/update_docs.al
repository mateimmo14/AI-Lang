name "UPDATE_DOCS" #makes a UPDATE_DOCS.md instead of PROMPT.md to make tasks easy to rerun
type file "API.md"

prompt("Read the whole repo and update the API.md file").proceed() #<- this abomination works too
