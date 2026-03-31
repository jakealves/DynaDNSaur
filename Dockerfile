# Stage 1: build a fully static binary.
FROM golang:1.25-alpine AS builder

# ca-certificates is needed at runtime for HTTPS; install here so we can copy
# the bundle into the scratch image.
RUN apk add --no-cache ca-certificates

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" -o /dynadnsaur ./cmd

# Stage 2: minimal runtime image.
FROM scratch

# HTTPS requires a CA bundle; copy it from the builder.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY --from=builder /dynadnsaur /dynadnsaur

ENTRYPOINT ["/dynadnsaur"]
# Mount your config at /etc/dynadnsaur/config.yaml, or override CMD to pass
# a different -config path.
CMD ["-config", "/etc/dynadnsaur/config.yaml"]
