package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ForgejoClient is an HTTP client for the Forgejo API
type ForgejoClient struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewForgejoClient creates a new Forgejo API client
func NewForgejoClient(baseURL, token string) *ForgejoClient {
	return &ForgejoClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		token:   token,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// request performs an HTTP request to the Forgejo API
func (c *ForgejoClient) request(ctx context.Context, method, path string, body any, query url.Values) ([]byte, error) {
	u, err := url.Parse(fmt.Sprintf("%s/api/v1%s", c.baseURL, path))
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	if query != nil {
		u.RawQuery = query.Encode()
	}

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "token "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr APIError
		if json.Unmarshal(respBody, &apiErr) == nil && apiErr.Message != "" {
			return nil, fmt.Errorf("Forgejo API error (%d): %s", resp.StatusCode, apiErr.Message)
		}
		return nil, fmt.Errorf("Forgejo API error (%d): %s", resp.StatusCode, resp.Status)
	}

	return respBody, nil
}

// Helper function to make requests and unmarshal into a type
func doRequest[T any](c *ForgejoClient, ctx context.Context, method, path string, body any, query url.Values) (T, error) {
	var result T
	respBody, err := c.request(ctx, method, path, body, query)
	if err != nil {
		return result, err
	}
	if len(respBody) > 0 {
		if err := json.Unmarshal(respBody, &result); err != nil {
			return result, fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}
	return result, nil
}

// User endpoints

func (c *ForgejoClient) GetAuthenticatedUser(ctx context.Context) (*User, error) {
	return doRequest[*User](c, ctx, "GET", "/user", nil, nil)
}

func (c *ForgejoClient) GetUser(ctx context.Context, username string) (*User, error) {
	return doRequest[*User](c, ctx, "GET", "/users/"+username, nil, nil)
}

func (c *ForgejoClient) ListUserRepos(ctx context.Context, username string, page, limit int) ([]*Repository, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*Repository](c, ctx, "GET", "/users/"+username+"/repos", nil, query)
}

func (c *ForgejoClient) ListUserOrgs(ctx context.Context, username string) ([]*Organization, error) {
	return doRequest[[]*Organization](c, ctx, "GET", "/users/"+username+"/orgs", nil, nil)
}

// Repository endpoints

func (c *ForgejoClient) ListMyRepos(ctx context.Context, page, limit int) ([]*Repository, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*Repository](c, ctx, "GET", "/user/repos", nil, query)
}

