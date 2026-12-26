# Hai image: "server" (Go, đã nhúng sẵn giao diện) và "may-ao" (ESP32 ảo).
# Mỗi cái biên dịch ở một bước riêng, image cuối chỉ có file chạy.
# Thêm "duong-ham", chỉ có lệnh ssh, dùng khi đưa demo lên Internet (compose.demo.yaml).

FROM alpine:3.23 AS duong-ham
RUN apk add --no-cache openssh-client

FROM golang:1.27.5-alpine AS build-server
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server .
RUN go build -o /colmix .

FROM alpine:3.23 AS server
# tzdata để giờ trong lịch sử là giờ Việt Nam. Chạy bằng tài khoản thường, không phải root
RUN apk add --no-cache tzdata && adduser -D -u 1000 colmix && install -d -o colmix -m 700 /du-lieu /may-ao
COPY --from=build-server /colmix /usr/local/bin/colmix
USER colmix
WORKDIR /du-lieu
CMD ["colmix"]

FROM debian:trixie-slim AS build-may-ao
RUN apt-get update && apt-get install -y --no-install-recommends g++ make libssl-dev
WORKDIR /src
COPY Makefile .
COPY esp32 esp32
COPY may-ao may-ao
RUN make may-ao

FROM debian:trixie-slim AS may-ao
RUN apt-get update && apt-get install -y --no-install-recommends libssl3t64 && rm -rf /var/lib/apt/lists/* \
 && useradd -u 1000 colmix && install -d -o colmix -m 700 /may-ao
COPY --from=build-may-ao /src/may-ao/build/may-ao /usr/local/bin/may-ao
USER colmix
CMD ["may-ao"]
