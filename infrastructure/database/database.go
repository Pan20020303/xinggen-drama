package database

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/drama-generator/backend/domain/models"
	"github.com/drama-generator/backend/pkg/config"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func NewDatabase(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := cfg.DSN()

	if cfg.Type == "sqlite" {
		dbDir := filepath.Dir(dsn)
		if err := os.MkdirAll(dbDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	gormConfig := &gorm.Config{
		Logger: NewCustomLogger(),
	}

	var db *gorm.DB
	var err error

	if cfg.Type == "sqlite" {
		// 使用 modernc.org/sqlite 纯 Go 驱动（无需 CGO）
		// 添加并发优化参数：WAL 模式、busy_timeout、cache
		dsnWithParams := dsn + "?_journal_mode=WAL&_busy_timeout=5000&_synchronous=NORMAL&cache=shared"
		db, err = gorm.Open(sqlite.Dialector{
			DriverName: "sqlite",
			DSN:        dsnWithParams,
		}, gormConfig)
	} else {
		db, err = gorm.Open(mysql.Open(dsn), gormConfig)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	// SQLite 连接池配置（限制并发连接数）
	if cfg.Type == "sqlite" {
		sqlDB.SetMaxIdleConns(1)
		sqlDB.SetMaxOpenConns(1) // SQLite 单写入，限制为 1
	} else {
		sqlDB.SetMaxIdleConns(cfg.MaxIdle)
		sqlDB.SetMaxOpenConns(cfg.MaxOpen)
	}
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	modelList := []interface{}{
		&models.User{},
		// 用户与计费
		&models.User{},
		&models.CreditTransaction{},
		&models.AdminAuditLog{},
		&models.Team{},
		&models.TeamMember{},
		&models.TeamInvite{},

		// 核心模型
		&models.Drama{},
		&models.Episode{},
		&models.Character{},
		&models.Scene{},
		&models.Storyboard{},
		&models.FramePrompt{},
		&models.Prop{},

		// 生成相关
		&models.ImageGeneration{},
		&models.VideoGeneration{},
		&models.VideoMerge{},

		// AI配置
		&models.AIServiceConfig{},
		&models.AIServiceProvider{},

		// 资源管理
		&models.Asset{},
		&models.CharacterLibrary{},

		// 任务管理
		&models.AsyncTask{},
	}

	for _, model := range modelList {
		if err := db.AutoMigrate(model); err != nil {
			if isIgnorableMySQLAutoMigrateError(err) {
				continue
			}
			return err
		}
	}

	if err := ensureUserProfileSchema(db); err != nil {
		return err
	}
	if err := ensureTeamCollaborationSchema(db); err != nil {
		return err
	}

	return nil
}

func ensureUserProfileSchema(db *gorm.DB) error {
	if db.Migrator().HasColumn(&models.User{}, "display_name") {
		return nil
	}
	return db.Migrator().AddColumn(&models.User{}, "DisplayName")
}

func ensureTeamCollaborationSchema(db *gorm.DB) error {
	switch db.Dialector.Name() {
	case "mysql":
		statements := []string{
			`CREATE TABLE IF NOT EXISTS teams (
				id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
				name VARCHAR(120) NOT NULL,
				avatar_url VARCHAR(1000) NULL,
				owner_id BIGINT UNSIGNED NOT NULL,
				created_at DATETIME(3) NOT NULL,
				updated_at DATETIME(3) NOT NULL,
				PRIMARY KEY (id),
				INDEX idx_teams_owner_id (owner_id)
			)`,
			`CREATE TABLE IF NOT EXISTS team_members (
				id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
				team_id BIGINT UNSIGNED NOT NULL,
				user_id BIGINT UNSIGNED NOT NULL,
				role VARCHAR(20) NOT NULL DEFAULT 'member',
				created_at DATETIME(3) NOT NULL,
				updated_at DATETIME(3) NOT NULL,
				PRIMARY KEY (id),
				UNIQUE INDEX idx_team_member_user (team_id, user_id),
				INDEX idx_team_members_user_id (user_id)
			)`,
			`CREATE TABLE IF NOT EXISTS team_invites (
				id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
				team_id BIGINT UNSIGNED NOT NULL,
				code VARCHAR(64) NOT NULL,
				role VARCHAR(20) NOT NULL DEFAULT 'member',
				status VARCHAR(20) NOT NULL DEFAULT 'active',
				created_by BIGINT UNSIGNED NOT NULL,
				used_by BIGINT UNSIGNED NULL,
				used_at DATETIME(3) NULL,
				expires_at DATETIME(3) NOT NULL,
				created_at DATETIME(3) NOT NULL,
				updated_at DATETIME(3) NOT NULL,
				PRIMARY KEY (id),
				UNIQUE INDEX idx_team_invites_code (code),
				INDEX idx_team_invites_team_id (team_id),
				INDEX idx_team_invites_status (status),
				INDEX idx_team_invites_created_by (created_by),
				INDEX idx_team_invites_used_by (used_by),
				INDEX idx_team_invites_expires_at (expires_at)
			)`,
		}
		for _, statement := range statements {
			if err := db.Exec(statement).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func isIgnorableMySQLAutoMigrateError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Error 1091") && strings.Contains(msg, "Can't DROP 'uni_")
}
