# ใช้ Go image
FROM golang:1.22-alpine AS builder

# ติดตั้ง dependencies ที่จำเป็น
RUN apk add --no-cache git

# ตั้งค่า working dir
WORKDIR /app

# copy go mod และ download dependency ก่อน (cache ได้)
COPY go.mod go.sum ./
RUN go mod download

# copy source code
COPY . .

# build binary
RUN go build -o main .

# stage runtime
FROM alpine:latest
WORKDIR /app

# copy binary จาก builder
COPY --from=builder /app/main .

EXPOSE 3000
CMD ["./main"]
