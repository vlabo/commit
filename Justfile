set windows-shell := ["C:/Program Files/Git/bin/bash.exe", "-c"]

# Build the project
build:
    go build -o commit-gen.exe

# Run the project (builds first if needed)
run: build
    ./commit-gen.exe
