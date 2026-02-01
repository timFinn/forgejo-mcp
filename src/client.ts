import type {
  User,
  Repository,
  Issue,
  PullRequest,
  Branch,
  FileContent,
  FileCommitResponse,
  Organization,
  Release,
  Comment,
  Commit,
  ChangedFile,
  CreateIssueOption,
  EditIssueOption,
  CreatePullRequestOption,
  EditPullRequestOption,
  MergePullRequestOption,
  CreateRepoOption,
  CreateFileOption,
  UpdateFileOption,
  DeleteFileOption,
  CreateReleaseOption,
  CreateBranchOption,
  ForkOption,
  APIError,
} from './types.js';

export class ForgejoClient {
  private baseUrl: string;
  private token: string;

  constructor(baseUrl: string, token: string) {
    this.baseUrl = baseUrl.replace(/\/$/, '');
    this.token = token;
  }

  private async request<T>(
    method: string,
    path: string,
    body?: unknown,
    queryParams?: Record<string, string | number | boolean | undefined>
  ): Promise<T> {
    const url = new URL(`${this.baseUrl}/api/v1${path}`);

    if (queryParams) {
      Object.entries(queryParams).forEach(([key, value]) => {
        if (value !== undefined) {
          url.searchParams.append(key, String(value));
        }
      });
    }

    const headers: Record<string, string> = {
      'Authorization': `token ${this.token}`,
      'Content-Type': 'application/json',
      'Accept': 'application/json',
    };

    const response = await fetch(url.toString(), {
      method,
      headers,
      body: body ? JSON.stringify(body) : undefined,
    });

    if (!response.ok) {
      let errorMessage: string;
      try {
        const errorData = await response.json() as APIError;
        errorMessage = errorData.message || response.statusText;
      } catch {
        errorMessage = response.statusText;
      }
      throw new Error(`Forgejo API error (${response.status}): ${errorMessage}`);
    }

    if (response.status === 204) {
      return undefined as T;
    }

    return response.json() as Promise<T>;
  }

  // User endpoints
  async getAuthenticatedUser(): Promise<User> {
    return this.request<User>('GET', '/user');
  }

  async getUser(username: string): Promise<User> {
    return this.request<User>('GET', `/users/${username}`);
  }

  async listUserRepos(
    username: string,
    params?: { page?: number; limit?: number }
  ): Promise<Repository[]> {
    return this.request<Repository[]>('GET', `/users/${username}/repos`, undefined, params);
  }

  async listUserOrgs(username: string): Promise<Organization[]> {
    return this.request<Organization[]>('GET', `/users/${username}/orgs`);
  }

  // Repository endpoints
  async listMyRepos(params?: {
    page?: number;
    limit?: number;
  }): Promise<Repository[]> {
    return this.request<Repository[]>('GET', '/user/repos', undefined, params);
  }

  async getRepo(owner: string, repo: string): Promise<Repository> {
    return this.request<Repository>('GET', `/repos/${owner}/${repo}`);
  }

  async createRepo(options: CreateRepoOption): Promise<Repository> {
    return this.request<Repository>('POST', '/user/repos', options);
  }

  async createOrgRepo(org: string, options: CreateRepoOption): Promise<Repository> {
    return this.request<Repository>('POST', `/orgs/${org}/repos`, options);
  }

  async deleteRepo(owner: string, repo: string): Promise<void> {
    return this.request<void>('DELETE', `/repos/${owner}/${repo}`);
  }

  async forkRepo(owner: string, repo: string, options?: ForkOption): Promise<Repository> {
    return this.request<Repository>('POST', `/repos/${owner}/${repo}/forks`, options || {});
  }

  async listForks(
    owner: string,
    repo: string,
    params?: { page?: number; limit?: number }
  ): Promise<Repository[]> {
    return this.request<Repository[]>('GET', `/repos/${owner}/${repo}/forks`, undefined, params);
  }

  // Issue endpoints
  async listRepoIssues(
    owner: string,
    repo: string,
    params?: {
      state?: 'open' | 'closed' | 'all';
      labels?: string;
      milestone?: string;
      assignee?: string;
      page?: number;
      limit?: number;
    }
  ): Promise<Issue[]> {
    return this.request<Issue[]>('GET', `/repos/${owner}/${repo}/issues`, undefined, params);
  }

  async getIssue(owner: string, repo: string, index: number): Promise<Issue> {
    return this.request<Issue>('GET', `/repos/${owner}/${repo}/issues/${index}`);
  }

  async createIssue(owner: string, repo: string, options: CreateIssueOption): Promise<Issue> {
    return this.request<Issue>('POST', `/repos/${owner}/${repo}/issues`, options);
  }

  async updateIssue(
    owner: string,
    repo: string,
    index: number,
    options: EditIssueOption
  ): Promise<Issue> {
    return this.request<Issue>('PATCH', `/repos/${owner}/${repo}/issues/${index}`, options);
  }

