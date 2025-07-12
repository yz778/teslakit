FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go Makefile ./
RUN make build

###

FROM scratch AS runner

WORKDIR /app

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --chown=1000:1000 --chmod=0500 --from=builder /app/dist/teslakit ./

USER 1000:1000

CMD ["/app/teslakit"]
