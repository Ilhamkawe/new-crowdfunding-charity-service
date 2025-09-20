package entity

// CharityFilter represents the filter criteria for charity queries
type CharityFilter struct {
	Name     string `json:"name,omitempty" form:"name"`
	Category string `json:"category,omitempty" form:"category"`
	Status   string `json:"status,omitempty" form:"status"`
	SortBy   string `json:"sort_by,omitempty" form:"sort_by"`   // name, created_at, goal_amount, current_amount
	SortDir  string `json:"sort_dir,omitempty" form:"sort_dir"` // asc, desc
	Limit    int    `json:"limit,omitempty" form:"limit"`
	Offset   int    `json:"offset,omitempty" form:"offset"`
}

// CharityResponse represents the response structure for charity list
type CharityResponse struct {
	Data       []*Charity `json:"data"`
	Total      int64      `json:"total"`
	Page       int        `json:"page"`
	PerPage    int        `json:"per_page"`
	TotalPages int        `json:"total_pages"`
}

// GetDefaultFilter returns a default filter with sensible defaults
func GetDefaultCharityFilter() *CharityFilter {
	return &CharityFilter{
		SortBy:  "created_at",
		SortDir: "desc",
		Limit:   10,
		Offset:  0,
	}
}

// ValidateAndSetDefaults validates the filter and sets default values
func (f *CharityFilter) ValidateAndSetDefaults() {
	if f.Limit <= 0 {
		f.Limit = 10
	}
	if f.Limit > 100 {
		f.Limit = 100
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	if f.SortBy == "" {
		f.SortBy = "created_at"
	}
	if f.SortDir == "" {
		f.SortDir = "desc"
	}
	// Validate sort_by values
	validSortFields := map[string]bool{
		"name":           true,
		"created_at":     true,
		"goal_amount":    true,
		"current_amount": true,
		"status":         true,
		"category":       true,
	}
	if !validSortFields[f.SortBy] {
		f.SortBy = "created_at"
	}
	// Validate sort_dir values
	if f.SortDir != "asc" && f.SortDir != "desc" {
		f.SortDir = "desc"
	}
}
