package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lanyi1998/DNSlog-GO/internal/service"
)

type VerifyHttpReq struct {
	Query string `json:"query"`
}

func VerifyHttp(c *gin.Context) {
	var req VerifyHttpReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusBadRequest,
			Msg:  "Invalid request body",
		})
		return
	}
	if v := service.VerifyHttp(c.GetString("token"), req.Query); v != nil {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusOK,
			Msg:  SUCCESS,
			Data: map[string]interface{}{
				"subdomain": v.Subdomain,
				"ipaddress": v.Ipaddress,
				"time":      v.Time,
				"type":      v.Type,
			},
		})
		return
	}
	c.JSON(http.StatusOK, Response{
		Code: http.StatusOK,
		Msg:  "Not Found",
	})
}

type BulkVerifyHttpReq struct {
	Query []string `json:"query"`
}

func BulkVerifyHttp(c *gin.Context) {
	var req BulkVerifyHttpReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusBadRequest,
			Msg:  "Invalid request body",
		})
		return
	}
	c.JSON(http.StatusOK, Response{
		Code: http.StatusOK,
		Msg:  SUCCESS,
		Data: service.BulkVerifyHttp(c.GetString("token"), req.Query),
	})
}
