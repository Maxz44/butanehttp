FROM golang:1.25 as buildstep

WORKDIR /usr/src/app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -v -o /usr/local/bin/app ./...

FROM quay.io/coreos/butane:release

COPY --from=buildstep /usr/local/bin/app /usr/local/bin/app

ENTRYPOINT []

CMD ["/usr/local/bin/app"]
