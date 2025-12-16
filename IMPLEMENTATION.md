# glab-dash Implementation Plan

This document outlines the detailed implementation phases for building glab-dash.

-----

## Implementation Phases

### Phase 1: Foundation (Weeks 1-2)

**Goal:** Basic project structure, config loading, GitLab API connectivity

#### Tasks:

1. **Project Setup**
- [ ] Initialize Go module
- [ ] Set up directory structure
- [ ] Add base dependencies to go.mod
- [ ] Create Makefile with build targets
- [ ] Set up golangci-lint configuration
1. **CLI Framework**
- [ ] Implement cobra root command
- [ ] Add `--config` flag
- [ ] Add `--version` flag
- [ ] Add `--debug` flag
1. **Config Loading**
- [ ] Implement config struct definitions
- [ ] Implement YAML loading with viper
- [ ] Implement config validation
- [ ] Handle config file discovery (XDG paths)
- [ ] Write unit tests for config loading
1. **Secret Providers**
- [ ] Define provider interface
- [ ] Implement `env://` provider
- [ ] Implement URI parsing
- [ ] Write unit tests
1. **GitLab Client**
- [ ] Create client wrapper
- [ ] Implement authentication
- [ ] Test basic API connectivity
- [ ] Implement project path resolution (string → ID)

**Deliverable:** CLI that loads config, authenticates with GitLab, and prints “Connected to GitLab as {username}”

-----

### Phase 2: Core TUI (Weeks 3-4)

**Goal:** Basic TUI with section list, no actions yet

#### Tasks:

1. **TUI Scaffolding**
- [ ] Set up bubbletea app structure
- [ ] Implement root model
- [ ] Create basic view rendering
- [ ] Implement quit handling (q, Ctrl+C)
1. **Section List Component**
- [ ] Create section model
- [ ] Implement list rendering with bubbles/list
- [ ] Add keyboard navigation (j/k, up/down)
- [ ] Implement section switching (h/l, Tab)
- [ ] Add section headers with counts
1. **Data Fetching**
- [ ] Implement MR fetching service
- [ ] Implement Issues fetching service
- [ ] Add loading states/spinners
- [ ] Handle API errors gracefully
- [ ] Implement concurrent fetching
1. **Project Glob Expansion**
- [ ] Implement glob pattern matching
- [ ] Fetch project list from GitLab
- [ ] Cache expanded project lists
- [ ] Implement `R` keybinding for refresh
1. **Basic Styling**
- [ ] Set up lipgloss styles
- [ ] Implement default theme
- [ ] Color-code by status (MR state, pipeline status)

**Deliverable:** TUI showing MRs and Issues in sections, navigable with keyboard

-----

### Phase 3: All Section Types (Weeks 5-6)

**Goal:** Complete data fetching for all six section types

#### Tasks:

1. **Pipelines Service**
- [ ] Implement pipeline fetching
- [ ] Add pipeline-specific columns (status, ref, duration)
- [ ] Implement status icons
1. **Jobs Service**
- [ ] Implement job fetching
- [ ] Add job-specific columns (name, stage, status, duration)
- [ ] Group by pipeline optionally
1. **Environments Service**
- [ ] Implement environment fetching
- [ ] Show deployment status
- [ ] Show environment URL
1. **Releases Service**
- [ ] Implement release fetching
- [ ] Show tag, release date
- [ ] Show asset count
1. **Section Type Rendering**
- [ ] Create type-specific renderers
- [ ] Implement column layouts per type
- [ ] Ensure consistent styling

**Deliverable:** All six section types fetching and displaying data

-----

### Phase 4: Views & Preview (Weeks 7-8)

**Goal:** View switching, preview pane, state persistence

#### Tasks:

1. **View Management**
- [ ] Implement view model
- [ ] Add view switching (number keys, brackets)
- [ ] Show view indicator in header
- [ ] Filter sections by current view
1. **Preview Pane**
- [ ] Create preview component
- [ ] Implement right/bottom/floating positions
- [ ] Add toggle keybinding (p or Tab)
- [ ] Render markdown with glamour
1. **Preview Content**
- [ ] MR preview: description, labels, assignees, reviewers, pipeline
- [ ] Issue preview: description, labels, assignees
- [ ] Pipeline preview: stages, jobs summary, duration
- [ ] Job preview: log tail, runner info
- [ ] Environment preview: last deployment, URL
- [ ] Release preview: notes, assets list
1. **State Persistence**
- [ ] Implement XDG state directory handling
- [ ] Save last-used view on exit
- [ ] Restore view on startup

**Deliverable:** Full view system with preview pane

-----

### Phase 5: Actions (Weeks 9-10)

**Goal:** Built-in and custom actions

#### Tasks:

