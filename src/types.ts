export interface User {
  id: number;
  login: string;
  full_name: string;
  email: string;
  avatar_url: string;
  html_url: string;
  created: string;
  is_admin: boolean;
  language: string;
  last_login: string;
  restricted: boolean;
  active: boolean;
  prohibit_login: boolean;
}

export interface Repository {
  id: number;
  owner: User;
  name: string;
  full_name: string;
  description: string;
  empty: boolean;
  private: boolean;
  fork: boolean;
  template: boolean;
  parent?: Repository;
  mirror: boolean;
  size: number;
  language: string;
  languages_url: string;
  html_url: string;
  ssh_url: string;
  clone_url: string;
  original_url: string;
  website: string;
  stars_count: number;
  forks_count: number;
  watchers_count: number;
  open_issues_count: number;
  open_pr_counter: number;
  release_counter: number;
  default_branch: string;
  archived: boolean;
  created_at: string;
  updated_at: string;
  permissions?: {
    admin: boolean;
    push: boolean;
    pull: boolean;
  };
  has_issues: boolean;
  has_wiki: boolean;
  has_pull_requests: boolean;
  has_projects: boolean;
  ignore_whitespace_conflicts: boolean;
  allow_merge_commits: boolean;
  allow_rebase: boolean;
  allow_rebase_explicit: boolean;
  allow_squash_merge: boolean;
  default_merge_style: string;
  avatar_url: string;
  internal: boolean;
  mirror_interval: string;
}

export interface Label {
  id: number;
  name: string;
  color: string;
  description: string;
  url: string;
}

export interface Milestone {
  id: number;
  title: string;
  description: string;
  state: string;
  open_issues: number;
  closed_issues: number;
  created: string;
  updated: string;
  closed_at: string | null;
  due_on: string | null;
}

export interface Issue {
  id: number;
  url: string;
  html_url: string;
  number: number;
  user: User;
  original_author: string;
  original_author_id: number;
  title: string;
  body: string;
  ref: string;
  labels: Label[];
  milestone: Milestone | null;
  assignee: User | null;
  assignees: User[];
  state: 'open' | 'closed';
  is_locked: boolean;
  comments: number;
  created_at: string;
  updated_at: string;
  closed_at: string | null;
  due_date: string | null;
  pull_request: {
    merged: boolean;
    merged_at: string | null;
  } | null;
  repository?: {
    id: number;
    name: string;
    owner: string;
    full_name: string;
  };
}

export interface Comment {
  id: number;
  html_url: string;
  pull_request_url: string;
  issue_url: string;
  user: User;
  original_author: string;
  original_author_id: number;
  body: string;
  created_at: string;
  updated_at: string;
}

export interface PullRequest {
  id: number;
  url: string;
  number: number;
  user: User;
  title: string;
  body: string;
  labels: Label[];
  milestone: Milestone | null;
  assignee: User | null;
  assignees: User[];
  state: 'open' | 'closed';
  is_locked: boolean;
  comments: number;
  html_url: string;
  diff_url: string;
  patch_url: string;
  mergeable: boolean;
  merged: boolean;
  merged_at: string | null;
  merge_commit_sha: string | null;
  merged_by: User | null;
  base: {
    label: string;
    ref: string;
    sha: string;
    repo_id: number;
    repo: Repository;
  };
  head: {
    label: string;
    ref: string;
    sha: string;
    repo_id: number;
    repo: Repository;
  };
  merge_base: string;
  due_date: string | null;
  created_at: string;
  updated_at: string;
  closed_at: string | null;
}

export interface Branch {
  name: string;
  commit: {
    id: string;
    message: string;
    url: string;
    author: {
      name: string;
      email: string;
      date: string;
    };
    committer: {
      name: string;
      email: string;
      date: string;
    };
    timestamp: string;
  };
  protected: boolean;
  required_approvals: number;
  enable_status_check: boolean;
  status_check_contexts: string[];
  user_can_push: boolean;
  user_can_merge: boolean;
  effective_branch_protection_name: string;
}

export interface FileContent {
  name: string;
  path: string;
  sha: string;
  type: 'file' | 'dir' | 'symlink' | 'submodule';
  size: number;
  encoding?: string;
  content?: string;
  target?: string;
  url: string;
  html_url: string;
  git_url: string;
  download_url: string | null;
  submodule_git_url?: string;
  _links: {
    self: string;
    git: string;
    html: string;
  };
}

export interface FileCommitResponse {
  content: FileContent;
  commit: {
    sha: string;
    url: string;
    html_url: string;
    author: {
      name: string;
      email: string;
      date: string;
    };
    committer: {
      name: string;
      email: string;
      date: string;
    };
    message: string;
    tree: {
      sha: string;
      url: string;
    };
    parents: Array<{
      sha: string;
      url: string;
      html_url: string;
    }>;
  };
}

