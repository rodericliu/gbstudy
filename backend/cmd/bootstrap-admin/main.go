package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rodericliu/gbstudy/backend/internal/auth"
	"github.com/rodericliu/gbstudy/backend/internal/config"
	"github.com/rodericliu/gbstudy/backend/internal/db"
	"github.com/rodericliu/gbstudy/backend/internal/email"
	"github.com/rodericliu/gbstudy/backend/internal/reserved"
	"github.com/rodericliu/gbstudy/backend/internal/user"
)

func main() {
	os.Exit(run())
}

func run() int {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()

	outPath := os.Getenv("ADMIN_PASSWORD_FILE")
	if outPath == "" {
		outPath = filepath.Join(".local", "admin-bootstrap-password")
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()
	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	users := user.NewStore(pool)
	norm := email.Normalize(reserved.AdminEmail)

	u, err := users.ByNormalizedEmail(ctx, norm)
	if err != nil {
		log.Fatalf("lookup: %v", err)
	}

	if u.ID != 0 && !u.IsAdmin {
		fmt.Println("管理员邮箱已作为普通用户存在，不会提升权限；请使用其他方式处理。")
		return 1
	}

	hasPassword := u.PasswordHash != nil && *u.PasswordHash != ""
	if u.ID != 0 && u.IsAdmin && hasPassword {
		fmt.Println("管理员已存在且已设置密码，跳过引导。")
		return 0
	}

	if err := ensurePasswordFileWritable(outPath); err != nil {
		log.Fatalf("password file path not writable (%s): %v", outPath, err)
	}

	if u.ID == 0 {
		u, _, err = users.EnsureAdmin(ctx, norm)
		if err != nil {
			log.Fatalf("create admin: %v", err)
		}
	}

	plain, err := auth.RandomPassword(24)
	if err != nil {
		log.Fatalf("password: %v", err)
	}
	hash, err := auth.HashPassword(plain)
	if err != nil {
		log.Fatalf("hash: %v", err)
	}

	updated, err := users.SetPasswordHashIfEmpty(ctx, u.ID, hash)
	if err != nil {
		log.Fatalf("update: %v", err)
	}
	if !updated {
		fmt.Println("管理员已存在且已设置密码，跳过引导。")
		return 0
	}

	if err := os.WriteFile(outPath, []byte(plain+"\n"), 0o600); err != nil {
		if clr := users.ClearPasswordHash(ctx, u.ID, hash); clr != nil {
			log.Printf("rollback password hash failed: %v", clr)
		}
		log.Fatalf("write password file: %v", err)
	}

	fmt.Printf("已创建/更新管理员账号 %s。初始密码已写入本地文件（勿提交版本库）：%s\n", norm, outPath)
	return 0
}

func ensurePasswordFileWritable(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	probe := filepath.Join(dir, ".admin-bootstrap-write-probe")
	if err := os.WriteFile(probe, []byte("ok\n"), 0o600); err != nil {
		return err
	}
	return os.Remove(probe)
}