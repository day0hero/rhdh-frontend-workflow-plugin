# Red Hat Developer Hub Request Portal Plugin

A dynamic plugin for Red Hat Developer Hub that provides a portal for users to submit requests via a form. Submitted requests are committed to Git and can trigger GitOps workflows, Ansible Automation Platform (AAP) workflows, or OpenShift Pipelines deployments.

## Features

- **Form-based Request Submission**: User-friendly form interface for submitting requests
- **Git Integration**: Automatically commits request data to a Git repository
- **Workflow Triggers**: Supports triggering three types of workflows:
  - **GitOps**: Webhook-based GitOps workflow triggers
  - **Ansible Automation Platform (AAP)**: Launches AAP job templates
  - **OpenShift Pipelines**: Creates Tekton PipelineRuns

## Architecture

The plugin consists of:

1. **Go Backend**: REST API server handling form submissions, git operations, and workflow triggers
2. **React Frontend**: User interface built with Backstage components
3. **Git Service**: Handles cloning, committing, and pushing to Git repositories
4. **Workflow Service**: Manages workflow triggers for different platforms

## Configuration

### Environment Variables

#### Git Configuration
- `REQUEST_PORTAL_GIT_REPO`: Git repository URL (required)
- `REQUEST_PORTAL_GIT_BRANCH`: Git branch name (default: `main`)
- `REQUEST_PORTAL_GIT_BASE_PATH`: Base path for requests in repo (default: `requests`)
- `REQUEST_PORTAL_GIT_LOCAL_PATH`: Local path for git operations (default: `/tmp/request-portal-repo`)
- `GIT_TOKEN`: Git authentication token (optional)

#### Workflow Configuration

**GitOps:**
- `GITOPS_ENABLED`: Enable GitOps workflows (default: `true`)
- `GITOPS_WEBHOOK_URL`: Webhook URL for GitOps triggers

**Ansible Automation Platform:**
- `AAP_ENABLED`: Enable AAP workflows (default: `true`)
- `AAP_API_URL`: AAP API base URL
- `AAP_TOKEN`: AAP authentication token

**OpenShift Pipelines:**
- `OPENSHIFT_PIPELINES_ENABLED`: Enable OpenShift Pipelines (default: `true`)
- `OPENSHIFT_PIPELINES_API_URL`: OpenShift API URL
- `OPENSHIFT_PIPELINES_TOKEN`: OpenShift authentication token

#### Server Configuration
- `PORT`: Backend server port (default: `8080`)

## Development

### Prerequisites

- Go 1.21+
- Node.js 18+
- npm or yarn

### Backend Development

```bash
# Install dependencies
go mod download

# Run the backend server
go run main.go git.go workflow.go
```

### Frontend Development

```bash
# Install dependencies
npm install

# Start development server
npm start
```

### Building

```bash
# Build Go backend
go build -o request-portal-backend .

# Build frontend
npm run build
```

### Docker Build

```bash
docker build -t request-portal-plugin .
```

## Usage

### Submitting a Request

1. Fill out the form with:
   - **Title**: Brief title for your request
   - **Description**: Detailed description
   - **Requestor**: Your name or username
   - **Workflow Type**: Choose from GitOps, AAP, or OpenShift Pipelines

2. Click "Submit Request"

3. The system will:
   - Generate a unique request ID
   - Commit the request data to Git
   - Trigger the selected workflow type
   - Return a confirmation with the request ID and commit hash

### Request Data Structure

Requests are stored as YAML files in the Git repository:

```yaml
id: <uuid>
title: "Request Title"
description: "Request description"
requestor: "username"
workflowType: "gitops" | "aap" | "openshift-pipelines"
metadata:
  # Additional metadata fields
createdAt: "2024-01-01T00:00:00Z"
```

## API Endpoints

### POST `/api/request-portal/submit`

Submit a new request.

**Request Body:**
```json
{
  "title": "My Request",
  "description": "Request description",
  "requestor": "username",
  "workflowType": "gitops",
  "metadata": {}
}
```

**Response:**
```json
{
  "success": true,
  "requestId": "uuid",
  "message": "Request submitted successfully",
  "gitCommit": "commit-hash"
}
```

### GET `/api/request-portal/requests/{id}`

Retrieve a request by ID.

**Response:**
```json
{
  "id": "uuid",
  "title": "My Request",
  "description": "Request description",
  "requestor": "username",
  "workflowType": "gitops",
  "metadata": {},
  "createdAt": "2024-01-01T00:00:00Z"
}
```

### GET `/api/request-portal/health`

Health check endpoint.

**Response:**
```json
{
  "status": "ok",
  "service": "request-portal-plugin",
  "version": "0.1.0"
}
```

## Integration with Red Hat Developer Hub

To integrate this plugin into your Red Hat Developer Hub instance:

1. Add the plugin to your Backstage app's `packages/app/src/App.tsx`:

```typescript
import { RequestPortalPage } from '@internal/request-portal-plugin';

// In your routes
<Route path="/request-portal" element={<RequestPortalPage />} />
```

2. Configure the backend URL in your app configuration or environment variables.

3. Set up the required environment variables for Git and workflow integrations.

## License

Copyright Red Hat, Inc.
