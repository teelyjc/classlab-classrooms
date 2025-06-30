package server

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"

	"github.com/teelyjc/classlab-students-platform/internal/config"
	"github.com/teelyjc/classlab-students-platform/internal/constants"
	"github.com/teelyjc/classlab-students-platform/internal/validator"
	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/server/controllers"
	"github.com/teelyjc/classlab-students-platform/server/hooks"
	"github.com/teelyjc/classlab-students-platform/server/middlewares"

	_ "github.com/teelyjc/classlab-students-platform/docs"
)

type Server struct {
	app          *fiber.App
	config       *config.ConfigSpecs
	repositories *domains.Repositories
	usecases     *domains.Usecases
}

func New(
	config *config.ConfigSpecs,
	repositories *domains.Repositories,
	usecases *domains.Usecases,
) *Server {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ErrorHandler:          middlewares.ErrorHandler(),
	})

	app.Hooks().OnListen(hooks.OnListen)
	app.Hooks().OnShutdown(hooks.OnShutdown)

	app.
		Use(middlewares.Logger()).
		Use(middlewares.RequestIdentifier()).
		Use(middlewares.Cors(&config.Server))

	return &Server{
		app:          app,
		config:       config,
		repositories: repositories,
		usecases:     usecases,
	}
}

func (s *Server) Start() error {
	s.initRoutes()

	err := s.app.Listen(fmt.Sprintf("%s:%s", s.config.Server.Host, s.config.Server.Port))
	if err != nil {
		return fmt.Errorf("error, %w", err)
	}

	return nil
}

func (s *Server) Shutdown() error {
	err := s.app.ShutdownWithTimeout(5 * time.Second)
	if err != nil {
		return fmt.Errorf("error, %w", err)
	}

	return nil
}

func (s *Server) initRoutes() {
	validator := validator.New()

	_ = controllers.NewAuthController(s.usecases.AuthUsecases)
	_ = controllers.NewClassroomsController(validator, s.usecases.ClassroomUsecases)
	_ = controllers.NewUserController()

	if constants.IsDevelopment {
		s.app.Get("/docs/*", swagger.HandlerDefault)
	}

	s.app.Use(middlewares.NotFoundHandler())
}
