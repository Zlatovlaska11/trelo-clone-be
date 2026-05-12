package models

type Column struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Color    string  `json:"color"`
	Position float64 `json:"position"`
}

type Task struct {
	ID          string  `json:"id"`
	Text        string  `json:"text"`
	ColumnID    string  `json:"columnId"`
	Description string  `json:"description"`
	Done        bool    `json:"done"`
	Position    float64 `json:"position"`
}
