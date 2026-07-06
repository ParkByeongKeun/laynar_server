.PHONY: build deploy

# Linux 서버용 바이너리 빌드
build:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/dbserver ./cmd/dbserver

# 빌드 후 서버로 전송 (SERVER=user@ijoon.iptime.org 로 덮어쓸 수 있음)
deploy: build
	scp bin/dbserver .env.example $(SERVER):~/laynar/
