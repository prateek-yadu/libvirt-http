package services

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/prateek-yadu/libvirt-http/db"
	"github.com/prateek-yadu/libvirt-http/models"
	"github.com/prateek-yadu/libvirt-http/types"
	"net/http"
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

	// stores operation information
	var operation *models.InMemoryDB

	// send operation to queue
	switch requestBody.Action {
	case "start":
		db.Add(operationId, types.START_INSTANCE_OPERATION, requestBody)
		operation = db.Get(operationId)
	case "stop":
		db.Add(operationId, types.STOP_INSTANCE_OPERATION, requestBody)
		operation = db.Get(operationId)
	case "restart":
		db.Add(operationId, types.RESTART_INSTANCE_OPERATION, requestBody)
		operation = db.Get(operationId)
	}

	// send response
	c.JSON(http.StatusOK, gin.H{
		"operation_id":   operationId,
		"operation_type": operation.Type,
		"status":         operation.Status,
		"created_at":     operation.CreatedAt,
		"updated_at":     operation.UpdatedAt,
		"err":            operation.Err,
	})
}
