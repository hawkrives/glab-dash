// internal/gitlab/client.go

package gitlab

import (
    "context"
    "fmt"
    "net/url"
    "strings"
    "strconv"

    gl "gitlab.com/gitlab-org/api/client-go"
)

type Client struct {
    gl       *gl.Client
    instance string
    userID   int
    username string
}

type ClientConfig struct {
    Instance string
    Token    string
}

func NewClient(cfg ClientConfig) (*Client, error) {
    opts := []gl.ClientOptionFunc{
        gl.WithBaseURL(cfg.Instance),
    }

    client, err := gl.NewClient(cfg.Token, opts...)
    if err != nil {
        return nil, fmt.Errorf("failed to create GitLab client: %w", err)
    }

    // Verify connectivity and get current user
    user, _, err := client.Users.CurrentUser()
    if err != nil {
        return nil, fmt.Errorf("failed to authenticate with GitLab: %w", err)
    }

    return &Client{
        gl:       client,
        instance: cfg.Instance,
        userID:   int(user.ID),
        username: user.Username,
    }, nil
}

func (c *Client) CurrentUser() (int, string) {
    return c.userID, c.username
}

func (c *Client) Instance() string {
    return c.instance
}

// ResolveProjectID converts a project path to its numeric ID
// Handles both "group/project" strings and numeric IDs
func (c *Client) ResolveProjectID(ctx context.Context, project string) (int, error) {
    // If it's already a number, return it
    if id, err := strconv.Atoi(project); err == nil {
        return id, nil
    }

    // URL-encode the path
    encoded := url.PathEscape(project)

    proj, _, err := c.gl.Projects.GetProject(encoded, nil)
    if err != nil {
        return 0, fmt.Errorf("failed to resolve project %s: %w", project, err)
    }

    return int(proj.ID), nil
}

// ExpandProjectGlob expands a glob pattern to matching project paths
func (c *Client) ExpandProjectGlob(ctx context.Context, pattern string) ([]string, error) {
    if !strings.Contains(pattern, "*") {
        return []string{pattern}, nil
    }

    // Extract group from pattern (e.g., "mygroup/*" -> "mygroup")
    parts := strings.SplitN(pattern, "/", 2)
    if len(parts) != 2 {
        return nil, fmt.Errorf("invalid project pattern: %s", pattern)
    }

    group := parts[0]
    projectPattern := parts[1]

    // List all projects in the group
    opts := &gl.ListGroupProjectsOptions{
        ListOptions: gl.ListOptions{PerPage: 100},
        IncludeSubGroups: gl.Ptr(true),
    }

    var matches []string
    for {
        projects, resp, err := c.gl.Groups.ListGroupProjects(group, opts)
        if err != nil {
            return nil, fmt.Errorf("failed to list projects in group %s: %w", group, err)
        }

        for _, proj := range projects {
            // Extract project name from full path
            projName := proj.Path
            if matchGlob(projectPattern, projName) {
                matches = append(matches, proj.PathWithNamespace)
            }
        }

        if resp.NextPage == 0 {
            break
        }
        opts.Page = resp.NextPage
    }

    return matches, nil
}

// matchGlob performs simple glob matching (* only)
func matchGlob(pattern, name string) bool {
    if pattern == "*" {
        return true
    }

    if strings.HasPrefix(pattern, "*") {
        return strings.HasSuffix(name, pattern[1:])
    }

    if strings.HasSuffix(pattern, "*") {
        return strings.HasPrefix(name, pattern[:len(pattern)-1])
    }

    // Contains * in middle
    parts := strings.SplitN(pattern, "*", 2)
    return strings.HasPrefix(name, parts[0]) && strings.HasSuffix(name, parts[1])
}
