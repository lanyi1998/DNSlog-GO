package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lanyi1998/DNSlog-GO/internal/service"
)

// GetDnsData 获取DNS数据
func GetDnsData(c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code: http.StatusOK,
		Msg:  SUCCESS,
		Data: service.GetDnsData(c.GetString("token")),
	})
	return
}

func GetDnsDataAndClean(c *gin.Context) {
	data := service.GetDnsDataAndClean(c.GetString("token"))
	c.JSON(http.StatusOK, Response{
		Code: http.StatusOK,
		Msg:  SUCCESS,
		Data: data,
	})
	return
}

func Clean(c *gin.Context) {
	service.Clean(c.GetString("token"))
	c.JSON(http.StatusOK, Response{
		Code: http.StatusOK,
		Msg:  SUCCESS,
	})
	return
}

type VerifyDnsReq struct {
	Query string `json:"query"`
}

func VerifyDns(c *gin.Context) {
	var req VerifyDnsReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusBadRequest,
			Msg:  "Invalid request body",
		})
		return
	}
	if v := service.VerifyDns(c.GetString("token"), req.Query); v != nil {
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

type BulkVerifyDnsReq struct {
	Subdomain []string `json:"subdomain"`
}

func BulkVerifyDns(c *gin.Context) {
	var req BulkVerifyDnsReq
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
		Data: service.BulkVerifyDns(c.GetString("token"), req.Subdomain),
	})
	return
}

type SetARecordReq struct {
	Domain string `json:"domain"`
	Ip     string `json:"ip"`
}

func SetARecord(c *gin.Context) {
	var req SetARecordReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusBadRequest,
			Msg:  "Invalid request body",
		})
		return
	}
	if err := service.SetARecord(c.GetString("token"), req.Domain, req.Ip); err != nil {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusInternalServerError,
			Msg:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code: http.StatusOK,
		Msg:  SUCCESS,
	})
	return
}

type SetTXTRecordReq struct {
	Domain string `json:"domain"`
	Txt    string `json:"txt"`
}

func SetTXTRecord(c *gin.Context) {
	var req SetTXTRecordReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusBadRequest,
			Msg:  "Invalid request body",
		})
		return
	}
	if err := service.SetTXTRecord(c.GetString("token"), req.Domain, req.Txt); err != nil {
		c.JSON(http.StatusOK, Response{
			Code: http.StatusBadRequest,
			Msg:  err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, Response{
		Code: http.StatusOK,
		Msg:  SUCCESS,
	})
	return
}
