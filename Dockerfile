FROM --platform=$BUILDPLATFORM golang:1.27.5 AS build

ARG TARGETOS TARGETARCH
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o /esplogbridge ./cmd/esplogbridge

FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=build /esplogbridge /usr/local/bin/esplogbridge

ENTRYPOINT ["/usr/local/bin/esplogbridge", "--config", "/etc/esplogbridge.yaml"]
