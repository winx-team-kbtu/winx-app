package api

import (
	"net/http"

	"winx-profile/internal/app/core/helpers/response"
	"winx-profile/internal/app/core/http/middleware"
	corevalidation "winx-profile/internal/app/core/validation"
	academicHandler "winx-profile/internal/app/domain/handlers/academic"
	adminHandler "winx-profile/internal/app/domain/handlers/admin"
	choiceHandler "winx-profile/internal/app/domain/handlers/choice"
	conversationHandler "winx-profile/internal/app/domain/handlers/conversation"
	courseHandler "winx-profile/internal/app/domain/handlers/course"
	deckHandler "winx-profile/internal/app/domain/handlers/deck"
	erasureHandler "winx-profile/internal/app/domain/handlers/erasure"
	interestHandler "winx-profile/internal/app/domain/handlers/interest"
	locationHandler "winx-profile/internal/app/domain/handlers/location"
	photoHandler "winx-profile/internal/app/domain/handlers/photo"
	profileHandler "winx-profile/internal/app/domain/handlers/profile"
	recruitmentHandler "winx-profile/internal/app/domain/handlers/recruitment"
	taskHandler "winx-profile/internal/app/domain/handlers/task"
	teamHandler "winx-profile/internal/app/domain/handlers/team"
	conversationRepository "winx-profile/internal/app/domain/repositories/conversation"
	erasureRepository "winx-profile/internal/app/domain/repositories/erasure"
	profileRepository "winx-profile/internal/app/domain/repositories/profile"
	academicService "winx-profile/internal/app/domain/services/academic"
	choiceService "winx-profile/internal/app/domain/services/choice"
	courseService "winx-profile/internal/app/domain/services/course"
	deckService "winx-profile/internal/app/domain/services/deck"
	erasureService "winx-profile/internal/app/domain/services/erasure"
	interestService "winx-profile/internal/app/domain/services/interest"
	locationService "winx-profile/internal/app/domain/services/location"
	photoService "winx-profile/internal/app/domain/services/photo"
	profileService "winx-profile/internal/app/domain/services/profile"
	recruitmentService "winx-profile/internal/app/domain/services/recruitment"
	taskService "winx-profile/internal/app/domain/services/task"
	teamService "winx-profile/internal/app/domain/services/team"
	"winx-profile/pkg/cache"
	"winx-profile/pkg/geoip"

	"github.com/gin-gonic/gin"
)

var mainRouter *gin.RouterGroup
var authUserRouter *gin.RouterGroup

func (s *Server) initRoutes() error {
	handler = router()

	if err := s.initHealthCheck(); err != nil {
		return err
	}

	return s.initDomainRoutes()
}

func (s *Server) initHealthCheck() error {
	handler.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, response.SuccessResponse(nil, response.OK))
	})

	return nil
}

func (s *Server) initDomainRoutes() error {
	mainRouter = handler.Group("")
	mainRouter.Use(middleware.ApiKey())
	authUserRouter = mainRouter.Group("")

	authUserMiddleware := middleware.NewAuthUserMiddleware(s.cache)
	binder := corevalidation.NewBinder(s.validator)

	authUserRouter.Use(authUserMiddleware.AuthUser(), authUserMiddleware.ContextWithAuthUser())
	adminDocuments := adminHandler.ProfileDocuments(s.pgdb, s.mongoDB)
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete} {
		authUserRouter.Handle(method, "/admin/records", adminDocuments)
	}

	profiles, err := profileService.NewService(s.mongoDB, s.pgdb)
	if err != nil {
		return err
	}

	photos := photoService.NewService(s.pgdb, s.s3Storage)
	interests := interestService.NewService(s.pgdb)
	geoipCache := cache.NewRedisCache(s.rdb, "geoip")
	locations := locationService.NewService(geoip.NewCachedClient(geoip.NewClient(), geoipCache))

	s.initProfileRoutes(profileHandler.NewHandler(profiles, binder))
	s.initPhotoRoutes(photoHandler.NewHandler(photos))
	s.initInterestRoutes(interestHandler.NewHandler(interests))
	s.initLocationRoutes(locationHandler.NewHandler(locations))
	s.initAcademicRoutes(academicHandler.NewHandler(academicService.NewService(s.pgdb), binder))
	s.initDeckRoutes(deckHandler.NewHandler(deckService.NewService(s.pgdb), binder))
	s.initChoiceRoutes(choiceHandler.NewHandler(choiceService.NewService(s.pgdb), binder))
	conversations := conversationHandler.NewHandler(conversationRepository.New(s.pgdb), binder)
	conversationRoutes := authUserRouter.Group("/profile/academic/conversations")
	conversationRoutes.GET("", conversations.List)
	conversationRoutes.GET("/detail", conversations.Get)
	conversationRoutes.GET("/messages", conversations.Messages)
	conversationRoutes.POST("/decision", conversations.Decide)
	conversationRoutes.POST("/teammate", conversations.OpenForTeammate)
	s.initTeamRoutes(teamHandler.NewHandler(teamService.NewService(s.pgdb), binder))
	authUserRouter.POST("/profile/academic/teams/member", teamHandler.ManageMember(s.pgdb))
	s.initRecruitmentRoutes(recruitmentHandler.NewHandler(recruitmentService.NewService(s.pgdb), binder))
	s.initTaskRoutes(taskHandler.NewHandler(taskService.NewService(s.pgdb), binder))
	s.initInternalRoutes(erasureHandler.NewHandler(erasureService.NewService(
		erasureRepository.NewRepository(s.pgdb),
		s.s3Storage,
		profileRepository.NewRepository(s.mongoDB),
	)))
	s.initCourseRoutes(courseHandler.NewHandler(courseService.NewService(s.pgdb), binder))

	return nil
}

