package recruitment

import (
	"errors"
	"net/http"

	headercontract "winx-profile/internal/app/core/contracts/microservices/header-contract"
	"winx-profile/internal/app/core/helpers/errorhandler"
	"winx-profile/internal/app/core/helpers/response"
	"winx-profile/internal/app/core/validation"
	dto "winx-profile/internal/app/domain/core/dto/requests/recruitment"
	resources "winx-profile/internal/app/domain/resources/recruitment"
	service "winx-profile/internal/app/domain/services/recruitment"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service service.Service
	binder  *validation.Binder
}

func NewHandler(service service.Service, binder *validation.Binder) *Handler {
	return &Handler{service: service, binder: binder}
}

func failureResponse(err error) (int, string) {
	switch {
	case errors.Is(err, service.ErrCourseNotSelected):
		return http.StatusForbidden, "Выберите предмет этой команды в профиле."
	case errors.Is(err, service.ErrNotCreator):
		return http.StatusForbidden, "Управлять набором может только создатель команды."
	case errors.Is(err, service.ErrTeamNotFound):
		return http.StatusNotFound, "Команда не найдена."
	case errors.Is(err, service.ErrRequestNotFound):
		return http.StatusNotFound, "Заявка больше недоступна."
	case errors.Is(err, service.ErrAlreadyInTeam):
		return http.StatusConflict, "Вы уже состоите в команде по этому предмету."
	case errors.Is(err, service.ErrApplicantTaken):
		return http.StatusConflict, "Студент уже вступил в другую команду."
	case errors.Is(err, service.ErrTeamFull):
		return http.StatusConflict, "В команде уже 5 участников."
	case errors.Is(err, service.ErrTeamClosed):
		return http.StatusConflict, "Команда больше не набирает участников."
	case errors.Is(err, service.ErrRequestDeclined):
		return http.StatusConflict, "Команда уже отклонила вашу заявку."
	case errors.Is(err, service.ErrInvalidInput):
		return http.StatusUnprocessableEntity, "Проверьте данные: описание до 500 символов, сообщение до 300, не больше 5 ролей."
	default:
		return http.StatusInternalServerError, response.ServerError
	}
}

func fail(ctx *gin.Context, err error, msg string) {
	code, message := failureResponse(err)
	ctx.JSON(code, response.ErrorResponse(message))
	errorhandler.FailOnError(err, msg)
}

func (h *Handler) ListOpen(ctx *gin.Context) {
	authUser, err := headercontract.GetAuthUser(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.ErrorResponse(response.Unauthorized))
		errorhandler.FailOnError(err, "failed to get auth user")

		return
	}

	payload, ok := validation.BindAndValidate[dto.ListDTO](h.binder, ctx)
	if !ok {
		return
	}

	result, err := h.service.ListOpen(ctx.Request.Context(), authUser.ID, payload.CourseID, payload.Limit, payload.Offset)
	if err != nil {
		fail(ctx, err, "recruitment ListOpen service error")

		return
	}

	ctx.JSON(http.StatusOK, response.SuccessResponse(resources.NewOpenTeamCollection(result), response.OK))
}

func (h *Handler) Get(ctx *gin.Context) {
	authUser, err := headercontract.GetAuthUser(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.ErrorResponse(response.Unauthorized))
		errorhandler.FailOnError(err, "failed to get auth user")

		return
	}

	payload, ok := validation.BindAndValidate[dto.CourseDTO](h.binder, ctx)
	if !ok {
		return
	}

	result, err := h.service.Get(ctx.Request.Context(), authUser.ID, payload.CourseID)
	if err != nil {
		fail(ctx, err, "recruitment Get service error")

		return
	}

	ctx.JSON(http.StatusOK, response.SuccessResponse(resources.NewResource(result), response.OK))
}

func (h *Handler) Save(ctx *gin.Context) {
	authUser, err := headercontract.GetAuthUser(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.ErrorResponse(response.Unauthorized))
		errorhandler.FailOnError(err, "failed to get auth user")

		return
	}

	payload, ok := validation.BindAndValidate[dto.SaveDTO](h.binder, ctx)
	if !ok {
		return
	}

	result, err := h.service.Save(ctx.Request.Context(), authUser.ID, payload.CourseID, service.SaveInput{
		Description: payload.Description, LookingFor: payload.LookingFor, IsOpen: payload.IsOpen,
	})
	if err != nil {
		fail(ctx, err, "recruitment Save service error")

		return
	}

	ctx.JSON(http.StatusOK, response.SuccessResponse(resources.NewResource(result), response.Updated))
}

func (h *Handler) Apply(ctx *gin.Context) {
	authUser, err := headercontract.GetAuthUser(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.ErrorResponse(response.Unauthorized))
		errorhandler.FailOnError(err, "failed to get auth user")

		return
	}

	payload, ok := validation.BindAndValidate[dto.ApplyDTO](h.binder, ctx)
	if !ok {
		return
	}

	if err := h.service.Apply(ctx.Request.Context(), authUser.ID, payload.TeamID, payload.Message); err != nil {
		fail(ctx, err, "recruitment Apply service error")

		return
	}

	ctx.JSON(http.StatusCreated, response.SuccessResponse(nil, response.Created))
}

func (h *Handler) Cancel(ctx *gin.Context) {
	authUser, err := headercontract.GetAuthUser(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.ErrorResponse(response.Unauthorized))
		errorhandler.FailOnError(err, "failed to get auth user")

		return
	}

	payload, ok := validation.BindAndValidate[dto.CancelDTO](h.binder, ctx)
	if !ok {
		return
	}

	if err := h.service.Cancel(ctx.Request.Context(), authUser.ID, payload.TeamID); err != nil {
		fail(ctx, err, "recruitment Cancel service error")

		return
	}

	ctx.JSON(http.StatusOK, response.SuccessResponse(nil, response.Updated))
}

func (h *Handler) Decide(ctx *gin.Context) {
	authUser, err := headercontract.GetAuthUser(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.ErrorResponse(response.Unauthorized))
		errorhandler.FailOnError(err, "failed to get auth user")

		return
	}

	payload, ok := validation.BindAndValidate[dto.DecisionDTO](h.binder, ctx)
	if !ok {
		return
	}

	if err := h.service.Decide(ctx.Request.Context(), authUser.ID, payload.RequestID, payload.Decision); err != nil {
		fail(ctx, err, "recruitment Decide service error")

		return
	}

	ctx.JSON(http.StatusOK, response.SuccessResponse(nil, response.Updated))
}
