package setting

import "encoding/json"

const (
	DEFAULT_TOPICS_PER_PAGE          int = 10
	DEFAULT_POSTS_PER_PAGE           int = 10
	DEFAULT_ADMIN_LOG_RETENTION_DAYS int = 30
)

type System struct {
	Name                  string `json:"name"`
	BaseURL               string `json:"base_url"`
	TopicsPerPage         int    `json:"topics_per_page"`
	PostsPerPage          int    `json:"posts_per_page"`
	AdminLogRetentionDays int    `json:"admin_log_retention_days"`
	RevisionRetentionDays int    `json:"revision_retention_days"`
	AllowAPIGuests        bool   `json:"allow_api_guests"`
}

func NewSystem() System {
	return System{
		Name:           "Hyperuplink",
		BaseURL:        "http://localhost:3000",
		AllowAPIGuests: true,
	}
}

func (sys *System) UnmarshalJSON(data []byte) error {
	type system System

	stored := system(NewSystem())
	if err := json.Unmarshal(data, &stored); err != nil {
		return err
	}

	*sys = System(stored)

	return nil
}

func (sys *System) GetTopicsPerPage() (pp int) {
	if sys.TopicsPerPage == 0 {
		sys.TopicsPerPage = DEFAULT_TOPICS_PER_PAGE
	}

	return sys.TopicsPerPage
}

func (sys *System) GetPostsPerPage() (pp int) {
	if sys.PostsPerPage == 0 {
		sys.PostsPerPage = DEFAULT_POSTS_PER_PAGE
	}

	return sys.PostsPerPage
}

func (sys *System) GetAdminLogRetentionDays() (days int) {
	if sys.AdminLogRetentionDays == 0 {
		sys.AdminLogRetentionDays = DEFAULT_ADMIN_LOG_RETENTION_DAYS
	}

	return sys.AdminLogRetentionDays
}
