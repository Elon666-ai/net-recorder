# =======================================================
# Stage 1: Build binary
# =======================================================
FROM golang:1.24-alpine AS builder

WORKDIR /app
RUN apk add --no-cache tzdata git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Install dependencies and build
RUN go build -ldflags="-s -w -X 'main.BuildTime=$(date +'%Y-%m-%d %H:%M:%S')'" \
  -o bin/net-recorder.exe main.go

# Runtime stage
FROM selenium/ffmpeg:latest

WORKDIR /web/project
USER root

RUN apt-get update && \
    apt-get install -y --no-install-recommends tzdata && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone && \
    dpkg-reconfigure -f noninteractive tzdata && \
    apt-get -y install curl unzip wget tar && \
    curl "https://awscli.amazonaws.com/awscli-exe-linux-x86_64-2.0.30.zip" -o "awscliv2.zip" && \
    unzip awscliv2.zip && ./aws/install 
ENV TZ=Asia/Shanghai
COPY --from=builder /app/bin/net-recorder.exe app.exe
COPY --from=builder /app/bin/conf ./conf

EXPOSE 8080

ENTRYPOINT ["sh", "-c", "/web/project/app.exe"]