func (c *ForgejoClient) GetRepo(ctx context.Context, owner, repo string) (*Repository, error) {
	return doRequest[*Repository](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s", owner, repo), nil, nil)
}

func (c *ForgejoClient) CreateRepo(ctx context.Context, opts *CreateRepoOption) (*Repository, error) {
	return doRequest[*Repository](c, ctx, "POST", "/user/repos", opts, nil)
}

func (c *ForgejoClient) CreateOrgRepo(ctx context.Context, org string, opts *CreateRepoOption) (*Repository, error) {
	return doRequest[*Repository](c, ctx, "POST", fmt.Sprintf("/orgs/%s/repos", org), opts, nil)
}

func (c *ForgejoClient) DeleteRepo(ctx context.Context, owner, repo string) error {
	_, err := c.request(ctx, "DELETE", fmt.Sprintf("/repos/%s/%s", owner, repo), nil, nil)
	return err
}

func (c *ForgejoClient) ForkRepo(ctx context.Context, owner, repo string, opts *ForkOption) (*Repository, error) {
	return doRequest[*Repository](c, ctx, "POST", fmt.Sprintf("/repos/%s/%s/forks", owner, repo), opts, nil)
}

func (c *ForgejoClient) UpdateRepo(ctx context.Context, owner, repo string, opts *EditRepoOption) (*Repository, error) {
	return doRequest[*Repository](c, ctx, "PATCH", fmt.Sprintf("/repos/%s/%s", owner, repo), opts, nil)
}

func (c *ForgejoClient) GetRepoTopics(ctx context.Context, owner, repo string, page, limit int) (*TopicListResponse, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[*TopicListResponse](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/topics", owner, repo), nil, query)
}

func (c *ForgejoClient) UpdateRepoTopics(ctx context.Context, owner, repo string, opts *RepoTopicOptions) error {
	_, err := c.request(ctx, "PUT", fmt.Sprintf("/repos/%s/%s/topics", owner, repo), opts, nil)
	return err
}

func (c *ForgejoClient) AddRepoTopic(ctx context.Context, owner, repo, topic string) error {
	_, err := c.request(ctx, "PUT", fmt.Sprintf("/repos/%s/%s/topics/%s", owner, repo, topic), nil, nil)
	return err
}

func (c *ForgejoClient) DeleteRepoTopic(ctx context.Context, owner, repo, topic string) error {
	_, err := c.request(ctx, "DELETE", fmt.Sprintf("/repos/%s/%s/topics/%s", owner, repo, topic), nil, nil)
	return err
}

func (c *ForgejoClient) ListForks(ctx context.Context, owner, repo string, page, limit int) ([]*Repository, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*Repository](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/forks", owner, repo), nil, query)
}

// Issue endpoints

func (c *ForgejoClient) ListRepoIssues(ctx context.Context, owner, repo string, state, labels, assignee, milestone string, page, limit int) ([]*Issue, error) {
	query := url.Values{}
	if state != "" {
		query.Set("state", state)
	}
	if labels != "" {
		query.Set("labels", labels)
	}
	if assignee != "" {
		query.Set("assignee", assignee)
	}
	if milestone != "" {
		query.Set("milestone", milestone)
	}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*Issue](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/issues", owner, repo), nil, query)
}

func (c *ForgejoClient) GetIssue(ctx context.Context, owner, repo string, index int64) (*Issue, error) {
	return doRequest[*Issue](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/issues/%d", owner, repo, index), nil, nil)
}

func (c *ForgejoClient) CreateIssue(ctx context.Context, owner, repo string, opts *CreateIssueOption) (*Issue, error) {
	return doRequest[*Issue](c, ctx, "POST", fmt.Sprintf("/repos/%s/%s/issues", owner, repo), opts, nil)
}

func (c *ForgejoClient) UpdateIssue(ctx context.Context, owner, repo string, index int64, opts *EditIssueOption) (*Issue, error) {
	return doRequest[*Issue](c, ctx, "PATCH", fmt.Sprintf("/repos/%s/%s/issues/%d", owner, repo, index), opts, nil)
}

func (c *ForgejoClient) ListIssueComments(ctx context.Context, owner, repo string, index int64, since, before string) ([]*Comment, error) {
	query := url.Values{}
	if since != "" {
		query.Set("since", since)
	}
	if before != "" {
		query.Set("before", before)
	}
	return doRequest[[]*Comment](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/issues/%d/comments", owner, repo, index), nil, query)
}

func (c *ForgejoClient) CreateIssueComment(ctx context.Context, owner, repo string, index int64, body string) (*Comment, error) {
	return doRequest[*Comment](c, ctx, "POST", fmt.Sprintf("/repos/%s/%s/issues/%d/comments", owner, repo, index), map[string]string{"body": body}, nil)
}

// Pull Request endpoints

func (c *ForgejoClient) ListRepoPullRequests(ctx context.Context, owner, repo, state, sort, labels string, milestone int64, page, limit int) ([]*PullRequest, error) {
	query := url.Values{}
	if state != "" {
		query.Set("state", state)
	}
	if sort != "" {
		query.Set("sort", sort)
	}
	if labels != "" {
		query.Set("labels", labels)
	}
	if milestone > 0 {
		query.Set("milestone", fmt.Sprintf("%d", milestone))
	}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*PullRequest](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/pulls", owner, repo), nil, query)
}

func (c *ForgejoClient) GetPullRequest(ctx context.Context, owner, repo string, index int64) (*PullRequest, error) {
	return doRequest[*PullRequest](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, repo, index), nil, nil)
}

func (c *ForgejoClient) CreatePullRequest(ctx context.Context, owner, repo string, opts *CreatePullRequestOption) (*PullRequest, error) {
	return doRequest[*PullRequest](c, ctx, "POST", fmt.Sprintf("/repos/%s/%s/pulls", owner, repo), opts, nil)
}

func (c *ForgejoClient) UpdatePullRequest(ctx context.Context, owner, repo string, index int64, opts *EditPullRequestOption) (*PullRequest, error) {
	return doRequest[*PullRequest](c, ctx, "PATCH", fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, repo, index), opts, nil)
}

func (c *ForgejoClient) MergePullRequest(ctx context.Context, owner, repo string, index int64, opts *MergePullRequestOption) error {
	_, err := c.request(ctx, "POST", fmt.Sprintf("/repos/%s/%s/pulls/%d/merge", owner, repo, index), opts, nil)
	return err
}

func (c *ForgejoClient) ListPullRequestCommits(ctx context.Context, owner, repo string, index int64, page, limit int) ([]*Commit, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*Commit](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/pulls/%d/commits", owner, repo, index), nil, query)
}

func (c *ForgejoClient) ListPullRequestFiles(ctx context.Context, owner, repo string, index int64, page, limit int) ([]*ChangedFile, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*ChangedFile](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/pulls/%d/files", owner, repo, index), nil, query)
}

// Branch endpoints

func (c *ForgejoClient) ListBranches(ctx context.Context, owner, repo string, page, limit int) ([]*Branch, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*Branch](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/branches", owner, repo), nil, query)
}

func (c *ForgejoClient) GetBranch(ctx context.Context, owner, repo, branch string) (*Branch, error) {
	return doRequest[*Branch](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/branches/%s", owner, repo, branch), nil, nil)
}

func (c *ForgejoClient) CreateBranch(ctx context.Context, owner, repo string, opts *CreateBranchOption) (*Branch, error) {
	return doRequest[*Branch](c, ctx, "POST", fmt.Sprintf("/repos/%s/%s/branches", owner, repo), opts, nil)
}

func (c *ForgejoClient) DeleteBranch(ctx context.Context, owner, repo, branch string) error {
	_, err := c.request(ctx, "DELETE", fmt.Sprintf("/repos/%s/%s/branches/%s", owner, repo, branch), nil, nil)
	return err
}

// File/Content endpoints

func (c *ForgejoClient) GetFileContents(ctx context.Context, owner, repo, filepath, ref string) (*FileContent, error) {
	query := url.Values{}
	if ref != "" {
		query.Set("ref", ref)
	}
	return doRequest[*FileContent](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/contents/%s", owner, repo, filepath), nil, query)
}

func (c *ForgejoClient) GetDirectoryContents(ctx context.Context, owner, repo, filepath, ref string) ([]*FileContent, error) {
	query := url.Values{}
	if ref != "" {
		query.Set("ref", ref)
	}
	return doRequest[[]*FileContent](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/contents/%s", owner, repo, filepath), nil, query)
}

func (c *ForgejoClient) CreateFile(ctx context.Context, owner, repo, filepath string, opts *CreateFileOption) (*FileCommitResponse, error) {
	return doRequest[*FileCommitResponse](c, ctx, "POST", fmt.Sprintf("/repos/%s/%s/contents/%s", owner, repo, filepath), opts, nil)
}

func (c *ForgejoClient) UpdateFile(ctx context.Context, owner, repo, filepath string, opts *UpdateFileOption) (*FileCommitResponse, error) {
	return doRequest[*FileCommitResponse](c, ctx, "PUT", fmt.Sprintf("/repos/%s/%s/contents/%s", owner, repo, filepath), opts, nil)
}

func (c *ForgejoClient) DeleteFile(ctx context.Context, owner, repo, filepath string, opts *DeleteFileOption) (*FileCommitResponse, error) {
	return doRequest[*FileCommitResponse](c, ctx, "DELETE", fmt.Sprintf("/repos/%s/%s/contents/%s", owner, repo, filepath), opts, nil)
}

// Organization endpoints

func (c *ForgejoClient) ListOrgs(ctx context.Context, page, limit int) ([]*Organization, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*Organization](c, ctx, "GET", "/orgs", nil, query)
}

func (c *ForgejoClient) GetOrg(ctx context.Context, org string) (*Organization, error) {
	return doRequest[*Organization](c, ctx, "GET", "/orgs/"+org, nil, nil)
}

func (c *ForgejoClient) ListOrgRepos(ctx context.Context, org string, page, limit int) ([]*Repository, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*Repository](c, ctx, "GET", fmt.Sprintf("/orgs/%s/repos", org), nil, query)
}

func (c *ForgejoClient) ListOrgMembers(ctx context.Context, org string, page, limit int) ([]*User, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*User](c, ctx, "GET", fmt.Sprintf("/orgs/%s/members", org), nil, query)
}

// Release endpoints

func (c *ForgejoClient) ListReleases(ctx context.Context, owner, repo string, page, limit int, draft, prerelease *bool) ([]*Release, error) {
	query := url.Values{}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if draft != nil {
		query.Set("draft", fmt.Sprintf("%t", *draft))
	}
	if prerelease != nil {
		query.Set("pre-release", fmt.Sprintf("%t", *prerelease))
	}
	return doRequest[[]*Release](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/releases", owner, repo), nil, query)
}

func (c *ForgejoClient) GetRelease(ctx context.Context, owner, repo string, id int64) (*Release, error) {
	return doRequest[*Release](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/releases/%d", owner, repo, id), nil, nil)
}

func (c *ForgejoClient) GetReleaseByTag(ctx context.Context, owner, repo, tag string) (*Release, error) {
	return doRequest[*Release](c, ctx, "GET", fmt.Sprintf("/repos/%s/%s/releases/tags/%s", owner, repo, tag), nil, nil)
}

func (c *ForgejoClient) CreateRelease(ctx context.Context, owner, repo string, opts *CreateReleaseOption) (*Release, error) {
	return doRequest[*Release](c, ctx, "POST", fmt.Sprintf("/repos/%s/%s/releases", owner, repo), opts, nil)
}

// Search endpoints

func (c *ForgejoClient) SearchRepos(ctx context.Context, q string, topic, includeDesc, private, archived *bool, sort, order string, page, limit int) (*SearchResult[*Repository], error) {
	query := url.Values{}
	query.Set("q", q)
	if topic != nil {
		query.Set("topic", fmt.Sprintf("%t", *topic))
	}
	if includeDesc != nil {
		query.Set("includeDesc", fmt.Sprintf("%t", *includeDesc))
	}
	if private != nil {
		query.Set("private", fmt.Sprintf("%t", *private))
	}
	if archived != nil {
		query.Set("archived", fmt.Sprintf("%t", *archived))
	}
	if sort != "" {
		query.Set("sort", sort)
	}
	if order != "" {
		query.Set("order", order)
	}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[*SearchResult[*Repository]](c, ctx, "GET", "/repos/search", nil, query)
}

func (c *ForgejoClient) SearchIssues(ctx context.Context, q, state, issueType, labels, milestones, owner string, assigned, created, mentioned, reviewRequested *bool, page, limit int) ([]*Issue, error) {
	query := url.Values{}
	query.Set("q", q)
	if state != "" {
		query.Set("state", state)
	}
	if issueType != "" {
		query.Set("type", issueType)
	}
	if labels != "" {
		query.Set("labels", labels)
	}
	if milestones != "" {
		query.Set("milestones", milestones)
	}
	if owner != "" {
		query.Set("owner", owner)
	}
	if assigned != nil {
		query.Set("assigned", fmt.Sprintf("%t", *assigned))
	}
	if created != nil {
		query.Set("created", fmt.Sprintf("%t", *created))
	}
	if mentioned != nil {
		query.Set("mentioned", fmt.Sprintf("%t", *mentioned))
	}
	if reviewRequested != nil {
		query.Set("review_requested", fmt.Sprintf("%t", *reviewRequested))
	}
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[[]*Issue](c, ctx, "GET", "/repos/issues/search", nil, query)
}

func (c *ForgejoClient) SearchUsers(ctx context.Context, q string, page, limit int) (*SearchResult[*User], error) {
	query := url.Values{}
	query.Set("q", q)
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[*SearchResult[*User]](c, ctx, "GET", "/users/search", nil, query)
}

func (c *ForgejoClient) SearchCode(ctx context.Context, q string, page, limit int) (*SearchResult[*CodeSearchResult], error) {
	query := url.Values{}
	query.Set("q", q)
	if page > 0 {
		query.Set("page", fmt.Sprintf("%d", page))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	return doRequest[*SearchResult[*CodeSearchResult]](c, ctx, "GET", "/repos/search/code", nil, query)
}
