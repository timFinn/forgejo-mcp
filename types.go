package main

// User represents a Forgejo user
type User struct {
	ID            int64  `json:"id"`
	Login         string `json:"login"`
	FullName      string `json:"full_name"`
	Email         string `json:"email"`
	AvatarURL     string `json:"avatar_url"`
	HTMLURL       string `json:"html_url"`
	Created       string `json:"created"`
	IsAdmin       bool   `json:"is_admin"`
	Language      string `json:"language"`
	LastLogin     string `json:"last_login"`
	Restricted    bool   `json:"restricted"`
	Active        bool   `json:"active"`
	ProhibitLogin bool   `json:"prohibit_login"`
}

// Permissions represents repository permissions
type Permissions struct {
	Admin bool `json:"admin"`
	Push  bool `json:"push"`
	Pull  bool `json:"pull"`
}

// Repository represents a Forgejo repository
type Repository struct {
	ID                        int64        `json:"id"`
	Owner                     *User        `json:"owner"`
	Name                      string       `json:"name"`
	FullName                  string       `json:"full_name"`
	Description               string       `json:"description"`
	Empty                     bool         `json:"empty"`
	Private                   bool         `json:"private"`
	Fork                      bool         `json:"fork"`
	Template                  bool         `json:"template"`
	Parent                    *Repository  `json:"parent,omitempty"`
	Mirror                    bool         `json:"mirror"`
	Size                      int64        `json:"size"`
	Language                  string       `json:"language"`
	LanguagesURL              string       `json:"languages_url"`
	HTMLURL                   string       `json:"html_url"`
	SSHURL                    string       `json:"ssh_url"`
	CloneURL                  string       `json:"clone_url"`
	OriginalURL               string       `json:"original_url"`
	Website                   string       `json:"website"`
	StarsCount                int          `json:"stars_count"`
	ForksCount                int          `json:"forks_count"`
	WatchersCount             int          `json:"watchers_count"`
	OpenIssuesCount           int          `json:"open_issues_count"`
	OpenPRCounter             int          `json:"open_pr_counter"`
	ReleaseCounter            int          `json:"release_counter"`
	DefaultBranch             string       `json:"default_branch"`
	Archived                  bool         `json:"archived"`
	CreatedAt                 string       `json:"created_at"`
	UpdatedAt                 string       `json:"updated_at"`
	Permissions               *Permissions `json:"permissions,omitempty"`
	HasIssues                 bool         `json:"has_issues"`
	HasWiki                   bool         `json:"has_wiki"`
	HasPullRequests           bool         `json:"has_pull_requests"`
	HasProjects               bool         `json:"has_projects"`
	IgnoreWhitespaceConflicts bool         `json:"ignore_whitespace_conflicts"`
	AllowMergeCommits         bool         `json:"allow_merge_commits"`
	AllowRebase               bool         `json:"allow_rebase"`
	AllowRebaseExplicit       bool         `json:"allow_rebase_explicit"`
	AllowSquashMerge          bool         `json:"allow_squash_merge"`
	DefaultMergeStyle         string       `json:"default_merge_style"`
	AvatarURL                 string       `json:"avatar_url"`
	Internal                  bool         `json:"internal"`
	MirrorInterval            string       `json:"mirror_interval"`
}

// Label represents an issue/PR label
type Label struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description"`
	URL         string `json:"url"`
}

// Milestone represents an issue/PR milestone
type Milestone struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	State        string  `json:"state"`
	OpenIssues   int     `json:"open_issues"`
	ClosedIssues int     `json:"closed_issues"`
	Created      string  `json:"created"`
	Updated      string  `json:"updated"`
	ClosedAt     *string `json:"closed_at"`
	DueOn        *string `json:"due_on"`
}

// IssuePullRequest represents PR info embedded in an issue
type IssuePullRequest struct {
	Merged   bool    `json:"merged"`
	MergedAt *string `json:"merged_at"`
}

// IssueRepository represents repository info embedded in an issue
type IssueRepository struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Owner    string `json:"owner"`
	FullName string `json:"full_name"`
}