1. **Action Framework**
- [ ] Define action interface
- [ ] Implement action executor
- [ ] Handle action results (success, error, refresh needed)
1. **Built-in MR Actions**
- [ ] `o` - open in browser
- [ ] `y` - copy URL
- [ ] `d` - view diff (with pager)
- [ ] `c` - checkout locally
- [ ] `m` - merge
- [ ] `v` - approve
- [ ] `x` - close
- [ ] `r` - rebase
- [ ] `a` - assign to self
- [ ] `C` - add comment
- [ ] `p` - view pipeline
- [ ] `l` - manage labels
1. **Built-in Pipeline Actions**
- [ ] `o` - open in browser
- [ ] `y` - copy URL
- [ ] `r` - retry
- [ ] `c` - cancel
- [ ] `j` - view jobs
- [ ] `d` - download artifacts
- [ ] `l` - view logs
- [ ] `t` - trigger manual jobs
1. **Built-in Job Actions**
- [ ] `o` - open in browser
- [ ] `y` - copy URL
- [ ] `r` - retry
- [ ] `c` - cancel
- [ ] `l` - view log (stream to pager)
- [ ] `d` - download artifacts
- [ ] `t` - trigger (manual jobs)
- [ ] `p` - jump to pipeline
- [ ] `s` - SSH into runner
1. **Built-in Issue Actions**
- [ ] `o` - open in browser
- [ ] `y` - copy URL
- [ ] `a` - assign to self
- [ ] `x` - close
- [ ] `X` - reopen
- [ ] `C` - add comment
- [ ] `l` - manage labels
- [ ] `m` - set milestone
- [ ] `e` - edit (open editor)
- [ ] `n` - create new
1. **Built-in Environment Actions**
- [ ] `o` - open in browser
- [ ] `y` - copy URL
- [ ] `s` - stop
- [ ] `d` - view deployments
- [ ] `r` - rollback
- [ ] `l` - view logs
- [ ] `p` - view pipeline
1. **Built-in Release Actions**
- [ ] `o` - open in browser
- [ ] `y` - copy URL
- [ ] `d` - download assets
- [ ] `e` - edit notes
- [ ] `n` - create new
- [ ] `D` - delete (with confirm)
- [ ] `l` - view tag/commit
1. **Custom Commands**
- [ ] Implement template parsing
- [ ] Implement template variables
- [ ] Execute shell commands
- [ ] Handle command output
1. **Repo Path Resolution**
- [ ] Implement glob matching for repo paths
- [ ] Implement fallback command execution
- [ ] Cache resolved paths

**Deliverable:** All actions working

-----

### Phase 6: Polish (Weeks 11-12)

**Goal:** Search, auto-refresh, notifications, theming

#### Tasks:

1. **In-Section Search**
- [ ] Implement search overlay
- [ ] Add `/` keybinding
- [ ] Filter list in real-time
- [ ] Highlight matches
- [ ] Escape to cancel
1. **Auto-Refresh**
- [ ] Implement refresh timer
- [ ] Show last refresh time
- [ ] Handle refresh during user interaction
- [ ] Manual refresh with `r`
1. **Notifications**
- [ ] Implement notifier interface
- [ ] Implement macOS notifications (osascript)
- [ ] Implement Linux notifications (notify-send)
- [ ] Implement Windows notifications (PowerShell)
- [ ] Implement terminal bell fallback
- [ ] Check terminal focus state
- [ ] Track state changes between refreshes
1. **Theme System**
- [ ] Load theme from config
- [ ] Apply colors throughout UI
- [ ] Test with various terminal themes
1. **Additional Secret Providers**
- [ ] Implement `keychain://` (macOS)
- [ ] Implement `aws-sm://`
1. **Help Screen**
- [ ] Create help overlay
- [ ] Show context-sensitive keybindings
- [ ] Toggle with `?`
1. **Error Handling & UX**
- [ ] Improve error messages
- [ ] Add confirmation dialogs for destructive actions
- [ ] Handle network errors gracefully
- [ ] Add retry logic

**Deliverable:** Fully polished application

-----

### Phase 7: Release (Week 13)

**Goal:** Documentation, packaging, release

#### Tasks:

1. **Documentation**
- [ ] Write README.md
- [ ] Write configuration.md
- [ ] Write keybindings.md
- [ ] Create example configs
- [ ] Add screenshots/GIFs
1. **Build & Release**
- [ ] Configure goreleaser
- [ ] Set up GitHub Actions for CI
- [ ] Create release workflow
- [ ] Build for Linux, macOS, Windows
- [ ] Create Homebrew formula
- [ ] Create AUR package
1. **Testing**
- [ ] Integration tests
- [ ] Manual testing on all platforms
- [ ] Performance testing with large datasets

**Deliverable:** v0.1.0 release
