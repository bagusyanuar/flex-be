package bootstrap

import (
	"context"
	"crypto/rsa"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/docs/openapi"
	"github.com/bagusyanuar/flex-be/internal/config"
	"github.com/bagusyanuar/flex-be/internal/middleware"
	authdelivery "github.com/bagusyanuar/flex-be/internal/modules/auth/delivery"
	authinfra "github.com/bagusyanuar/flex-be/internal/modules/auth/infrastructure"
	authusecase "github.com/bagusyanuar/flex-be/internal/modules/auth/usecase"
	customerdelivery "github.com/bagusyanuar/flex-be/internal/modules/customer/delivery"
	customerinfra "github.com/bagusyanuar/flex-be/internal/modules/customer/infrastructure"
	customerusecase "github.com/bagusyanuar/flex-be/internal/modules/customer/usecase"
	inventorydelivery "github.com/bagusyanuar/flex-be/internal/modules/inventory/delivery"
	inventoryinfra "github.com/bagusyanuar/flex-be/internal/modules/inventory/infrastructure"
	inventoryusecase "github.com/bagusyanuar/flex-be/internal/modules/inventory/usecase"
	materialdelivery "github.com/bagusyanuar/flex-be/internal/modules/material/delivery"
	materialinfra "github.com/bagusyanuar/flex-be/internal/modules/material/infrastructure"
	materialusecase "github.com/bagusyanuar/flex-be/internal/modules/material/usecase"
	purchasedelivery "github.com/bagusyanuar/flex-be/internal/modules/purchase/delivery"
	purchaseinfra "github.com/bagusyanuar/flex-be/internal/modules/purchase/infrastructure"
	purchaseusecase "github.com/bagusyanuar/flex-be/internal/modules/purchase/usecase"
	rbacdelivery "github.com/bagusyanuar/flex-be/internal/modules/rbac/delivery"
	rbacinfra "github.com/bagusyanuar/flex-be/internal/modules/rbac/infrastructure"
	rbacusecase "github.com/bagusyanuar/flex-be/internal/modules/rbac/usecase"
	salesdelivery "github.com/bagusyanuar/flex-be/internal/modules/sales/delivery"
	salesinfra "github.com/bagusyanuar/flex-be/internal/modules/sales/infrastructure"
	salesusecase "github.com/bagusyanuar/flex-be/internal/modules/sales/usecase"
	supplierdelivery "github.com/bagusyanuar/flex-be/internal/modules/supplier/delivery"
	supplierinfra "github.com/bagusyanuar/flex-be/internal/modules/supplier/infrastructure"
	supplierusecase "github.com/bagusyanuar/flex-be/internal/modules/supplier/usecase"
	uomdelivery "github.com/bagusyanuar/flex-be/internal/modules/uom/delivery"
	uominfra "github.com/bagusyanuar/flex-be/internal/modules/uom/infrastructure"
	uomusecase "github.com/bagusyanuar/flex-be/internal/modules/uom/usecase"
	userdelivery "github.com/bagusyanuar/flex-be/internal/modules/user/delivery"
	userinfra "github.com/bagusyanuar/flex-be/internal/modules/user/infrastructure"
	userusecase "github.com/bagusyanuar/flex-be/internal/modules/user/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/limiter"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

// SetupApp initializes and configures the Fiber application with core middlewares,
// health probes, and module routes.
func SetupApp(cfg *config.Config, db *gorm.DB, log *zap.Logger) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "Flex Inventory API",
	})

	// Global Middlewares
	app.Use(recover.New())
	app.Use(middleware.ZapLogger(log))
	app.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	// Liveness & Health Check Endpoints
	app.Get("/health", func(c fiber.Ctx) error {
		return response.Success(c, fiber.StatusOK, "service is healthy", fiber.Map{
			"status": "ok",
			"app":    cfg.AppName,
			"env":    cfg.AppEnv,
		})
	})

	app.Get("/health/live", func(c fiber.Ctx) error {
		return response.Success(c, fiber.StatusOK, "service is alive", fiber.Map{
			"status": "UP",
		})
	})

	app.Get("/health/ready", func(c fiber.Ctx) error {
		if db == nil {
			return response.FailWithDetails(c, fiber.StatusServiceUnavailable, "DEPENDENCY_FAILURE", "database is not initialized", fiber.Map{
				"database": "DOWN",
			})
		}

		ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()

		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(ctx) != nil {
			return response.FailWithDetails(c, fiber.StatusServiceUnavailable, "DEPENDENCY_FAILURE", "one or more dependencies are unavailable", fiber.Map{
				"database": "DOWN",
			})
		}

		return response.Success(c, fiber.StatusOK, "service is ready", fiber.Map{
			"status": "UP",
			"checks": fiber.Map{"database": "UP"},
		})
	})

	// Root API Info Endpoint
	app.Get("/", func(c fiber.Ctx) error {
		return response.Success(c, fiber.StatusOK, "welcome to Flex Inventory API", fiber.Map{
			"name":    cfg.AppName,
			"version": "1.0.0",
			"docs":    "/docs",
		})
	})

	// Embedded Modular OpenAPI / Swagger UI
	app.Get("/docs", func(c fiber.Ctx) error {
		content, err := openapi.FS.ReadFile("index.html")
		if err != nil {
			return response.Fail(c, fiber.StatusInternalServerError, "DOCS_ERROR", "failed to load API documentation")
		}
		c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
		return c.Send(content)
	})

	app.Get("/docs/common.yaml", func(c fiber.Ctx) error {
		content, err := openapi.FS.ReadFile("common.yaml")
		if err != nil {
			return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "specification not found")
		}
		c.Set(fiber.HeaderContentType, "application/yaml; charset=utf-8")
		return c.Send(content)
	})

	app.Get("/docs/versions.json", func(c fiber.Ctx) error {
		content, err := openapi.FS.ReadFile("versions.json")
		if err != nil {
			return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "versions manifest not found")
		}
		c.Set(fiber.HeaderContentType, "application/json; charset=utf-8")
		return c.Send(content)
	})

	app.Get("/docs/modules/:name", func(c fiber.Ctx) error {
		name := c.Params("name")
		if !strings.HasSuffix(name, ".yaml") || strings.Contains(name, "/") || strings.Contains(name, "..") {
			return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "module specification not found")
		}
		content, err := openapi.FS.ReadFile("modules/" + name)
		if err != nil {
			return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "module specification not found")
		}
		c.Set(fiber.HeaderContentType, "application/yaml; charset=utf-8")
		return c.Send(content)
	})

	app.Get("/swagger", func(c fiber.Ctx) error {
		return c.Redirect().Status(fiber.StatusFound).To("/docs")
	})
	app.Get("/swagger/*", func(c fiber.Ctx) error {
		return c.Redirect().Status(fiber.StatusFound).To("/docs")
	})

	// Initialize RS256 JWT Manager
	jwtManager := initJWTManager(cfg, log)
	app.Get("/.well-known/jwks.json", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(jwtManager.JWKS())
	})

	// Base API v1 route group
	api := app.Group("/api/v1")

	// Repositories
	userRepo := userinfra.NewUserRepository(db)
	refreshRepo := authinfra.NewRefreshTokenRepository(db)
	roleRepo := rbacinfra.NewRoleRepository(db)
	permRepo := rbacinfra.NewPermissionRepository(db)
	userRoleRepo := rbacinfra.NewUserRoleRepository(db)
	uomRepo := uominfra.NewUoMRepository(db)
	categoryRepo := materialinfra.NewCategoryRepository(db)
	brandRepo := materialinfra.NewBrandRepository(db)
	productRepo := materialinfra.NewProductRepository(db)
	materialRepo := materialinfra.NewMaterialRepository(db)
	conversionRepo := materialinfra.NewMaterialConversionRepository(db)
	materialUsageAdapter := materialinfra.NewUsageCheckerAdapter(db)
	supplierRepo := supplierinfra.NewSupplierRepository(db)
	customerRepo := customerinfra.NewCustomerRepository(db)
	stockRepo := inventoryinfra.NewStockRepository(db)
	stockLedgerRepo := inventoryinfra.NewStockLedgerRepository(db)
	stockAdjRepo := inventoryinfra.NewStockAdjustmentRepository(db)
	stockOpnameRepo := inventoryinfra.NewStockOpnameRepository(db)
	purchaseRepo := purchaseinfra.NewPurchaseRepository(db)
	salesRepo := salesinfra.NewSalesRepository(db)

	// Shared services
	rateLimiter := limiter.NewMemoryRateLimiter()
	permCache := rbacinfra.NewPermissionCache()
	txManager := trx.NewGormManager(db)

	// Usecases
	rbacUC := rbacusecase.NewRBACUsecase(roleRepo, permRepo, userRoleRepo, userRepo, permCache, log)
	userUC := userusecase.NewUserUsecase(userRepo, refreshRepo, log)
	uomUC := uomusecase.NewUoMUsecase(uomRepo, log)
	uomUC.SetUsageChecker(conversionRepo)

	categoryUC := materialusecase.NewCategoryUsecase(categoryRepo, log)
	categoryUC.SetUsageChecker(materialUsageAdapter)
	brandUC := materialusecase.NewBrandUsecase(brandRepo, log)
	brandUC.SetUsageChecker(materialUsageAdapter)

	materialUC := materialusecase.NewMaterialUsecase(materialRepo, conversionRepo, productRepo, uomRepo, txManager, log)
	productUC := materialusecase.NewProductUsecase(productRepo, categoryRepo, brandRepo, materialRepo, materialUC, txManager, log)
	supplierUC := supplierusecase.NewSupplierUsecase(supplierRepo, log)
	customerUC := customerusecase.NewCustomerUsecase(customerRepo, log)
	invMatAdapter := &inventoryMaterialAdapter{matRepo: materialRepo, prodRepo: productRepo, convRepo: conversionRepo}
	invUoMAdapter := &inventoryUoMAdapter{uomRepo: uomRepo}
	stockUC := inventoryusecase.NewStockUsecase(stockRepo, stockLedgerRepo, invMatAdapter, invUoMAdapter, txManager, log)
	stockAdjUC := inventoryusecase.NewStockAdjustmentUsecase(stockAdjRepo, stockUC, invMatAdapter, invUoMAdapter, txManager, log)
	stockOpnameUC := inventoryusecase.NewStockOpnameUsecase(stockOpnameRepo, stockRepo, stockLedgerRepo, stockUC, invMatAdapter, invUoMAdapter, txManager, log)
	purchaseUC := purchaseusecase.NewPurchaseUsecase(
		purchaseRepo,
		&purchaseSupplierAdapter{repo: supplierRepo},
		&purchaseMaterialAdapter{matRepo: materialRepo},
		&purchaseUoMAdapter{uomRepo: uomRepo},
		&purchaseStockMutatorAdapter{stockUC: stockUC},
		txManager,
		log,
	)
	salesUC := salesusecase.NewSalesUsecase(
		salesRepo,
		&salesCustomerAdapter{repo: customerRepo},
		&salesMaterialAdapter{matRepo: materialRepo},
		&salesUoMAdapter{uomRepo: uomRepo},
		&salesStockMutatorAdapter{stockUC: stockUC},
		txManager,
		log,
	)
	authUC := authusecase.NewAuthUsecase(userRepo, refreshRepo, jwtManager, rateLimiter, authusecase.AuthConfig{
		AccessExpiration:  cfg.JWTExpiration,
		RefreshExpiration: cfg.JWTRefreshExpiration,
		MaxLoginAttempts:  cfg.AuthMaxLoginAttempts,
		LockoutDuration:   cfg.AuthLockoutDuration,
	}, log)
	authUC.SetRBACProvider(&authRBACAdapter{rbacUC: rbacUC})

	// HTTP Handlers
	isProd := cfg.AppEnv == "production"
	authdelivery.NewAuthHandler(api, authUC, jwtManager, cfg.RefreshTokenCookieName, isProd)
	userdelivery.NewUserHandler(api, userUC, jwtManager, rbacUC)
	rbacdelivery.NewRBACHandler(api, rbacUC, jwtManager)
	uomdelivery.NewUoMHandler(api, uomUC, jwtManager, rbacUC)
	materialdelivery.NewCategoryHandler(api, categoryUC, jwtManager, rbacUC)
	materialdelivery.NewBrandHandler(api, brandUC, jwtManager, rbacUC)
	materialdelivery.NewProductHandler(api, productUC, jwtManager, rbacUC)
	materialdelivery.NewMaterialHandler(api, materialUC, jwtManager, rbacUC)
	supplierdelivery.NewSupplierHandler(api, supplierUC, jwtManager, rbacUC)
	customerdelivery.NewCustomerHandler(api, customerUC, jwtManager, rbacUC)
	inventorydelivery.NewInventoryHandler(api, stockUC, stockAdjUC, stockOpnameUC, jwtManager, rbacUC)
	purchasedelivery.NewPurchaseHandler(api, purchaseUC, jwtManager, rbacUC)
	salesdelivery.NewSalesHandler(api, salesUC, jwtManager, rbacUC)

	return app
}

