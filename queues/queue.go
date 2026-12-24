package queues

import (
	"container/list"
	"github.com/prateek-yadu/libvirt-http/models"
	"github.com/prateek-yadu/libvirt-http/types"
)

var Queue = list.New()

func EnQueue(operationId string, operationType string, payload models.ChangeDomainStateModel) {
	Queue.PushBack(&models.Operation{Id: operationId, Status: types.OPERATION_STATUS_PENDING, Type: operationType, Payload: payload})
}

func DeQueue() {
	// if element in queue remove it
	if Queue.Front() != nil {
		Queue.Remove(Queue.Front())
	}
}

func GetQueueAddr() *list.List {
	return Queue
}
