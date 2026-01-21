package controllers

import (
	"net/http"
	"user-service/common/response"
	"user-service/domain/dto"
	"user-service/services"

	"github.com/gin-gonic/gin"
)

type IUserController interface {
	Register(*gin.Context)
}

type UserController struct {
	service services.IServiceRegistry
}

// Register implements [IUserController].
func (u *UserController) Register(ctx  *gin.Context) {
	request := &dto.RegisterRequest{}
	err := ctx.ShouldBindJSON(request)
	if err != nil {
		response.HttpResponse(response.ParamHTTPResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})
		return
	}
}

func NewUserController(service services.IServiceRegistry) IUserController {
	return &UserController{service: service}
}
