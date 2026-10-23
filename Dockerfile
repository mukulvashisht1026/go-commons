FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod slices.go ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -o /example ./cmd/example
FROM scratch
COPY --from=build /example /example
USER 65534:65534
ENTRYPOINT ["/example"]
