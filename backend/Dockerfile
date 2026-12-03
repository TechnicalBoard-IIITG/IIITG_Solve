FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/iiitgsolve/ ./cmd/...

FROM build AS judge-check
RUN CGO_ENABLED=0 go test -c -o /judge.test ./internal/judge

FROM alpine:3.23
COPY --from=build /bin/iiitgsolve/ /usr/local/bin/
USER 65534:65534
CMD ["api"]
