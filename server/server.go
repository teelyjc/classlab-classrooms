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
	app      *fiber.App
	config   *config.ConfigSpecs
	usecases *domains.Usecases
}

func New(
	cfg *config.ConfigSpecs,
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
		Use(middlewares.Cors(&cfg.Server))

	return &Server{
		app:      app,
		config:   cfg,
		usecases: usecases,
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

	authMiddleware := middlewares.NewAuthMiddleware(s.usecases.AuthUsecases)
	classroomMiddleware := middlewares.NewClassroomMiddleware(s.usecases.ClassroomUsecases)
	assignmentMiddleware := middlewares.NewAssignmentMiddleware(s.usecases.AssignmentUsecases)

	assignmentController := controllers.NewAssignmentController(s.usecases.AssignmentUsecases)
	authController := controllers.NewAuthController(s.usecases.AuthUsecases)
	classroomController := controllers.NewClassroomsController(validator, s.usecases.ClassroomUsecases)
	userController := controllers.NewUserController(s.usecases.UserUsecases)
	submissionController := controllers.NewSubmissionController(s.usecases.SubmissionUsecases)
	lessonController := controllers.NewLessonController(s.usecases.LessonUsecases)

	if constants.IsDevelopment {
		s.app.Get("/docs/*", swagger.HandlerDefault)
	}

	/* Auth */
	s.app.Get("/auth/me", authMiddleware, authController.Me)
	s.app.Post("/auth/signin", authController.SignIn)
	s.app.Delete("/auth/signout", authMiddleware, authController.SignOut)

	/* Users */
	s.app.Post("/users", authMiddleware, userController.Create)
	s.app.Patch("/users/:userId", authMiddleware, userController.Update)
	s.app.Get("/users/:userId/profile", authMiddleware, userController.GetProfile)
	s.app.Get("/users/:userId/profile-image", authMiddleware, userController.GetProfilePicture)

	/* Classrooms */
	s.app.Get("/classrooms", authMiddleware, classroomController.List)
	s.app.Post("/classrooms", authMiddleware, classroomController.Create)
	s.app.Post("/classrooms/join", authMiddleware, classroomController.JoinByInvitationCode)
	s.app.Delete("/classrooms", authMiddleware, classroomController.Delete)
	s.app.Get("/classrooms/:classroomId", authMiddleware, classroomMiddleware, classroomController.Get)
	s.app.Patch("/classrooms/:classroomId", authMiddleware, classroomMiddleware, classroomController.Update)
	s.app.Get("/classrooms/:classroomId/participants", authMiddleware, classroomMiddleware, classroomController.ListParticipants)

	s.app.Post("/classrooms/:classroomId/invitation", authMiddleware, classroomMiddleware, classroomController.CreateInvitationCode)
	s.app.Get("/classrooms/:classroomId/invitation", authMiddleware, classroomMiddleware, classroomController.ListInvitation)

	/* Assignment */
	s.app.Get("/classrooms/:classroomId/assignments", authMiddleware, classroomMiddleware, assignmentController.List)
	s.app.Post("/classrooms/:classroomId/assignments", authMiddleware, classroomMiddleware, assignmentController.Create)
	s.app.Get("/classrooms/:classroomId/assignments/:assignmentId", authMiddleware, classroomMiddleware, assignmentMiddleware, assignmentController.Get)
	s.app.Patch("/classrooms/:classroomId/assignments/:assignmentId", authMiddleware, classroomMiddleware, assignmentMiddleware, assignmentController.Edit)
	s.app.Delete("/classrooms/:classroomId/assignments/:assignmentId", authMiddleware, classroomMiddleware, assignmentMiddleware, assignmentController.Delete)

	/* Submission */
	s.app.Post("/classrooms/:classroomId/submission", authMiddleware, classroomMiddleware, submissionController.Create)
	s.app.Post("/classrooms/:classroomId/submission/:submissionId", authMiddleware, classroomMiddleware, submissionController.Update)
	s.app.Delete("/classrooms/:classroomId/submission/:submissionId", authMiddleware, classroomMiddleware, submissionController.Delete)

	/* Lesson */
	s.app.Get("/classrooms/:classroomId/lessons/:lessonId", authMiddleware, classroomMiddleware, lessonController.Stream)

	s.app.Use(middlewares.NotFoundHandler())
}
