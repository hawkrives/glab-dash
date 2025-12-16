# glab-dash Design Document

This document outlines the high-level design and architecture for glab-dash, a terminal UI dashboard for GitLab.

-----

## 1. Project Overview

### 1.1 What is glab-dash?

glab-dash is a terminal-based dashboard for GitLab, inspired by [gh-dash](https://github.com/dlvhdr/gh-dash) for GitHub. It provides a rich, keyboard-driven interface for managing:

- Merge Requests
- Issues
- Pipelines
- Jobs
- Environments
- Releases

### 1.2 Key Design Decisions

|Decision         |Choice                                         |
|-----------------|-----------------------------------------------|
|Base approach    |Fork gh-dash, adapt for GitLab                 |
|GitLab API access|Direct API calls (no `glab` CLI dependency)    |
|Go GitLab client |Official: `gitlab.com/gitlab-org/api/client-go`|
|TUI framework    |Charm stack: bubbletea, lipgloss, glamour      |
|Auth methods     |Personal Access Token + OAuth 2.0              |
|Multi-instance   |Separate config files, `--config` flag         |
|Filter syntax    |Raw GitLab API parameters                      |

### 1.3 Target Users

- Developers who prefer terminal workflows
- Teams managing multiple GitLab projects
- CI/CD engineers monitoring pipelines
- Anyone who wants a unified view of their GitLab work

-----

## 2. Architecture

### 2.1 High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                           glab-dash                              │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐  │
│  │   CLI       │  │   Config    │  │   State Manager         │  │
│  │   (cobra)   │  │   Loader    │  │   (~/.local/state/)     │  │
│  └──────┬──────┘  └──────┬──────┘  └────────────┬────────────┘  │
│         │                │                      │                │
│         ▼                ▼                      ▼                │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                      TUI (bubbletea)                        ││
│  │  ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌─────────────┐ ││
│  │  │  Views    │ │  Sections │ │  Preview  │ │  Search     │ ││
│  │  │  Manager  │ │  List     │ │  Pane     │ │  Filter     │ ││
│  │  └───────────┘ └───────────┘ └───────────┘ └─────────────┘ ││
│  └─────────────────────────────────────────────────────────────┘│
│         │                                                        │
│         ▼                                                        │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                    GitLab Client Layer                      ││
│  │  ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌─────────────┐ ││
│  │  │  Auth     │ │  MRs      │ │  Pipelines│ │  Jobs       │ ││
│  │  │  Manager  │ │  Service  │ │  Service  │ │  Service    │ ││
│  │  └───────────┘ └───────────┘ └───────────┘ └─────────────┘ ││
│  │  ┌───────────┐ ┌───────────┐ ┌───────────┐                 ││
│  │  │  Issues   │ │  Envs     │ │  Releases │                 ││
│  │  │  Service  │ │  Service  │ │  Service  │                 ││
│  │  └───────────┘ └───────────┘ └───────────┘                 ││
│  └─────────────────────────────────────────────────────────────┘│
│         │                                                        │
│         ▼                                                        │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                    Secret Providers                         ││
│  │  ┌───────────┐ ┌───────────┐ ┌───────────┐                 ││
│  │  │  env://   │ │ keychain: │ │  aws-sm:  │                 ││
│  │  │           │ │  //       │ │  //       │                 ││
│  │  └───────────┘ └───────────┘ └───────────┘                 ││
│  └─────────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
                    ┌─────────────────┐
                    │   GitLab API    │
                    │   (REST v4)     │
                    └─────────────────┘
```

### 2.2 Data Flow

1. **Startup:**
- Parse CLI flags
- Load config file
- Initialize secret provider, fetch token
- Create GitLab client
- Expand project globs
- Load persisted state (last view)
- Initialize TUI
1. **Refresh Cycle:**
- For each section in current view:
  - Build API query from filters
  - Fetch data from GitLab
  - Update section model
  - Re-render TUI
1. **Action Execution:**
- User presses keybinding
- Look up action (built-in or custom)
- Execute action (API call or shell command)
- Refresh affected sections

### 2.3 Key Dependencies

|Dependency   |Purpose            |Import Path                          |
|-------------|-------------------|-------------------------------------|
|bubbletea    |TUI framework      |`github.com/charmbracelet/bubbletea` |
|lipgloss     |TUI styling        |`github.com/charmbracelet/lipgloss`  |
|glamour      |Markdown rendering |`github.com/charmbracelet/glamour`   |
|bubbles      |TUI components     |`github.com/charmbracelet/bubbles`   |
|cobra        |CLI framework      |`github.com/spf13/cobra`             |
|viper        |Config loading     |`github.com/spf13/viper`             |
|go-gitlab    |GitLab API client  |`gitlab.com/gitlab-org/api/client-go`|
|go-keychain  |macOS keychain     |`github.com/keybase/go-keychain`     |
|aws-sdk-go-v2|AWS Secrets Manager|`github.com/aws/aws-sdk-go-v2`       |
