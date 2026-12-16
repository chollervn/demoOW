FROM golang:1.26-bookworm AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY src/ ./src/
RUN CGO_ENABLED=0 go build -trimpath -o /owsec-demo ./src

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /owsec-demo /owsec-demo
USER 65532:65532
EXPOSE 16001
ENTRYPOINT ["/owsec-demo"]
