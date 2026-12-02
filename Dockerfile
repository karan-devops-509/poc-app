FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/poc-app .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/poc-app /poc-app
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/poc-app"]
