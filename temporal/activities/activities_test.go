package activities

import (
	"os"
	"testing"

	"github.com/Srivastava-samarth/sampay/config"
	"github.com/Srivastava-samarth/sampay/libs"
	"github.com/Srivastava-samarth/sampay/middlewares"
	"github.com/Srivastava-samarth/sampay/nats"
	"github.com/Srivastava-samarth/sampay/notifications"
	repositories "github.com/Srivastava-samarth/sampay/respositories"
	"github.com/Srivastava-samarth/sampay/services"
	"github.com/Srivastava-samarth/sampay/testutils"
	"gorm.io/gorm"
)

var (
	db           *gorm.DB
	cfg          *config.InternalConfig
	testRepo     *repositories.Repository
	testServices *services.Services
	testNats     *nats.NatsClient
	testLibs     *libs.Libs
)

func TestMain(m *testing.M) {
	var err error

	db, err = testutils.SetupTestDB("../../.env")
	if err != nil {
		panic(err)
	}

	testRepo = repositories.NewRepository(db)

	jwtService := middlewares.NewJwt(&config.JWTConfig{
		AccessExpiry:  "3600",
		RefreshExpiry: "86400",
	}, testRepo)

	notificationService, err := notifications.NewEmailService(config.SMTPConfig{})
	if err != nil {
		panic(err)
	}

	libs := libs.NewLibs(&config.InternalConfig{})

	testServices = services.NewServices(
		db,
		testRepo,
		libs,
		jwtService,
		notificationService,
	)

	testNats = &nats.NatsClient{}

	code := m.Run()

	if err := testutils.CleanupTestDB(db); err != nil {
		panic(err)
	}

	os.Exit(code)
}

func cleanTestDB(t *testing.T) {
	t.Helper()

	if err := testutils.CleanupTestDB(db); err != nil {
		t.Fatalf("failed to clean test DB: %v", err)
	}
}