type authRBACAdapter struct {
	rbacUC *rbacusecase.RBACUsecase
}

func (a *authRBACAdapter) GetUserAuthContext(ctx context.Context, userID string) (authusecase.UserAuthContext, error) {
	info, err := a.rbacUC.GetUserAuthInfo(ctx, userID)
	if err != nil {
		return authusecase.UserAuthContext{}, err
	}
	roles := make([]authusecase.UserRoleSummary, len(info.Roles))
	for i, r := range info.Roles {
		roles[i] = authusecase.UserRoleSummary{
			ID:   r.ID,
			Code: r.Code,
			Name: r.Name,
		}
	}
	return authusecase.UserAuthContext{
		IsAdministrator: info.IsAdministrator,
		Roles:           roles,
		Permissions:     info.Permissions,
	}, nil
}

func initJWTManager(cfg *config.Config, log *zap.Logger) *jwt.Manager {
	var privKey *rsa.PrivateKey
	var pubKey *rsa.PublicKey
	var err error

	if cfg.JWTPrivateKeyPath != "" && cfg.JWTPublicKeyPath != "" {
		privBytes, errPriv := os.ReadFile(cfg.JWTPrivateKeyPath)
		pubBytes, errPub := os.ReadFile(cfg.JWTPublicKeyPath)
		if errPriv == nil && errPub == nil {
			privKey, err = jwt.ParsePrivateKeyFromPEM(privBytes)
			if err == nil {
				pubKey, err = jwt.ParsePublicKeyFromPEM(pubBytes)
			}
		}
	}

	if privKey == nil || pubKey == nil {
		log.Info("no RSA keypair configured on disk; generating ephemeral 2048-bit RSA keypair for environment", zap.String("env", cfg.AppEnv))
		privKey, pubKey, err = jwt.GenerateRSAKeyPair(2048)
		if err != nil {
			log.Fatal("failed to generate RSA keypair for JWT manager", zap.Error(err))
		}
	}

	return jwt.NewRSAManager(privKey, pubKey, cfg.JWTIssuer, cfg.JWTAudience)
}
