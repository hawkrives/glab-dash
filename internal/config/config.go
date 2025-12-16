// internal/config/config.go

package config

type Config struct {
    Instance     string              `yaml:"instance" validate:"required,url"`
    Auth         AuthConfig          `yaml:"auth" validate:"required"`
    Sections     []SectionConfig     `yaml:"sections" validate:"required,min=1,dive"`
    Views        []ViewConfig        `yaml:"views" validate:"required,min=1,dive"`
    Defaults     DefaultsConfig      `yaml:"defaults"`
    RepoPaths    RepoPathsConfig     `yaml:"repoPaths"`
    Keybindings  KeybindingsConfig   `yaml:"keybindings"`
    Notifications NotificationsConfig `yaml:"notifications"`
    Theme        *ThemeConfig        `yaml:"theme,omitempty"`
}

type AuthConfig struct {
    Type   string `yaml:"type" validate:"required,oneof=personal_access_token oauth2"`
    Secret string `yaml:"secret" validate:"required"` // URI format: env://, keychain://, aws-sm://
}

type SectionConfig struct {
    Title    string                 `yaml:"title" validate:"required"`
    Type     SectionType            `yaml:"type" validate:"required,oneof=merge_requests issues pipelines jobs environments releases"`
    Projects []string               `yaml:"projects" validate:"required,min=1"`
    Filters  map[string]interface{} `yaml:"filters"` // Passed directly to GitLab API
}

type SectionType string

const (
    SectionTypeMergeRequests SectionType = "merge_requests"
    SectionTypeIssues        SectionType = "issues"
    SectionTypePipelines     SectionType = "pipelines"
    SectionTypeJobs          SectionType = "jobs"
    SectionTypeEnvironments  SectionType = "environments"
    SectionTypeReleases      SectionType = "releases"
)

type ViewConfig struct {
    Name     string   `yaml:"name" validate:"required"`
    Sections []string `yaml:"sections" validate:"required,min=1"`
}

type DefaultsConfig struct {
    RefreshIntervalSeconds int           `yaml:"refreshIntervalSeconds" default:"60"`
    Preview                PreviewConfig `yaml:"preview"`
    Limit                  int           `yaml:"limit" default:"20"`
}

type PreviewConfig struct {
    Position string `yaml:"position" default:"right" validate:"oneof=right bottom floating"`
    Width    int    `yaml:"width" default:"50"`
}

type RepoPathsConfig struct {
    Mappings    map[string]string `yaml:",inline"`
    FallbackCmd string            `yaml:"fallback_cmd"`
}

type KeybindingsConfig struct {
    Universal      []KeybindingConfig `yaml:"universal"`
    MergeRequests  []KeybindingConfig `yaml:"merge_requests"`
    Issues         []KeybindingConfig `yaml:"issues"`
    Pipelines      []KeybindingConfig `yaml:"pipelines"`
    Jobs           []KeybindingConfig `yaml:"jobs"`
    Environments   []KeybindingConfig `yaml:"environments"`
    Releases       []KeybindingConfig `yaml:"releases"`
}

type KeybindingConfig struct {
    Key     string `yaml:"key" validate:"required"`
    Name    string `yaml:"name"`
    Command string `yaml:"command"` // For custom commands
    Builtin string `yaml:"builtin"` // To override built-in action
}

type NotificationsConfig struct {
    Enabled bool                   `yaml:"enabled"`
    On      NotificationEventsConfig `yaml:"on"`
}

type NotificationEventsConfig struct {
    PipelineFailed bool `yaml:"pipeline_failed"`
    MRApproved     bool `yaml:"mr_approved"`
    MRMerged       bool `yaml:"mr_merged"`
    MRComments     bool `yaml:"mr_comments"`
}

type ThemeConfig struct {
    Colors ColorThemeConfig `yaml:"colors"`
}

type ColorThemeConfig struct {
    Text       TextColorConfig       `yaml:"text"`
    Background BackgroundColorConfig `yaml:"background"`
    Border     BorderColorConfig     `yaml:"border"`
    Status     StatusColorConfig     `yaml:"status"`
}

type TextColorConfig struct {
    Primary   string `yaml:"primary"`
    Secondary string `yaml:"secondary"`
    Inverted  string `yaml:"inverted"`
    Faint     string `yaml:"faint"`
}

type BackgroundColorConfig struct {
    Selected string `yaml:"selected"`
}

type BorderColorConfig struct {
    Primary   string `yaml:"primary"`
    Secondary string `yaml:"secondary"`
    Faint     string `yaml:"faint"`
}

type StatusColorConfig struct {
    Success string `yaml:"success"`
    Failed  string `yaml:"failed"`
    Running string `yaml:"running"`
    Pending string `yaml:"pending"`
    Warning string `yaml:"warning"`
}
