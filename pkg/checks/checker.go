package checks

import "time"

type Status string

const (
	StatusPass    Status = "PASS"
	StatusWarning Status = "WARNING"
	StatusFail    Status = "FAIL"
	StatusInfo    Status = "INFO"
)

type Category string

const (
	CategoryWebsite   Category = "website"
	CategoryAPI       Category = "api"
	CategoryTLS       Category = "tls"
	CategoryDNS       Category = "dns"
	CategoryNetwork   Category = "network"
	CategoryServer    Category = "server"
	CategoryDocker    Category = "docker"
	CategorySEO       Category = "seo"
	CategorySecurity  Category = "security"
	CategoryPorts     Category = "ports"
	CategoryBenchmark Category = "benchmark"
	CategoryUptime    Category = "uptime"
)

type Runtime struct {
	Timeout         time.Duration `json:"timeout"`
	Threads         int           `json:"threads"`
	Proxy           string        `json:"proxy,omitempty"`
	UserAgent       string        `json:"user_agent"`
	FollowRedirects bool          `json:"follow_redirects"`
	Verbose         bool          `json:"verbose"`
	Quiet           bool          `json:"quiet"`
}

type Finding struct {
	Name            string            `json:"name"`
	Status          Status            `json:"status"`
	Score           int               `json:"score"`
	Summary         string            `json:"summary"`
	Details         map[string]string `json:"details,omitempty"`
	Recommendations []string         `json:"recommendations,omitempty"`
	Duration        time.Duration     `json:"duration"`
}

type Result struct {
	Name            string        `json:"name"`
	Description     string        `json:"description"`
	Category        Category      `json:"category"`
	Status          Status        `json:"status"`
	Score           int           `json:"score"`
	Target          string        `json:"target"`
	Findings        []Finding     `json:"findings"`
	Recommendations []string      `json:"recommendations"`
	StartedAt       time.Time     `json:"started_at"`
	Duration        time.Duration `json:"duration"`
}

type Checker interface {
	Run() (Result, error)
	Name() string
	Description() string
	Category() Category
	Score() int
	Recommendations() []string
	JSON() ([]byte, error)
	Markdown() ([]byte, error)
	HTML() ([]byte, error)
}
