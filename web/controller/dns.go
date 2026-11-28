package controller

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"x-ui/web/service"
)

func (a *XUIController) dns(c *gin.Context) { html(c, "dns.html", "本机 DNS", nil) }
func (a *XUIController) dnsStatus(c *gin.Context) {
	jsonObj(c, service.NewSystemDNSService().Status(), nil)
}
func (a *XUIController) dnsUpdate(c *gin.Context) {
	origin, err := url.Parse(c.GetHeader("Origin"))
	if err != nil || origin == nil || (origin.Scheme != "http" && origin.Scheme != "https") || !strings.EqualFold(origin.Host, c.Request.Host) || !isAjax(c) {
		jsonMsg(c, "保存 DNS", fmt.Errorf("请求来源无效"))
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	if err := c.Request.ParseForm(); err != nil {
		jsonMsg(c, "保存 DNS", err)
		return
	}
	jsonMsg(c, "保存 DNS", service.NewSystemDNSService().Save(c.PostForm("servers")))
}
