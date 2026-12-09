package handler

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kuohu233/alert-system/internal/auth"
	"github.com/kuohu233/alert-system/internal/model"
)

type AuthHandler struct {
	tm            *auth.TokenManager
	adminUser     string
	adminPassword string
}

func NewAuthHandler(tm *auth.TokenManager, user, password string) *AuthHandler {
	return &AuthHandler{tm: tm, adminUser: user, adminPassword: password}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "invalid JSON body"))
		return
	}

	userOK := subtle.ConstantTimeCompare([]byte(req.Username), []byte(h.adminUser)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(req.Password), []byte(h.adminPassword)) == 1
	if !userOK || !passOK {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse(401, "invalid credentials"))
		return
	}

	token, err := h.tm.Generate(req.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "failed to generate token"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"token": token}))
}
