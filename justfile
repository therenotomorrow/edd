BIN := justfile_directory() / 'bin'
CMD := justfile_directory() / 'cmd'

[private]
default:
    just --list

# ---- dependencies

GOLANGCI_LINT_VERSION := 'v2.11.3'
GOLANGCI_LINT_PATH := BIN / 'golangci-lint'
GOLANGCI_LINT := GOLANGCI_LINT_PATH + '@' + GOLANGCI_LINT_VERSION

[doc('https://github.com/golangci/golangci-lint')]
[private]
install-golangci-lint:
    curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b {{ BIN }} {{ GOLANGCI_LINT_VERSION }}
    mv {{ GOLANGCI_LINT_PATH }} {{ GOLANGCI_LINT }}

BETTERALIGN_VERSION := 'v0.9.0'
BETTERALIGN_PATH := BIN / 'betteralign'
BETTERALIGN := BETTERALIGN_PATH + '@' + BETTERALIGN_VERSION

[doc('https://github.com/dkorunic/betteralign')]
[private]
install-betteralign:
    GOBIN={{ BIN }} go install github.com/dkorunic/betteralign/cmd/betteralign@{{ BETTERALIGN_VERSION }}
    mv {{ BETTERALIGN_PATH }} {{ BETTERALIGN }}

# ---- end dependencies

[doc('Install needed tools and dependencies')]
install: install-golangci-lint install-betteralign

[doc('Run static checkers and formatters')]
code:
    go fix ./...
    {{ BETTERALIGN }} -apply ./...
    {{ GOLANGCI_LINT }} run --path-prefix $(pwd) ./...

[doc('Run redis instance for tests')]
redis:
    docker compose run -p 6379:6379 redis

[doc('Run postgres instance for tests')]
postgres:
    docker compose run -p 5432:5432 postgres

[doc('Run gateway instance for tests')]
gateway:
    docker compose run -p 8888:8080 gateway

[doc('Run app instance')]
app:
    go run {{ CMD }}/app/main.go
