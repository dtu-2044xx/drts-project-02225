# Specifying versions
ARG GO_VERSION=1.24.0
ARG DEBIAN_VERSION=bookworm

# Specifying image
FROM golang:${GO_VERSION}-${DEBIAN_VERSION}

# Install Go language server
RUN go install golang.org/x/tools/gopls@latest
# Install Go linter
RUN go install honnef.co/go/tools/cmd/staticcheck@latest
# Install Go debugger
RUN go install -v github.com/go-delve/delve/cmd/dlv@latest