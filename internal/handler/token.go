package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lanyi1998/DNSlog-GO/internal/service"
)

type VerifyTokenReq struct {
	Token string `json:"token"`
}

// VerifyToken 验证Token
func VerifyToken(c *gin.Context) {
	var req VerifyTokenReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusBadRequest,
			Msg:  "Invalid request body",
		})
		return
	}
	if req.Token == "" {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusBadRequest,
			Msg:  "Token cannot be empty",
		})
		return
	}
	if err := service.ValidateToken(req.Token); err != nil {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusUnauthorized,
			Msg:  "Invalid token",
		})
		return
	}
	c.JSON(http.StatusOK, Response{
		Code: http.StatusOK,
		Msg:  SUCCESS,
		Data: gin.H{
			"subdomain": service.Subdomain(req.Token),
			"token":     req.Token,
		},
	})
}
