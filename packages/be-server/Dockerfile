FROM golang:1.24-bookworm AS build
WORKDIR /src
COPY go.work ./
COPY packages/be-shared ./packages/be-shared
COPY packages/be-server ./packages/be-server
COPY packages/be-worker ./packages/be-worker
RUN cd packages/be-server && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/evals-server ./cmd/server

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/evals-server /usr/local/bin/evals-server
ENV ADDR=":8080" DATA_DIR="/app/data"
EXPOSE 8080
CMD ["evals-server"]
