package models

type ResponseModel struct {
	Status      int    `json:"status"`
	Message     string `json:"message"`
	OperationId string `json:"operationId,omitempty"`
	Data        any    `json:"data,omitempty"`
}
