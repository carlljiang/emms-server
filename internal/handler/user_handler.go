package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/emms-org/emms-server/internal/service"
	"github.com/emms-org/emms-server/pkg/response"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// Register POST /api/user/register
func (h *UserHandler) Register(c *gin.Context) {
	var req service.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	resp, err := h.svc.Register(&req)
	if err != nil {
		switch err {
		case service.ErrUserExists:
			response.Conflict(c, "username already exists")
		default:
			response.ServerError(c, err.Error())
		}
		return
	}

	response.Created(c, resp)
}

// Login POST /api/user/login
func (h *UserHandler) Login(c *gin.Context) {
	var req service.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	resp, err := h.svc.Login(&req)
	if err != nil {
		switch err {
		case service.ErrUserNotFound:
			response.Error(c, http.StatusUnauthorized, "user not found")
		case service.ErrInvalidPassword:
			response.Error(c, http.StatusUnauthorized, "invalid password")
		default:
			response.ServerError(c, err.Error())
		}
		return
	}

	response.Success(c, resp)
}

// GetProfile GET /api/user/profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	resp, err := h.svc.GetProfile(userID)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, resp)
}

// UpdateProfile PUT /api/user/profile
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req service.UpdateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.svc.UpdateProfile(userID, &req); err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.SuccessWithMessage(c, "profile updated", nil)
}
