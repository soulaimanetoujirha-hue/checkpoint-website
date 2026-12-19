FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /exitzero .

FROM golang:1.27-alpine AS app
COPY --from=node:24-alpine /usr/local/bin/node /usr/local/bin/node
COPY --from=node:24-alpine /usr/lib/libstdc++.so.6 /usr/lib/libgcc_s.so.1 /usr/lib/
RUN node --version
RUN adduser -D -u 10001 student
WORKDIR /app
COPY --from=build /exitzero ./exitzero
COPY templates ./templates
COPY static ./static
COPY data ./data
RUN mkdir -p /app/db /app/backups && chown student:student /app/db /app/backups
USER student
ENV CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off EXITZERO_DB=/app/db/exitzero.db EXITZERO_BACKUP_DIR=/app/backups
RUN mkdir /tmp/warm && cd /tmp/warm \
    && printf 'module warm\n\ngo 1.22\n' > go.mod \
    && printf 'package main\n\nimport (\n\t"fmt"\n\t"math"\n\t"os"\n\t"strconv"\n\t"strings"\n)\n\nfunc main() {\n\tfmt.Println(os.Args, math.Pi, strconv.Itoa(1), strings.ToUpper("a"))\n}\n' > main.go \
    && go build -o /dev/null . && cd / && rm -rf /tmp/warm
EXPOSE 8000
CMD ["./exitzero"]

FROM app AS server
USER root
COPY --from=docker:29-cli /usr/local/bin/docker /usr/local/bin/docker
