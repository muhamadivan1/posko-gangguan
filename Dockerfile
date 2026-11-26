# Tahap 1: build. Image golang berisi compiler Go.
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
# CGO_ENABLED=0 menghasilkan binary statis yang tidak butuh pustaka C.
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/posko ./cmd/posko

# Tahap 2: image akhir yang sangat kecil, hanya berisi binary.
FROM alpine:3.20
RUN adduser -D -u 10001 posko && mkdir -p /data && chown posko /data
USER posko
WORKDIR /app
COPY --from=build /out/posko /app/posko
ENV PORT=8080 DATA_FILE=/data/posko.json
EXPOSE 8080
CMD ["/app/posko"]
