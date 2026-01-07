package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
	gitHttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	gopkg "gopkg.in/yaml.v3"
)

type GitService struct {
	repoURL   string
	branch    string
	basePath  string
	localPath string
}

func NewGitService() *GitService {
	repoURL := os.Getenv("REQUEST_PORTAL_GIT_REPO")
	if repoURL == "" {
		repoURL = "file:///tmp/request-portal-repo"
	}

	branch := os.Getenv("REQUEST_PORTAL_GIT_BRANCH")
	if branch == "" {
		branch = "main"
	}

	basePath := os.Getenv("REQUEST_PORTAL_GIT_BASE_PATH")
	if basePath == "" {
		basePath = "requests"
	}

	localPath := os.Getenv("REQUEST_PORTAL_GIT_LOCAL_PATH")
	if localPath == "" {
		localPath = "/tmp/request-portal-repo"
	}

	return &GitService{
		repoURL:   repoURL,
		branch:    branch,
		basePath:  basePath,
		localPath: localPath,
	}
}

func (gs *GitService) CommitRequest(form *RequestForm) (string, error) {
	// Clone or open repository
	repo, err := gs.getOrCloneRepo()
	if err != nil {
		return "", fmt.Errorf("failed to get repository: %w", err)
	}

	// Get worktree
	worktree, err := repo.Worktree()
	if err != nil {
		return "", fmt.Errorf("failed to get worktree: %w", err)
	}

	// Ensure base directory exists
	requestDir := filepath.Join(gs.localPath, gs.basePath, form.ID)
	if err := os.MkdirAll(requestDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Write request data as YAML
	requestFile := filepath.Join(requestDir, "request.yaml")
	file, err := os.Create(requestFile)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := gopkg.NewEncoder(file)
	encoder.SetIndent(2)
	if err := encoder.Encode(form); err != nil {
		return "", fmt.Errorf("failed to encode YAML: %w", err)
	}

	// Stage the file
	relativePath := filepath.Join(gs.basePath, form.ID, "request.yaml")
	if _, err := worktree.Add(relativePath); err != nil {
		return "", fmt.Errorf("failed to stage file: %w", err)
	}

	// Commit
	commitMessage := fmt.Sprintf("Add request: %s\n\nRequestor: %s\nWorkflow: %s", 
		form.Title, form.Requestor, form.WorkflowType)
	
	commit, err := worktree.Commit(commitMessage, &git.CommitOptions{
		Author: &object.Signature{
			Name:  form.Requestor,
			Email: fmt.Sprintf("%s@example.com", form.Requestor),
			When:  time.Now(),
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to commit: %w", err)
	}

	// Push if remote is configured
	if err := gs.pushChanges(repo); err != nil {
		log.Printf("Warning: Failed to push changes: %v", err)
		// Continue even if push fails - commit is still successful
	}

	return commit.String(), nil
}

func (gs *GitService) GetRequest(requestID string) (*RequestForm, error) {
	_, err := gs.getOrCloneRepo()
	if err != nil {
		return nil, fmt.Errorf("failed to get repository: %w", err)
	}

	requestFile := filepath.Join(gs.localPath, gs.basePath, requestID, "request.yaml")
	
	var form RequestForm
	data, err := os.ReadFile(requestFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read request file: %w", err)
	}

	if err := gopkg.Unmarshal(data, &form); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	return &form, nil
}

func (gs *GitService) getOrCloneRepo() (*git.Repository, error) {
	// Check if local path exists and is a git repo
	if _, err := os.Stat(filepath.Join(gs.localPath, ".git")); err == nil {
		return git.PlainOpen(gs.localPath)
	}

	// Clone repository
	repo, err := git.PlainClone(gs.localPath, false, &git.CloneOptions{
		URL:           gs.repoURL,
		ReferenceName: gs.getBranchRef(),
		SingleBranch:  true,
		Depth:         1,
	})
	if err != nil {
		// If clone fails, try to initialize a new repo
		if err := os.MkdirAll(gs.localPath, 0755); err != nil {
			return nil, err
		}
		repo, err = git.PlainInit(gs.localPath, false)
		if err != nil {
			return nil, err
		}
		
		// Configure remote if URL is provided
		if gs.repoURL != "" && gs.repoURL != "file:///tmp/request-portal-repo" {
			_, err = repo.CreateRemote(&config.RemoteConfig{
				Name: "origin",
				URLs: []string{gs.repoURL},
			})
			if err != nil {
				return nil, err
			}
		}
	}

	return repo, nil
}

func (gs *GitService) getBranchRef() plumbing.ReferenceName {
	return plumbing.ReferenceName(fmt.Sprintf("refs/heads/%s", gs.branch))
}

func (gs *GitService) pushChanges(repo *git.Repository) error {
	remote, err := repo.Remote("origin")
	if err != nil {
		// No remote configured, skip push
		return nil
	}

	auth := gs.getAuth()
	if auth == nil {
		// No auth configured, skip push
		return nil
	}

	return remote.Push(&git.PushOptions{
		RefSpecs: []config.RefSpec{
			config.RefSpec(fmt.Sprintf("refs/heads/%s:refs/heads/%s", gs.branch, gs.branch)),
		},
		Auth: auth,
	})
}

func (gs *GitService) getAuth() transport.AuthMethod {
	// Support for SSH keys, tokens, etc.
	// This is a placeholder - implement based on your auth method
	token := os.Getenv("GIT_TOKEN")
	if token != "" {
		return &gitHttp.BasicAuth{
			Username: "token",
			Password: token,
		}
	}
	return nil
}
