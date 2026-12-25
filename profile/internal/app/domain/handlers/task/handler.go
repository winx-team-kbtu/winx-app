package task

import (
	"errors"
	"net/http"

	headercontract "winx-profile/internal/app/core/contracts/microservices/header-contract"
	"winx-profile/internal/app/core/helpers/errorhandler"
	"winx-profile/internal/app/core/helpers/response"
	"winx-profile/internal/app/core/validation"
	dto "winx-profile/internal/app/domain/core/dto/requests/task"
	resources "winx-profile/internal/app/domain/resources/task"
	service "winx-profile/internal/app/domain/services/task"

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
	case errors.Is(err, service.ErrTeamNotFound):
		return http.StatusNotFound, "Сначала вступите в команду по этому предмету."
	case errors.Is(err, service.ErrNotFound):
		return http.StatusNotFound, "Задача не найдена. Возможно, её уже удалили."
	case errors.Is(err, service.ErrTooManyTasks):
		return http.StatusConflict, "На доске уже 100 задач. Удалите ненужные."
	case errors.Is(err, service.ErrAssigneeNotMember):
		return http.StatusUnprocessableEntity, "Исполнитель должен состоять в команде."
	case errors.Is(err, service.ErrInvalidInput):
		return http.StatusUnprocessableEntity, "Введите название до 200 символов и корректную дату."
	default:
		return http.StatusInternalServerError, response.ServerError
	}
}

func fail(ctx *gin.Context, err error, msg string) {
	code, message := failureResponse(err)
	ctx.JSON(code, response.ErrorResponse(message))
	errorhandler.FailOnError(err, msg)
}

func (h *Handler) List(ctx *gin.Context) {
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

	result, err := h.service.List(ctx.Request.Context(), authUser.ID, payload.CourseID)
	if err != nil {
		fail(ctx, err, "task List service error")

		return
	}

	ctx.JSON(http.StatusOK, response.SuccessResponse(resources.NewCollection(result), response.OK))
}

func (h *Handler) Store(ctx *gin.Context) {
	authUser, err := headercontract.GetAuthUser(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.ErrorResponse(response.Unauthorized))
		errorhandler.FailOnError(err, "failed to get auth user")

		return
	}

	payload, ok := validation.BindAndValidate[dto.StoreDTO](h.binder, ctx)
	if !ok {
		return
	}

	result, err := h.service.Create(ctx.Request.Context(), authUser.ID, payload.CourseID, service.Input{
		Title: payload.Title, Status: payload.Status, AssigneeID: payload.AssigneeID, DueDate: payload.DueDate,
	})
	if err != nil {
		fail(ctx, err, "task Store service error")

		return
	}

	ctx.JSON(http.StatusCreated, response.SuccessResponse(resources.NewResource(result), response.Created))
}

func (h *Handler) Update(ctx *gin.Context) {
	authUser, err := headercontract.GetAuthUser(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.ErrorResponse(response.Unauthorized))
		errorhandler.FailOnError(err, "failed to get auth user")

		return
	}

	payload, ok := validation.BindAndValidate[dto.UpdateDTO](h.binder, ctx)
	if !ok {
		return
	}

	result, err := h.service.Update(ctx.Request.Context(), authUser.ID, payload.CourseID, payload.ID, service.Input{
		Title: payload.Title, Status: payload.Status, AssigneeID: payload.AssigneeID, DueDate: payload.DueDate,
	})
	if err != nil {
		fail(ctx, err, "task Update service error")

		return
	}

	ctx.JSON(http.StatusOK, response.SuccessResponse(resources.NewResource(result), response.Updated))
}

func (h *Handler) Delete(ctx *gin.Context) {
	authUser, err := headercontract.GetAuthUser(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.ErrorResponse(response.Unauthorized))
		errorhandler.FailOnError(err, "failed to get auth user")

		return
	}

	payload, ok := validation.BindAndValidate[dto.DeleteDTO](h.binder, ctx)
	if !ok {
		return
	}

	if err := h.service.Delete(ctx.Request.Context(), authUser.ID, payload.CourseID, payload.ID); err != nil {
		fail(ctx, err, "task Delete service error")

		return
	}

	ctx.JSON(http.StatusOK, response.SuccessResponse(nil, response.Updated))
}
