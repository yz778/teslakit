FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY main.go Makefile ./
COPY handlers/ handlers/
COPY pkg/config/ pkg/config/
COPY pkg/geocode/ pkg/geocode/
COPY pkg/types/ pkg/types/
COPY slack/ slack/
COPY web/ web/
RUN make build

###

FROM scratch AS runner

WORKDIR /app

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --chown=1000:1000 --chmod=0500 --from=builder /app/dist/teslakit ./

USER 1000:1000

CMD ["/app/teslakit"]
