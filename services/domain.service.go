package services

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func ListDomains(c *gin.Context) {
	c.JSON(http.StatusOK, "list all domains")
}
