package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"laynar/internal/db"
	"laynar/internal/env"
)

func main() {
	loadDotEnv()

	cfg := db.ConfigFromEnv()
	if cfg.Password == "" {
		log.Fatal("DB_PASSWORD가 비어 있습니다. .env 파일을 dbserver과 같은 폴더에 두세요")
	}

	log.Printf("연결 시도: host=%s port=%s user=%s db=%s", cfg.Host, cfg.Port, cfg.User, cfg.Database)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Println("1/3 데이터베이스 생성...")
	if err := db.EnsureDatabase(ctx, cfg); err != nil {
		log.Fatalf("DB 생성 실패: %v", err)
	}

	log.Println("2/3 데이터베이스 연결...")
	conn, err := db.Open(cfg)
	if err != nil {
		log.Fatalf("DB 연결 실패: %v", err)
	}
	defer conn.Close()

	log.Println("3/3 테이블 생성...")
	if err := db.Migrate(ctx, conn); err != nil {
		log.Fatalf("마이그레이션 실패: %v", err)
	}

	tables, err := db.ListTables(ctx, conn)
	if err != nil {
		log.Fatalf("테이블 확인 실패: %v", err)
	}
	log.Printf("현재 테이블: %s", strings.Join(tables, ", "))

	fmt.Fprintf(os.Stdout, "완료 (host=%s port=%s db=%s)\n", cfg.Host, cfg.Port, cfg.Database)
}

func loadDotEnv() {
	paths := []string{".env"}
	if exe, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exe), ".env"))
	}
	for _, path := range paths {
		if err := env.LoadFile(path); err == nil {
			log.Printf(".env 로드: %s", path)
			return
		}
	}
}
