package main

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bagusyanuar/flex-be/internal/config"
	rbacdomain "github.com/bagusyanuar/flex-be/internal/modules/rbac/domain"
	rbacinfra "github.com/bagusyanuar/flex-be/internal/modules/rbac/infrastructure"
	userdomain "github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	userinfra "github.com/bagusyanuar/flex-be/internal/modules/user/infrastructure"
	applogger "github.com/bagusyanuar/flex-be/pkg/logger"
	"github.com/bagusyanuar/flex-be/pkg/password"
)

const (
	defaultAdminName     = "Administrator"
	defaultAdminUsername = "administrator"
	defaultAdminPassword = "@Administrator1234"
)

func main() {
	cfg := config.Load()

	log := applogger.Init(applogger.Config{
		Env:        cfg.AppEnv,
		FilePath:   cfg.LogFilePath,
		MaxSizeMB:  cfg.LogMaxSizeMB,
		MaxBackups: cfg.LogMaxBackups,
		MaxAgeDays: cfg.LogMaxAgeDays,
		Compress:   cfg.LogCompress,
	})
	defer applogger.Sync()

	db := config.ConnectDatabase(cfg, log)
	defer func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}()

	if err := seedAdministrator(db, log); err != nil {
		log.Fatal("failed to seed administrator", zap.Error(err))
	}

	log.Info("database seeding completed successfully")
}

func seedAdministrator(db *gorm.DB, log *zap.Logger) error {
	return db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		// 1. Ensure ADMINISTRATOR system role exists
		var role rbacinfra.RoleModel
		err := tx.Where("UPPER(code) = ?", rbacdomain.AdministratorRoleCode).First(&role).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			desc := "Built-in superadmin role with full access to all features"
			role = rbacinfra.RoleModel{
				ID:          uuid.NewString(),
				Code:        rbacdomain.AdministratorRoleCode,
				Name:        defaultAdminName,
				Description: &desc,
				IsSystem:    true,
				Status:      string(rbacdomain.RoleStatusActive),
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			if err := tx.Create(&role).Error; err != nil {
				return err
			}
			log.Info("created ADMINISTRATOR role", zap.String("role_id", role.ID))
		} else if err != nil {
			return err
		}

		// 2. Ensure administrator user exists
		var user userinfra.UserModel
		err = tx.Where("LOWER(username) = ?", defaultAdminUsername).First(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			hashed, hashErr := password.Hash(defaultAdminPassword)
			if hashErr != nil {
				return hashErr
			}

			user = userinfra.UserModel{
				ID:           uuid.NewString(),
				Name:         defaultAdminName,
				Username:     defaultAdminUsername,
				PasswordHash: hashed,
				Status:       string(userdomain.StatusActive),
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
			log.Info("created administrator user", zap.String("user_id", user.ID), zap.String("username", user.Username))
		} else if err != nil {
			return err
		} else {
			log.Info("administrator user already exists", zap.String("user_id", user.ID), zap.String("username", user.Username))
		}

		// 3. Assign ADMINISTRATOR role to administrator user (idempotent)
		userRole := rbacinfra.UserRoleModel{
			UserID:    user.ID,
			RoleID:    role.ID,
			CreatedAt: now,
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&userRole).Error; err != nil {
			return err
		}

		log.Info("ensured ADMINISTRATOR role assignment", zap.String("user_id", user.ID), zap.String("role_id", role.ID))
		return nil
	})
}
