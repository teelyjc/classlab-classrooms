package server

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"go.uber.org/zap"

	"github.com/teelyjc/classlab/internal/config"
	"github.com/teelyjc/classlab/internal/constants"
	"github.com/teelyjc/classlab/internal/server/controllers"
	"github.com/teelyjc/classlab/internal/server/hooks"
	"github.com/teelyjc/classlab/internal/server/middlewares"
	"github.com/teelyjc/classlab/internal/validator"
	"github.com/teelyjc/classlab/pkgs"

	_ "github.com/teelyjc/classlab/docs"
)

type Server struct {
	app      *fiber.App
	config   *config.ConfigSpecs
	services *pkgs.Services
}

func New(
	cfg *config.ConfigSpecs,
	services *pkgs.Services,
) *Server {
	return &Server{
		config:   cfg,
		services: services,
	}
}

func (s *Server) Run() error {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ErrorHandler:          middlewares.ErrorHandler(),
		ServerHeader:          "ClassLab",
		StreamRequestBody:     true,
		ReadBufferSize:        8192,
		WriteBufferSize:       8192,
	})

	app.Hooks().OnListen(hooks.OnListen)
	app.Hooks().OnShutdown(hooks.OnShutdown)

	app.
		Use(middlewares.Logger()).
		Use(middlewares.Cors(&s.config.Server))

	s.app = app
	s.initRoutes()

	err := s.app.Listen(fmt.Sprintf("%s:%s", s.config.Server.Host, s.config.Server.Port))
	if err != nil {
		zap.S().Fatal("server is not listening", zap.Error(err))
	}
	return nil
}

func (s *Server) Shutdown() error {
	if err := s.app.Shutdown(); err != nil {
		zap.S().Error("server is not shutting down", zap.Error(err))
	}
	return nil
}

func (s *Server) initRoutes() {
	validator := validator.New()

	authMiddleware := middlewares.NewAuthMiddleware(s.services.AuthService)
	classroomMiddleware := middlewares.NewClassroomMiddleware(s.services.ClassroomService)
	assignmentMiddleware := middlewares.NewAssignmentMiddleware(s.services.AssignmentService)

	assignmentController := controllers.NewAssignmentController(s.services.AssignmentService)
	authController := controllers.NewAuthController(s.services.AuthService)
	classroomController := controllers.NewClassroomsController(validator, s.services.ClassroomService)
	userController := controllers.NewUserController(s.services.UserService)
	submissionController := controllers.NewSubmissionController(s.services.SubmissionService)
	lessonController := controllers.NewLessonController(s.services.LessonService)

	if constants.IsDevelopment {
		s.app.Get("/docs/*", swagger.HandlerDefault)
	}

	/* Auth */
	s.app.Get("/auth/current", authMiddleware, authController.Me)
	s.app.Post("/auth/signin", authController.SignIn)
	s.app.Delete("/auth/signout", authMiddleware, authController.SignOut)

	/* Users */
	s.app.Post("/users/signup", userController.Create)
	s.app.Patch("/users/:userId", authMiddleware, userController.Update)
	s.app.Get("/users/:userId/profile", authMiddleware, userController.GetProfile)
	s.app.Get("/users/:userId/profile-image", authMiddleware, userController.GetProfilePicture)

	/* Classrooms */
	s.app.Get("/classrooms", authMiddleware, classroomController.List)
	s.app.Post("/classrooms", authMiddleware, classroomController.Create)
	s.app.Delete("/classrooms", authMiddleware, classroomController.Delete)
	s.app.Get("/classrooms/:classroomId", authMiddleware, classroomMiddleware, classroomController.Get)
	s.app.Patch("/classrooms/:classroomId", authMiddleware, classroomMiddleware, classroomController.Update)
	s.app.Get("/classrooms/:classroomId/participants", authMiddleware, classroomMiddleware, classroomController.ListParticipants)
	s.app.Delete("/classrooms/:classroomId/participants/:participantId", authMiddleware, classroomMiddleware, classroomController.RemoveParticipant)

	/* Invitation */
	s.app.Post("/classrooms/invitation/join", authMiddleware, classroomController.JoinByInvitationCode)
	s.app.Post("/classrooms/:classroomId/invitation", authMiddleware, classroomMiddleware, classroomController.UpsertInvitation)
	s.app.Get("/classrooms/:classroomId/invitation", authMiddleware, classroomMiddleware, classroomController.GetInvitation)

	/* Assignment */
	s.app.Get("/classrooms/:classroomId/assignments", authMiddleware, classroomMiddleware, assignmentController.List)
	s.app.Post("/classrooms/:classroomId/assignments", authMiddleware, classroomMiddleware, assignmentController.Create)
	s.app.Get("/classrooms/:classroomId/assignments/:assignmentId", authMiddleware, classroomMiddleware, assignmentMiddleware, assignmentController.Get)
	s.app.Patch("/classrooms/:classroomId/assignments/:assignmentId", authMiddleware, classroomMiddleware, assignmentMiddleware, assignmentController.Edit)
	s.app.Delete("/classrooms/:classroomId/assignments/:assignmentId", authMiddleware, classroomMiddleware, assignmentMiddleware, assignmentController.Delete)

	/* Submission */
	s.app.Get("/classrooms/:classroomId/assignments/:assignmentId/submissions", authMiddleware, classroomMiddleware, assignmentMiddleware, submissionController.List)
	s.app.Post("/classrooms/:classroomId/assignments/:assignmentId/submissions", authMiddleware, classroomMiddleware, assignmentMiddleware, submissionController.Create)
	s.app.Get("/classrooms/:classroomId/assignments/:assignmentId/submissions/:submissionId", authMiddleware, classroomMiddleware, assignmentMiddleware, submissionController.Get)
	s.app.Delete("/classrooms/:classroomId/assignments/:assignmentId/submissions/:submissionId", authMiddleware, classroomMiddleware, assignmentMiddleware)

	/* Lesson */
	s.app.Post("/classrooms/:classroomId/lessons/docs", classroomMiddleware, lessonController.UploadDocument)
	s.app.Get("/classrooms/:classroomId/lessons/docs", classroomMiddleware, lessonController.ListDocuments)
	s.app.Get("/classrooms/:classroomId/lessons/docs/:documentId", classroomMiddleware, lessonController.GetDocumentById)

	s.app.Get("/classrooms/:classroomId/lessons", classroomMiddleware, lessonController.List)
	s.app.Post("/classrooms/:classroomId/lessons", classroomMiddleware, lessonController.Create)
	s.app.Get("/classrooms/:classroomId/lessons/:lessonId", classroomMiddleware, lessonController.GetById)
	s.app.Delete("/classrooms/:classroomId/lessons/:lessonId", classroomMiddleware, lessonController.DeleteLesson)
	s.app.Get("/classrooms/:classroomId/lessons/:lessonId/content", classroomMiddleware, lessonController.Stream)

	s.app.Use(middlewares.NotFoundHandler())
}
