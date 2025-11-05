
FROM golang:1.25-rc-bullseye

RUN apt-get update && apt-get install -y curl xz-utils bash


RUN curl https://wasmtime.dev/install.sh -sSf | bash


ENV WASMTIME_HOME=/root/.wasmtime
ENV PATH="$WASMTIME_HOME/bin:$PATH"

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download


COPY snapshot/ ./snapshot/
COPY restorer/ ./restorer/
COPY demo.wasm ./

RUN go build -o snapshot ./snapshot/snapshot.go
RUN go build -o restorer ./restorer/restorer.go

CMD ["./restorer"]