func (s *Server) initProfileRoutes(handler *profileHandler.Handler) {
	profileRoutes := authUserRouter.Group("/profile")
	profileRoutes.GET("/me", handler.GetMe)
	profileRoutes.POST("/store", handler.Store)
}

func (s *Server) initPhotoRoutes(handler *photoHandler.Handler) {
	profileRoutes := authUserRouter.Group("/profile")
	profileRoutes.GET("/photo", handler.GetMe)
	profileRoutes.POST("/photo/store", handler.Store)
}

func (s *Server) initInterestRoutes(handler *interestHandler.Handler) {
	profileRoutes := authUserRouter.Group("/profile")
	profileRoutes.GET("/interests", handler.List)
}

func (s *Server) initLocationRoutes(handler *locationHandler.Handler) {
	profileRoutes := authUserRouter.Group("/profile")
	profileRoutes.GET("/location/ip", handler.LookupByIP)
}

func (s *Server) initCourseRoutes(handler *courseHandler.Handler) {
	courseRoutes := authUserRouter.Group("/profile/academic/courses")
	courseRoutes.GET("", handler.List)
	courseRoutes.GET("/me", handler.GetMine)
	courseRoutes.PUT("/me", handler.SaveMine)
}

func (s *Server) initAcademicRoutes(handler *academicHandler.Handler) {
	academicRoutes := authUserRouter.Group("/profile/academic")
	academicRoutes.GET("/me", handler.GetMe)
	academicRoutes.PUT("/me", handler.SaveMe)
}

func (s *Server) initDeckRoutes(handler *deckHandler.Handler) {
	deckRoutes := authUserRouter.Group("/profile/academic")
	deckRoutes.GET("/deck", handler.List)
}

func (s *Server) initChoiceRoutes(handler *choiceHandler.Handler) {
	choiceRoutes := authUserRouter.Group("/profile/academic")
	choiceRoutes.PUT("/choices", handler.Store)
	choiceRoutes.GET("/shortlist", handler.Shortlist)
}

func (s *Server) initTeamRoutes(handler *teamHandler.Handler) {
	teamRoutes := authUserRouter.Group("/profile/academic/teams")
	teamRoutes.POST("", handler.Store)
	teamRoutes.GET("/me", handler.GetMine)
	teamRoutes.POST("/join", handler.Join)
	teamRoutes.GET("/roster", handler.Roster)
}

func (s *Server) initRecruitmentRoutes(handler *recruitmentHandler.Handler) {
	recruitmentRoutes := authUserRouter.Group("/profile/academic/teams")
	recruitmentRoutes.GET("/open", handler.ListOpen)
	recruitmentRoutes.GET("/recruitment", handler.Get)
	recruitmentRoutes.PUT("/recruitment", handler.Save)
	recruitmentRoutes.POST("/requests", handler.Apply)
	recruitmentRoutes.POST("/requests/cancel", handler.Cancel)
	recruitmentRoutes.POST("/requests/decision", handler.Decide)
}

func (s *Server) initTaskRoutes(handler *taskHandler.Handler) {
	taskRoutes := authUserRouter.Group("/profile/academic/teams/tasks")
	taskRoutes.GET("", handler.List)
	taskRoutes.POST("", handler.Store)
	taskRoutes.PUT("", handler.Update)
	taskRoutes.POST("/delete", handler.Delete)
}

// initInternalRoutes registers service-to-service endpoints. They sit behind the API key
// only (no user session) and are not proxied by the gateway.
func (s *Server) initInternalRoutes(handler *erasureHandler.Handler) {
	internalRoutes := mainRouter.Group("/internal")
	internalRoutes.DELETE("/users/:id", handler.DeleteUser)
}
