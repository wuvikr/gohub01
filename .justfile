default:
    just --list

run:
    go run main.go

rundev:
    go run main.go --env=dev