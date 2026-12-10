package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/prateek-yadu/libvirt-http/services"
)

func domainRequtes(rg *gin.RouterGroup) {
	domains := rg.Group("/domains")

	domains.GET("/", services.ListDomains)

	domains.PUT("/:domain/state", services.ChangeDomainState)

}