export interface Organization {
  id: number;
  name: string;
  full_name: string;
  avatar_url: string;
  description: string;
  website: string;
  location: string;
  visibility: string;
  repo_admin_change_team_access: boolean;
  username: string;
}

export interface Team {
  id: number;
  name: string;
  description: string;
  organization: Organization;
  includes_all_repositories: boolean;
  permission: 'read' | 'write' | 'admin' | 'owner';
  units: string[];
  units_map: Record<string, string>;
  can_create_org_repo: boolean;
}

export interface Release {
  id: number;
  tag_name: string;
  target_commitish: string;
  name: string;
  body: string;
  url: string;
  html_url: string;
  tarball_url: string;
  zipball_url: string;
  draft: boolean;
  prerelease: boolean;
  created_at: string;
  published_at: string;
  author: User;
  assets: ReleaseAsset[];
}

export interface ReleaseAsset {
  id: number;
  name: string;
  size: number;
  download_count: number;
  created_at: string;
  uuid: string;
  browser_download_url: string;
}

export interface Commit {
  sha: string;
  url: string;
  html_url: string;
  commit: {
    message: string;
    url: string;
    author: {
      name: string;
      email: string;
      date: string;
    };
    committer: {
      name: string;
      email: string;
      date: string;
    };
    tree: {
      sha: string;
      url: string;
    };
  };
  author: User | null;
  committer: User | null;
  parents: Array<{
    sha: string;
    url: string;
    html_url: string;
  }>;
}

export interface ChangedFile {
  filename: string;
  previous_filename?: string;
  status: string;
  additions: number;
  deletions: number;
  changes: number;
  html_url: string;
  contents_url: string;
  raw_url: string;
}

export interface SearchResult<T> {
  ok: boolean;
  data: T[];
}

export interface CreateIssueOption {
  title: string;
  body?: string;
  assignee?: string;
  assignees?: string[];
  deadline?: string;
  labels?: number[];
  milestone?: number;
  ref?: string;
}

export interface EditIssueOption {
  title?: string;
  body?: string;
  assignee?: string;
  assignees?: string[];
  deadline?: string;
  labels?: number[];
  milestone?: number;
  ref?: string;
  state?: 'open' | 'closed';
  unset_deadline?: boolean;
}

export interface CreatePullRequestOption {
  title: string;
  body?: string;
  head: string;
  base: string;
  assignee?: string;
  assignees?: string[];
  labels?: number[];
  milestone?: number;
  deadline?: string;
}

export interface EditPullRequestOption {
  title?: string;
  body?: string;
  assignee?: string;
  assignees?: string[];
  labels?: number[];
  milestone?: number;
  state?: 'open' | 'closed';
  deadline?: string;
  unset_deadline?: boolean;
  base?: string;
}

export interface MergePullRequestOption {
  do: 'merge' | 'rebase' | 'rebase-merge' | 'squash' | 'manually-merged';
  merge_commit_id?: string;
  merge_message_field?: string;
  merge_title_field?: string;
  delete_branch_after_merge?: boolean;
  force_merge?: boolean;
  head_commit_id?: string;
}

export interface CreateRepoOption {
  name: string;
  description?: string;
  private?: boolean;
  auto_init?: boolean;
  default_branch?: string;
  gitignores?: string;
  issue_labels?: string;
  license?: string;
  readme?: string;
  template?: boolean;
  trust_model?: string;
}

export interface CreateFileOption {
  content: string;
  message: string;
  branch?: string;
  new_branch?: string;
  author?: {
    email: string;
    name: string;
  };
  committer?: {
    email: string;
    name: string;
  };
  dates?: {
    author: string;
    committer: string;
  };
  signoff?: boolean;
}

export interface UpdateFileOption extends CreateFileOption {
  sha: string;
  from_path?: string;
}

export interface DeleteFileOption {
  sha: string;
  message: string;
  branch?: string;
  new_branch?: string;
  author?: {
    email: string;
    name: string;
  };
  committer?: {
    email: string;
    name: string;
  };
  dates?: {
    author: string;
    committer: string;
  };
  signoff?: boolean;
}

export interface CreateReleaseOption {
  tag_name: string;
  target_commitish?: string;
  name?: string;
  body?: string;
  draft?: boolean;
  prerelease?: boolean;
}

export interface CreateBranchOption {
  new_branch_name: string;
  old_branch_name?: string;
  old_ref_name?: string;
}

export interface ForkOption {
  name?: string;
  organization?: string;
}

export interface APIError {
  message: string;
  url?: string;
}
