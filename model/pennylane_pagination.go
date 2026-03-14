package model

type PennylaneResponder[T any] interface {
	GetItems() []T
	GetHasMore() bool
	GetNextCursor() string
}

type PennylaneResponse[T any] struct {
	Items      []T     `json:"items"`
	HasMore    *bool   `json:"has_more"`
	NextCursor *string `json:"next_cursor"`
}