// Issue represents a Forgejo issue
type Issue struct {
	ID               int64             `json:"id"`
	URL              string            `json:"url"`
	HTMLURL          string            `json:"html_url"`
	Number           int64             `json:"number"`
	User             *User             `json:"user"`
	OriginalAuthor   string            `json:"original_author"`
	OriginalAuthorID int64             `json:"original_author_id"`
	Title            string            `json:"title"`
	Body             string            `json:"body"`
	Ref              string            `json:"ref"`
	Labels           []*Label          `json:"labels"`
	Milestone        *Milestone        `json:"milestone"`
	Assignee         *User             `json:"assignee"`
	Assignees        []*User           `json:"assignees"`
	State            string            `json:"state"`
	IsLocked         bool              `json:"is_locked"`
	Comments         int               `json:"comments"`
	CreatedAt        string            `json:"created_at"`
	UpdatedAt        string            `json:"updated_at"`
	ClosedAt         *string           `json:"closed_at"`
	DueDate          *string           `json:"due_date"`
	PullRequest      *IssuePullRequest `json:"pull_request"`
	Repository       *IssueRepository  `json:"repository,omitempty"`
}

// Comment represents a comment on an issue or PR
type Comment struct {
	ID               int64  `json:"id"`
	HTMLURL          string `json:"html_url"`
	PullRequestURL   string `json:"pull_request_url"`
	IssueURL         string `json:"issue_url"`
	User             *User  `json:"user"`
	OriginalAuthor   string `json:"original_author"`
	OriginalAuthorID int64  `json:"original_author_id"`
	Body             string `json:"body"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

// PRRef represents a branch reference in a pull request
type PRRef struct {
	Label  string      `json:"label"`
	Ref    string      `json:"ref"`
	Sha    string      `json:"sha"`
	RepoID int64       `json:"repo_id"`
	Repo   *Repository `json:"repo"`
}

// PullRequest represents a Forgejo pull request
type PullRequest struct {
	ID             int64      `json:"id"`
	URL            string     `json:"url"`
	Number         int64      `json:"number"`
	User           *User      `json:"user"`
	Title          string     `json:"title"`
	Body           string     `json:"body"`
	Labels         []*Label   `json:"labels"`
	Milestone      *Milestone `json:"milestone"`
	Assignee       *User      `json:"assignee"`
	Assignees      []*User    `json:"assignees"`
	State          string     `json:"state"`
	IsLocked       bool       `json:"is_locked"`
	Comments       int        `json:"comments"`
	HTMLURL        string     `json:"html_url"`
	DiffURL        string     `json:"diff_url"`
	PatchURL       string     `json:"patch_url"`
	Mergeable      bool       `json:"mergeable"`
	Merged         bool       `json:"merged"`
	MergedAt       *string    `json:"merged_at"`
	MergeCommitSha *string    `json:"merge_commit_sha"`
	MergedBy       *User      `json:"merged_by"`
	Base           *PRRef     `json:"base"`
	Head           *PRRef     `json:"head"`
	MergeBase      string     `json:"merge_base"`
	DueDate        *string    `json:"due_date"`
	CreatedAt      string     `json:"created_at"`
	UpdatedAt      string     `json:"updated_at"`
	ClosedAt       *string    `json:"closed_at"`
}

// CommitUser represents author/committer info
type CommitUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Date  string `json:"date"`
}

// BranchCommit represents a commit in a branch
type BranchCommit struct {
	ID        string      `json:"id"`
	Message   string      `json:"message"`
	URL       string      `json:"url"`
	Author    *CommitUser `json:"author"`
	Committer *CommitUser `json:"committer"`
	Timestamp string      `json:"timestamp"`
}

// Branch represents a repository branch
type Branch struct {
	Name                          string        `json:"name"`
	Commit                        *BranchCommit `json:"commit"`
	Protected                     bool          `json:"protected"`
	RequiredApprovals             int           `json:"required_approvals"`
	EnableStatusCheck             bool          `json:"enable_status_check"`
	StatusCheckContexts           []string      `json:"status_check_contexts"`
	UserCanPush                   bool          `json:"user_can_push"`
	UserCanMerge                  bool          `json:"user_can_merge"`
	EffectiveBranchProtectionName string        `json:"effective_branch_protection_name"`
}

// FileLinks represents links in file content response
type FileLinks struct {
	Self string `json:"self"`
	Git  string `json:"git"`
	HTML string `json:"html"`
}

// FileContent represents file or directory content
type FileContent struct {
	Name            string     `json:"name"`
	Path            string     `json:"path"`
	Sha             string     `json:"sha"`
	Type            string     `json:"type"`
	Size            int64      `json:"size"`
	Encoding        string     `json:"encoding,omitempty"`
	Content         string     `json:"content,omitempty"`
	Target          string     `json:"target,omitempty"`
	URL             string     `json:"url"`
	HTMLURL         string     `json:"html_url"`
	GitURL          string     `json:"git_url"`
	DownloadURL     *string    `json:"download_url"`
	SubmoduleGitURL string     `json:"submodule_git_url,omitempty"`
	Links           *FileLinks `json:"_links"`
}

// CommitTree represents a tree in a commit
type CommitTree struct {
	Sha string `json:"sha"`
	URL string `json:"url"`
}

// CommitParent represents a parent commit
type CommitParent struct {
	Sha     string `json:"sha"`
	URL     string `json:"url"`
	HTMLURL string `json:"html_url"`
}

// CommitMeta represents commit metadata
type CommitMeta struct {
	Message   string      `json:"message"`
	URL       string      `json:"url"`
	Author    *CommitUser `json:"author"`
	Committer *CommitUser `json:"committer"`
	Tree      *CommitTree `json:"tree"`
}

// FileCommitResponse represents the response from file operations
type FileCommitResponse struct {
	Content *FileContent `json:"content"`
	Commit  struct {
		Sha       string         `json:"sha"`
		URL       string         `json:"url"`
		HTMLURL   string         `json:"html_url"`
		Author    *CommitUser    `json:"author"`
		Committer *CommitUser    `json:"committer"`
		Message   string         `json:"message"`
		Tree      *CommitTree    `json:"tree"`
		Parents   []*CommitParent `json:"parents"`
	} `json:"commit"`
}

// Organization represents a Forgejo organization
type Organization struct {
	ID                       int64  `json:"id"`
	Name                     string `json:"name"`
	FullName                 string `json:"full_name"`
	AvatarURL                string `json:"avatar_url"`
	Description              string `json:"description"`
	Website                  string `json:"website"`
	Location                 string `json:"location"`
	Visibility               string `json:"visibility"`
	RepoAdminChangeTeamAccess bool   `json:"repo_admin_change_team_access"`
	Username                 string `json:"username"`
}

// ReleaseAsset represents an asset attached to a release
type ReleaseAsset struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	DownloadCount      int64  `json:"download_count"`
	CreatedAt          string `json:"created_at"`
	UUID               string `json:"uuid"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// Release represents a repository release
type Release struct {
	ID              int64           `json:"id"`
	TagName         string          `json:"tag_name"`
	TargetCommitish string          `json:"target_commitish"`
	Name            string          `json:"name"`
	Body            string          `json:"body"`
	URL             string          `json:"url"`
	HTMLURL         string          `json:"html_url"`
	TarballURL      string          `json:"tarball_url"`
	ZipballURL      string          `json:"zipball_url"`
	Draft           bool            `json:"draft"`
	Prerelease      bool            `json:"prerelease"`
	CreatedAt       string          `json:"created_at"`
	PublishedAt     string          `json:"published_at"`
	Author          *User           `json:"author"`
	Assets          []*ReleaseAsset `json:"assets"`
}

// Commit represents a commit
type Commit struct {
	Sha       string          `json:"sha"`
	URL       string          `json:"url"`
	HTMLURL   string          `json:"html_url"`
	Commit    *CommitMeta     `json:"commit"`
	Author    *User           `json:"author"`
	Committer *User           `json:"committer"`
	Parents   []*CommitParent `json:"parents"`
}

// ChangedFile represents a file changed in a PR
type ChangedFile struct {
	Filename         string `json:"filename"`
	PreviousFilename string `json:"previous_filename,omitempty"`
	Status           string `json:"status"`
	Additions        int    `json:"additions"`
	Deletions        int    `json:"deletions"`
	Changes          int    `json:"changes"`
	HTMLURL          string `json:"html_url"`
	ContentsURL      string `json:"contents_url"`
	RawURL           string `json:"raw_url"`
}

// SearchResult represents a generic search result
type SearchResult[T any] struct {
	Ok   bool `json:"ok"`
	Data []T  `json:"data"`
}

// CodeSearchResult represents a code search result item
type CodeSearchResult struct {
	Name       string           `json:"name"`
	Path       string           `json:"path"`
	Sha        string           `json:"sha"`
	HTMLURL    string           `json:"html_url"`
	Repository *IssueRepository `json:"repository"`
}

// CreateIssueOption represents options for creating an issue
type CreateIssueOption struct {
	Title     string   `json:"title"`
	Body      string   `json:"body,omitempty"`
	Assignee  string   `json:"assignee,omitempty"`
	Assignees []string `json:"assignees,omitempty"`
	Deadline  string   `json:"deadline,omitempty"`
	Labels    []int64  `json:"labels,omitempty"`
	Milestone int64    `json:"milestone,omitempty"`
	Ref       string   `json:"ref,omitempty"`
}

// EditIssueOption represents options for editing an issue
type EditIssueOption struct {
	Title         string   `json:"title,omitempty"`
	Body          string   `json:"body,omitempty"`
	Assignee      string   `json:"assignee,omitempty"`
	Assignees     []string `json:"assignees,omitempty"`
	Deadline      string   `json:"deadline,omitempty"`
	Labels        []int64  `json:"labels,omitempty"`
	Milestone     int64    `json:"milestone,omitempty"`
	Ref           string   `json:"ref,omitempty"`
	State         string   `json:"state,omitempty"`
	UnsetDeadline bool     `json:"unset_deadline,omitempty"`
}

// CreatePullRequestOption represents options for creating a PR
type CreatePullRequestOption struct {
	Title     string   `json:"title"`
	Body      string   `json:"body,omitempty"`
	Head      string   `json:"head"`
	Base      string   `json:"base"`
	Assignee  string   `json:"assignee,omitempty"`
	Assignees []string `json:"assignees,omitempty"`
	Labels    []int64  `json:"labels,omitempty"`
	Milestone int64    `json:"milestone,omitempty"`
	Deadline  string   `json:"deadline,omitempty"`
}

// EditPullRequestOption represents options for editing a PR
type EditPullRequestOption struct {
	Title         string   `json:"title,omitempty"`
	Body          string   `json:"body,omitempty"`
	Assignee      string   `json:"assignee,omitempty"`
	Assignees     []string `json:"assignees,omitempty"`
	Labels        []int64  `json:"labels,omitempty"`
	Milestone     int64    `json:"milestone,omitempty"`
	State         string   `json:"state,omitempty"`
	Deadline      string   `json:"deadline,omitempty"`
	UnsetDeadline bool     `json:"unset_deadline,omitempty"`
	Base          string   `json:"base,omitempty"`
}

// MergePullRequestOption represents options for merging a PR
type MergePullRequestOption struct {
	Do                     string `json:"Do"`
	MergeCommitID          string `json:"MergeCommitID,omitempty"`
	MergeMessageField      string `json:"MergeMessageField,omitempty"`
	MergeTitleField        string `json:"MergeTitleField,omitempty"`
	DeleteBranchAfterMerge bool   `json:"delete_branch_after_merge,omitempty"`
	ForceMerge             bool   `json:"force_merge,omitempty"`
	HeadCommitID           string `json:"head_commit_id,omitempty"`
}

// CreateRepoOption represents options for creating a repository
type CreateRepoOption struct {
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	Private       bool   `json:"private,omitempty"`
	AutoInit      bool   `json:"auto_init,omitempty"`
	DefaultBranch string `json:"default_branch,omitempty"`
	Gitignores    string `json:"gitignores,omitempty"`
	IssueLabels   string `json:"issue_labels,omitempty"`
	License       string `json:"license,omitempty"`
	Readme        string `json:"readme,omitempty"`
	Template      bool   `json:"template,omitempty"`
	TrustModel    string `json:"trust_model,omitempty"`
}

// EditRepoOption represents options for editing a repository
type EditRepoOption struct {
	Name                          *string `json:"name,omitempty"`
	Description                   *string `json:"description,omitempty"`
	Website                       *string `json:"website,omitempty"`
	Private                       *bool   `json:"private,omitempty"`
	Template                      *bool   `json:"template,omitempty"`
	HasIssues                     *bool   `json:"has_issues,omitempty"`
	HasWiki                       *bool   `json:"has_wiki,omitempty"`
	HasPullRequests               *bool   `json:"has_pull_requests,omitempty"`
	HasProjects                   *bool   `json:"has_projects,omitempty"`
	HasReleases                   *bool   `json:"has_releases,omitempty"`
	HasPackages                   *bool   `json:"has_packages,omitempty"`
	HasActions                    *bool   `json:"has_actions,omitempty"`
	DefaultBranch                 *string `json:"default_branch,omitempty"`
	Archived                      *bool   `json:"archived,omitempty"`
	DefaultMergeStyle             *string `json:"default_merge_style,omitempty"`
	AllowMerge                    *bool   `json:"allow_merge_commits,omitempty"`
	AllowRebase                   *bool   `json:"allow_rebase,omitempty"`
	AllowRebaseMerge              *bool   `json:"allow_rebase_explicit,omitempty"`
	AllowSquash                   *bool   `json:"allow_squash_merge,omitempty"`
	AllowFastForwardOnly          *bool   `json:"allow_fast_forward_only_merge,omitempty"`
	IgnoreWhitespaceConflicts     *bool   `json:"ignore_whitespace_conflicts,omitempty"`
	DefaultDeleteBranchAfterMerge *bool   `json:"default_delete_branch_after_merge,omitempty"`
	MirrorInterval                *string `json:"mirror_interval,omitempty"`
	EnablePrune                   *bool   `json:"enable_prune,omitempty"`
}

// RepoTopicOptions represents options for replacing repository topics
type RepoTopicOptions struct {
	Topics []string `json:"topics"`
}

// TopicResponse represents a topic
type TopicResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// TopicListResponse represents a list of topics
type TopicListResponse struct {
	Topics []*TopicResponse `json:"topics"`
}

// Identity represents author/committer identity
type Identity struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// FileDates represents dates for file operations
type FileDates struct {
	Author    string `json:"author"`
	Committer string `json:"committer"`
}

// CreateFileOption represents options for creating a file
type CreateFileOption struct {
	Content   string     `json:"content"`
	Message   string     `json:"message"`
	Branch    string     `json:"branch,omitempty"`
	NewBranch string     `json:"new_branch,omitempty"`
	Author    *Identity  `json:"author,omitempty"`
	Committer *Identity  `json:"committer,omitempty"`
	Dates     *FileDates `json:"dates,omitempty"`
	Signoff   bool       `json:"signoff,omitempty"`
}

// UpdateFileOption represents options for updating a file
type UpdateFileOption struct {
	Content   string     `json:"content"`
	Message   string     `json:"message"`
	Sha       string     `json:"sha"`
	Branch    string     `json:"branch,omitempty"`
	NewBranch string     `json:"new_branch,omitempty"`
	FromPath  string     `json:"from_path,omitempty"`
	Author    *Identity  `json:"author,omitempty"`
	Committer *Identity  `json:"committer,omitempty"`
	Dates     *FileDates `json:"dates,omitempty"`
	Signoff   bool       `json:"signoff,omitempty"`
}

// DeleteFileOption represents options for deleting a file
type DeleteFileOption struct {
	Sha       string     `json:"sha"`
	Message   string     `json:"message"`
	Branch    string     `json:"branch,omitempty"`
	NewBranch string     `json:"new_branch,omitempty"`
	Author    *Identity  `json:"author,omitempty"`
	Committer *Identity  `json:"committer,omitempty"`
	Dates     *FileDates `json:"dates,omitempty"`
	Signoff   bool       `json:"signoff,omitempty"`
}

// CreateReleaseOption represents options for creating a release
type CreateReleaseOption struct {
	TagName         string `json:"tag_name"`
	TargetCommitish string `json:"target_commitish,omitempty"`
	Name            string `json:"name,omitempty"`
	Body            string `json:"body,omitempty"`
	Draft           bool   `json:"draft,omitempty"`
	Prerelease      bool   `json:"prerelease,omitempty"`
}

// CreateBranchOption represents options for creating a branch
type CreateBranchOption struct {
	NewBranchName string `json:"new_branch_name"`
	OldBranchName string `json:"old_branch_name,omitempty"`
	OldRefName    string `json:"old_ref_name,omitempty"`
}

// ForkOption represents options for forking a repository
type ForkOption struct {
	Name         string `json:"name,omitempty"`
	Organization string `json:"organization,omitempty"`
}

// APIError represents an API error response
type APIError struct {
	Message string `json:"message"`
	URL     string `json:"url,omitempty"`
}
