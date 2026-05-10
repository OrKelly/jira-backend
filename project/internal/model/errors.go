package model

import "errors"

var (
	ErrProjectNotFound        = errors.New("project not found")
	ErrProjectAlreadyArchived = errors.New("project already archived")
	ErrProjectNotArchived     = errors.New("project not archived")
)
