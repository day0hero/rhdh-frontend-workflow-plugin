# Integration Guide

This guide explains how to integrate the Request Portal Plugin into your Red Hat Developer Hub (Backstage) instance.

## Frontend Integration

### 1. Install the Plugin Package

In your Backstage app's `packages/app` directory:

```bash
npm install @internal/request-portal-plugin
```

Or if using yarn:

```bash
yarn add @internal/request-portal-plugin
```

### 2. Add the Plugin to Your App

Edit `packages/app/src/App.tsx`:

```typescript
import { RequestPortalPage } from '@internal/request-portal-plugin';

// In your routes section:
<Route path="/request-portal" element={<RequestPortalPage />} />
```

### 3. Add Navigation Link

Edit `packages/app/src/components/Root/Root.tsx`:

```typescript
import RequestIcon from '@material-ui/icons/Assignment';

// Add to your navigation items:
<SidebarItem icon={RequestIcon} to="request-portal" text="Request Portal" />
```

### 4. Configure API Base URL

Set the environment variable or add to your app configuration:

```typescript
// In your app-config.yaml or environment variables
REACT_APP_API_BASE_URL: http://localhost:8080/api/request-portal
```

## Backend Integration

### Option 1: Standalone Service

Deploy the Go backend as a separate service:

1. Build the Docker image:
```bash
docker build -t request-portal-plugin:latest .
```

2. Deploy using Kubernetes (see `k8s-deployment.yaml`)

3. Configure the service URL in your frontend

### Option 2: Backend Plugin

To integrate as a Backstage backend plugin:

1. Create a backend plugin structure:
```
plugins/request-portal-backend/
```

2. Copy the Go files to the backend plugin

3. Register the routes in your Backstage backend

## Configuration

### Required Environment Variables

- `REQUEST_PORTAL_GIT_REPO`: Git repository URL for storing requests
- `GIT_TOKEN`: Authentication token for Git operations

### Optional Environment Variables

- `REQUEST_PORTAL_GIT_BRANCH`: Git branch (default: `main`)
- `REQUEST_PORTAL_GIT_BASE_PATH`: Base path in repo (default: `requests`)
- `GITOPS_WEBHOOK_URL`: Webhook URL for GitOps triggers
- `AAP_API_URL`: Ansible Automation Platform API URL
- `OPENSHIFT_PIPELINES_API_URL`: OpenShift API URL

## Testing the Integration

1. Start the backend:
```bash
make run
# or
go run main.go git.go workflow.go
```

2. Start your Backstage app:
```bash
yarn dev
```

3. Navigate to `/request-portal` in your browser

4. Submit a test request

## Troubleshooting

### CORS Issues

If you encounter CORS errors, ensure:
- The backend CORS middleware is configured correctly
- The frontend API base URL matches the backend URL
- Both services are running on allowed origins

### Git Authentication

For Git operations, ensure:
- `GIT_TOKEN` is set with appropriate permissions
- The token has write access to the repository
- SSH keys are configured if using SSH URLs

### Workflow Triggers Not Working

Check:
- Environment variables are set correctly
- Workflow services are accessible from the backend
- Authentication tokens are valid
- Network connectivity between services
