FROM golang:1.24-bookworm AS build
WORKDIR /src
COPY go.work ./
COPY packages/be-shared ./packages/be-shared
COPY packages/be-server ./packages/be-server
COPY packages/be-worker ./packages/be-worker
RUN cd packages/be-worker && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/evals-worker ./cmd/worker

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/evals-worker /usr/local/bin/evals-worker
ENV WORKER_BATCH_SIZE="3" WORKER_HEALTH_ADDR=":8081" DATA_DIR="/app/data"
EXPOSE 8081
CMD ["evals-worker"]
