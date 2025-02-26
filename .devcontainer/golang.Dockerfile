# Specifying versions for base image
ARG GO_VERSION=1.24.0
ARG DEBIAN_VERSION=bookworm

FROM golang:$GO_VERSION-$DEBIAN_VERSION

# Specifying versions for Go tools
ARG GOPLS_VERSION=v0.18.1
ARG STATICCHECK_VERSION=v0.6.0
ARG DELVE_VERSION=v1.24.0

# Install the Go language server
RUN go install golang.org/x/tools/gopls@$GOPLS_VERSION
# Install the Go linter
RUN go install honnef.co/go/tools/cmd/staticcheck@$STATICCHECK_VERSION
# Install the Go debugger
RUN go install -v github.com/go-delve/delve/cmd/dlv@$DELVE_VERSION