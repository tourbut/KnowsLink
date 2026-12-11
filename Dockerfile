# Build the web app from the locked npm tree; its dist/ is embedded in the relay binary (-tags webui), not committed.
FROM node:24.23.0-alpine@sha256:da569d43a16b0fb87cfd57abdbf55e8bf7175a19683ebca4328bbddb68061a4c AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/index.html web/vite.config.js ./
COPY web/src ./src
RUN npm run build

# Build separate relay and SQL migration binaries from the locked Go module.
FROM golang:1.27.5-alpine@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web/*.go ./web/
COPY --from=web /web/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -tags webui -o /out/relay ./cmd/relay && \
    CGO_ENABLED=0 go build -trimpath -o /out/migrate ./cmd/migrate

FROM alpine:3.23@sha256:85fe1e81d6758c208f3e1eed4338a1997e19d4be002d4dd32d3100c9a8c010a0
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/relay /out/migrate ./
COPY db/migrations ./db/migrations
# A new files volume takes this folder's owner.
RUN install -d -o 65532 -g 65532 -m 0700 /data/files
USER 65532:65532
CMD ["/app/relay"]
