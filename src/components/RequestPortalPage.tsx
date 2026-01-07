import React, { useState } from 'react';
import {
  Page,
  Header,
  Content,
  ContentHeader,
  SupportButton,
  InfoCard,
  Progress,
  ResponseErrorPanel,
} from '@backstage/core-components';
import {
  Box,
  Button,
  Card,
  CardContent,
  FormControl,
  InputLabel,
  MenuItem,
  Select,
  TextField,
  Typography,
  Grid,
  Alert,
} from '@material-ui/core';
import { useApi } from '@backstage/core-plugin-api';

const API_BASE_URL = process.env.REACT_APP_API_BASE_URL || 'http://localhost:8080/api/request-portal';

interface RequestFormData {
  title: string;
  description: string;
  requestor: string;
  workflowType: 'gitops' | 'aap' | 'openshift-pipelines';
  metadata: Record<string, any>;
}

export const RequestPortalPage = () => {
  const [formData, setFormData] = useState<RequestFormData>({
    title: '',
    description: '',
    requestor: '',
    workflowType: 'gitops',
    metadata: {},
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<{ requestId: string; commitHash?: string } | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setSuccess(null);

    try {
      const response = await fetch(`${API_BASE_URL}/submit`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(formData),
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({ message: 'Unknown error' }));
        throw new Error(errorData.message || `HTTP ${response.status}`);
      }

      const result = await response.json();
      setSuccess({
        requestId: result.requestId,
        commitHash: result.gitCommit,
      });
      
      // Reset form
      setFormData({
        title: '',
        description: '',
        requestor: '',
        workflowType: 'gitops',
        metadata: {},
      });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to submit request');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Page themeId="tool">
      <Header
        title="Request Portal"
        subtitle="Submit requests that trigger GitOps, AAP, or OpenShift Pipelines workflows"
      />
      <Content>
        <ContentHeader title="Submit a Request">
          <SupportButton>
            Use this portal to submit requests that will be committed to git and trigger automated workflows.
          </SupportButton>
        </ContentHeader>
        
        <Grid container spacing={3}>
          <Grid item xs={12} md={8}>
            <Card>
              <CardContent>
                <form onSubmit={handleSubmit}>
                  <Box display="flex" flexDirection="column" gap={3}>
                    <TextField
                      label="Title"
                      required
                      fullWidth
                      value={formData.title}
                      onChange={(e) => setFormData({ ...formData, title: e.target.value })}
                      placeholder="Brief title for your request"
                    />

                    <TextField
                      label="Description"
                      required
                      fullWidth
                      multiline
                      rows={4}
                      value={formData.description}
                      onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                      placeholder="Detailed description of your request"
                    />

                    <TextField
                      label="Requestor"
                      required
                      fullWidth
                      value={formData.requestor}
                      onChange={(e) => setFormData({ ...formData, requestor: e.target.value })}
                      placeholder="Your name or username"
                    />

                    <FormControl fullWidth required>
                      <InputLabel>Workflow Type</InputLabel>
                      <Select
                        value={formData.workflowType}
                        onChange={(e) => setFormData({ 
                          ...formData, 
                          workflowType: e.target.value as RequestFormData['workflowType']
                        })}
                      >
                        <MenuItem value="gitops">GitOps Workflow</MenuItem>
                        <MenuItem value="aap">Ansible Automation Platform</MenuItem>
                        <MenuItem value="openshift-pipelines">OpenShift Pipelines</MenuItem>
                      </Select>
                    </FormControl>

                    {error && (
                      <Alert severity="error">{error}</Alert>
                    )}

                    {success && (
                      <Alert severity="success">
                        Request submitted successfully! 
                        <br />
                        Request ID: {success.requestId}
                        {success.commitHash && (
                          <>
                            <br />
                            Git Commit: {success.commitHash}
                          </>
                        )}
                      </Alert>
                    )}

                    <Button
                      type="submit"
                      variant="contained"
                      color="primary"
                      disabled={loading}
                      fullWidth
                    >
                      {loading ? 'Submitting...' : 'Submit Request'}
                    </Button>
                  </Box>
                </form>
              </CardContent>
            </Card>
          </Grid>

          <Grid item xs={12} md={4}>
            <InfoCard title="About Request Portal">
              <Typography variant="body2" paragraph>
                This portal allows you to submit requests that will:
              </Typography>
              <Typography variant="body2" component="ul">
                <li>Be committed to a Git repository</li>
                <li>Trigger automated workflows based on your selection</li>
                <li>Track the request through its lifecycle</li>
              </Typography>
              <Typography variant="body2" paragraph style={{ marginTop: '1rem' }}>
                <strong>Workflow Types:</strong>
              </Typography>
              <Typography variant="body2" component="ul">
                <li><strong>GitOps:</strong> Triggers a GitOps workflow via webhook</li>
                <li><strong>AAP:</strong> Launches an Ansible Automation Platform job</li>
                <li><strong>OpenShift Pipelines:</strong> Creates a Tekton PipelineRun</li>
              </Typography>
            </InfoCard>
          </Grid>
        </Grid>
      </Content>
    </Page>
  );
};
