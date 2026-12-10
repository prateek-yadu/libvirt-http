package services

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/prateek-yadu/libvirt-http/models"
	"github.com/prateek-yadu/libvirt-http/queues"
	"github.com/prateek-yadu/libvirt-http/types"
)

func ListDomains(c *gin.Context) {
	c.JSON(http.StatusOK, "list all domains")
}

func ChangeDomainState(c *gin.Context) {
	domain := c.Params.ByName("domain")

	// request body
	var requestBody models.ChangeDomainStateModel

	if err := c.ShouldBind(&requestBody); err != nil {
		// lib.Response(c, http.StatusBadRequest, "bad request", nil)
		// send bad req error
		return
	}

	// inject domain name in request body
	requestBody.Domain = domain

	// create operation id
	operationId := uuid.NewString()

	// send operation to queue
	switch requestBody.Action {
	case "start":
		queues.EnQueue(operationId, types.START_INSTANCE_OPERATION, requestBody)
	}

	// send response
	c.JSON(http.StatusOK, "Changing domain state")
}
