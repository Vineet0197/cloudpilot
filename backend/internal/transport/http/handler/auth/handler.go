package auth

import (
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
	"github.com/Vineet0197/cloudpilot/internal/transport/http/dto"
	transporthandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	useCase inbound.AuthUseCase
}

func NewHandler(useCase inbound.AuthUseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Register(router gin.IRoutes) {
	router.POST("/api/v1/auth/register", h.RegisterUser)
	router.POST("/api/v1/auth/login", h.Login)
}

func (h *Handler) RegisterUser(c *gin.Context) {
	var req dto.RegisterUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	if validation.IsBlank(req.Name) || validation.IsBlank(req.Email) || validation.IsBlank(req.Password) {
		transporthandler.HandleBadRequest(c, "name, email and password are required")
		return
	}
	created, err := h.useCase.Register(c.Request.Context(), req.ToCommand())
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.Created(c, dto.NewAuthResponse(created))
}

func (h *Handler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	if validation.IsBlank(req.Email) || validation.IsBlank(req.Password) {
		transporthandler.HandleBadRequest(c, "email and password are required")
		return
	}
	user, err := h.useCase.Login(c.Request.Context(), req.ToCommand())
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewAuthResponse(user))
}