  async listIssueComments(
    owner: string,
    repo: string,
    index: number,
    params?: { since?: string; before?: string }
  ): Promise<Comment[]> {
    return this.request<Comment[]>(
      'GET',
      `/repos/${owner}/${repo}/issues/${index}/comments`,
      undefined,
      params
    );
  }

  async createIssueComment(
    owner: string,
    repo: string,
    index: number,
    body: string
  ): Promise<Comment> {
    return this.request<Comment>('POST', `/repos/${owner}/${repo}/issues/${index}/comments`, {
      body,
    });
  }

  // Pull Request endpoints
  async listRepoPullRequests(
    owner: string,
    repo: string,
    params?: {
      state?: 'open' | 'closed' | 'all';
      sort?: 'oldest' | 'recentupdate' | 'leastupdate' | 'mostcomment' | 'leastcomment' | 'priority';
      labels?: string;
      milestone?: number;
      page?: number;
      limit?: number;
    }
  ): Promise<PullRequest[]> {
    return this.request<PullRequest[]>('GET', `/repos/${owner}/${repo}/pulls`, undefined, params);
  }

  async getPullRequest(owner: string, repo: string, index: number): Promise<PullRequest> {
    return this.request<PullRequest>('GET', `/repos/${owner}/${repo}/pulls/${index}`);
  }

  async createPullRequest(
    owner: string,
    repo: string,
    options: CreatePullRequestOption
  ): Promise<PullRequest> {
    return this.request<PullRequest>('POST', `/repos/${owner}/${repo}/pulls`, options);
  }

  async updatePullRequest(
    owner: string,
    repo: string,
    index: number,
    options: EditPullRequestOption
  ): Promise<PullRequest> {
    return this.request<PullRequest>('PATCH', `/repos/${owner}/${repo}/pulls/${index}`, options);
  }

  async mergePullRequest(
    owner: string,
    repo: string,
    index: number,
    options: MergePullRequestOption
  ): Promise<void> {
    return this.request<void>('POST', `/repos/${owner}/${repo}/pulls/${index}/merge`, options);
  }

  async listPullRequestCommits(
    owner: string,
    repo: string,
    index: number,
    params?: { page?: number; limit?: number }
  ): Promise<Commit[]> {
    return this.request<Commit[]>(
      'GET',
      `/repos/${owner}/${repo}/pulls/${index}/commits`,
      undefined,
      params
    );
  }

  async listPullRequestFiles(
    owner: string,
    repo: string,
    index: number,
    params?: { skip_to?: string; whitespace?: 'ignore-all' | 'ignore-change' | 'ignore-eol' | 'show-all'; page?: number; limit?: number }
  ): Promise<ChangedFile[]> {
    return this.request<ChangedFile[]>(
      'GET',
      `/repos/${owner}/${repo}/pulls/${index}/files`,
      undefined,
      params
    );
  }

  // Branch endpoints
  async listBranches(
    owner: string,
    repo: string,
    params?: { page?: number; limit?: number }
  ): Promise<Branch[]> {
    return this.request<Branch[]>('GET', `/repos/${owner}/${repo}/branches`, undefined, params);
  }

  async getBranch(owner: string, repo: string, branch: string): Promise<Branch> {
    return this.request<Branch>('GET', `/repos/${owner}/${repo}/branches/${branch}`);
  }

  async createBranch(owner: string, repo: string, options: CreateBranchOption): Promise<Branch> {
    return this.request<Branch>('POST', `/repos/${owner}/${repo}/branches`, options);
  }

  async deleteBranch(owner: string, repo: string, branch: string): Promise<void> {
    return this.request<void>('DELETE', `/repos/${owner}/${repo}/branches/${branch}`);
  }

  // File/Content endpoints
  async getFileContents(
    owner: string,
    repo: string,
    filepath: string,
    ref?: string
  ): Promise<FileContent> {
    return this.request<FileContent>(
      'GET',
      `/repos/${owner}/${repo}/contents/${filepath}`,
      undefined,
      ref ? { ref } : undefined
    );
  }

  async getDirectoryContents(
    owner: string,
    repo: string,
    filepath: string,
    ref?: string
  ): Promise<FileContent[]> {
    return this.request<FileContent[]>(
      'GET',
      `/repos/${owner}/${repo}/contents/${filepath}`,
      undefined,
      ref ? { ref } : undefined
    );
  }

  async createFile(
    owner: string,
    repo: string,
    filepath: string,
    options: CreateFileOption
  ): Promise<FileCommitResponse> {
    return this.request<FileCommitResponse>(
      'POST',
      `/repos/${owner}/${repo}/contents/${filepath}`,
      options
    );
  }

