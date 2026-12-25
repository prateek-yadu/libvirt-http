package models

type ChangeDomainStateModel struct {
	Action string `json:"action" binding:"required"`
	Force  *bool  `json:"force" binding:"required"`
	Domain string
}
