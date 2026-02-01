import { repositoryTools } from './repositories.js';
import { issueTools } from './issues.js';
import { pullRequestTools } from './pull-requests.js';
import { userTools } from './users.js';
import { organizationTools } from './organizations.js';
import { branchTools } from './branches.js';
import { fileTools } from './files.js';
import { releaseTools } from './releases.js';
import { searchTools } from './search.js';

export const allTools = {
  ...repositoryTools,
  ...issueTools,
  ...pullRequestTools,
  ...userTools,
  ...organizationTools,
  ...branchTools,
  ...fileTools,
  ...releaseTools,
  ...searchTools,
};

export type ToolName = keyof typeof allTools;
