package models

type SearchRequest struct {
	Query string `json:"query" binding:"required"`
	Limit int    `json:"limit"`
}

type SearchResult struct {
	Type string      `json:"type"` // e.g., "user", "project", "task"
	Data interface{} `json:"data"`
}