  async updateFile(
    owner: string,
    repo: string,
    filepath: string,
    options: UpdateFileOption
  ): Promise<FileCommitResponse> {
    return this.request<FileCommitResponse>(
      'PUT',
      `/repos/${owner}/${repo}/contents/${filepath}`,
      options
    );
  }

  async deleteFile(
    owner: string,
    repo: string,
    filepath: string,
    options: DeleteFileOption
  ): Promise<FileCommitResponse> {
    return this.request<FileCommitResponse>(
      'DELETE',
      `/repos/${owner}/${repo}/contents/${filepath}`,
      options
    );
  }

  // Organization endpoints
  async listOrgs(params?: { page?: number; limit?: number }): Promise<Organization[]> {
    return this.request<Organization[]>('GET', '/orgs', undefined, params);
  }

  async getOrg(org: string): Promise<Organization> {
    return this.request<Organization>('GET', `/orgs/${org}`);
  }

  async listOrgRepos(
    org: string,
    params?: { page?: number; limit?: number }
  ): Promise<Repository[]> {
    return this.request<Repository[]>('GET', `/orgs/${org}/repos`, undefined, params);
  }

  async listOrgMembers(
    org: string,
    params?: { page?: number; limit?: number }
  ): Promise<User[]> {
    return this.request<User[]>('GET', `/orgs/${org}/members`, undefined, params);
  }

  // Release endpoints
  async listReleases(
    owner: string,
    repo: string,
    params?: { page?: number; limit?: number; draft?: boolean; prerelease?: boolean }
  ): Promise<Release[]> {
    return this.request<Release[]>('GET', `/repos/${owner}/${repo}/releases`, undefined, params);
  }

  async getRelease(owner: string, repo: string, id: number): Promise<Release> {
    return this.request<Release>('GET', `/repos/${owner}/${repo}/releases/${id}`);
  }

  async getReleaseByTag(owner: string, repo: string, tag: string): Promise<Release> {
    return this.request<Release>('GET', `/repos/${owner}/${repo}/releases/tags/${tag}`);
  }

  async createRelease(
    owner: string,
    repo: string,
    options: CreateReleaseOption
  ): Promise<Release> {
    return this.request<Release>('POST', `/repos/${owner}/${repo}/releases`, options);
  }

  // Search endpoints
  async searchRepos(params: {
    q: string;
    topic?: boolean;
    includeDesc?: boolean;
    uid?: number;
    priority_owner_id?: number;
    team_id?: number;
    starredBy?: number;
    private?: boolean;
    is_private?: boolean;
    template?: boolean;
    archived?: boolean;
    mode?: string;
    exclusive?: boolean;
    sort?: string;
    order?: 'asc' | 'desc';
    page?: number;
    limit?: number;
  }): Promise<{ ok: boolean; data: Repository[] }> {
    return this.request<{ ok: boolean; data: Repository[] }>('GET', '/repos/search', undefined, params);
  }

  async searchIssues(params: {
    q: string;
    state?: 'open' | 'closed' | 'all';
    type?: 'issues' | 'pulls';
    labels?: string;
    milestones?: string;
    since?: string;
    before?: string;
    assigned?: boolean;
    created?: boolean;
    mentioned?: boolean;
    review_requested?: boolean;
    owner?: string;
    team?: string;
    page?: number;
    limit?: number;
  }): Promise<Issue[]> {
    return this.request<Issue[]>('GET', '/repos/issues/search', undefined, params);
  }

  async searchUsers(params: {
    q: string;
    uid?: number;
    page?: number;
    limit?: number;
  }): Promise<{ ok: boolean; data: User[] }> {
    return this.request<{ ok: boolean; data: User[] }>('GET', '/users/search', undefined, params);
  }

  async searchCode(params: {
    q: string;
    page?: number;
    limit?: number;
  }): Promise<{
    ok: boolean;
    data: Array<{
      name: string;
      path: string;
      sha: string;
      html_url: string;
      repository: {
        id: number;
        name: string;
        owner: string;
        full_name: string;
      };
    }>;
  }> {
    // Note: Code search might not be available on all Forgejo instances
    // It depends on the indexer configuration
    return this.request<{
      ok: boolean;
      data: Array<{
        name: string;
        path: string;
        sha: string;
        html_url: string;
        repository: {
          id: number;
          name: string;
          owner: string;
          full_name: string;
        };
      }>;
    }>('GET', '/repos/search/code', undefined, params);
  }
}

let client: ForgejoClient | null = null;

export function getClient(): ForgejoClient {
  if (!client) {
    const url = process.env.FORGEJO_URL;
    const token = process.env.FORGEJO_TOKEN;

    if (!url) {
      throw new Error('FORGEJO_URL environment variable is required');
    }
    if (!token) {
      throw new Error('FORGEJO_TOKEN environment variable is required');
    }

    client = new ForgejoClient(url, token);
  }
  return client;
}
