package clients

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/metal-stack/metal-robot/pkg/config"

	"github.com/google/go-github/v93/github"

	"github.com/shurcooL/githubv4"
)

type Github struct {
	logger         *slog.Logger
	keyPath        string
	appID          int64
	installationID int64
	organizationID string
	owner          string

	installationClient *github.Client
	appClient          *github.Client

	itr *ghinstallation.Transport
}

func NewGithub(logger *slog.Logger, organizationID string, config *config.GithubClient) (*Github, error) {
	a := &Github{
		logger:         logger,
		keyPath:        config.PrivateKeyCertPath,
		appID:          config.AppID,
		organizationID: organizationID,
	}

	err := a.initClients()
	if err != nil {
		return nil, err
	}

	return a, nil
}

func (a *Github) initClients() error {
	atr, err := ghinstallation.NewAppsTransportKeyFromFile(http.DefaultTransport, a.appID, a.keyPath)
	if err != nil {
		return fmt.Errorf("error creating github app client %w", err)
	}

	c, err := github.NewClient(github.WithHTTPClient(&http.Client{Transport: atr}))
	if err != nil {
		return fmt.Errorf("error creating client: %w", err)
	}

	installation, _, err := c.Apps.GetOrganizationInstallation(context.TODO(), a.organizationID)
	if err != nil {
		return fmt.Errorf("error finding organization installation: %w", err)
	}

	a.owner = *installation.Account.Login

	a.installationID = installation.GetID()

	a.itr = ghinstallation.NewFromAppsTransport(atr, a.installationID)

	a.installationClient, err = github.NewClient(github.WithHTTPClient(&http.Client{Transport: a.itr}))
	if err != nil {
		return fmt.Errorf("error creating installation client: %w", err)
	}

	a.appClient, err = github.NewClient(github.WithHTTPClient(&http.Client{Transport: atr}))
	if err != nil {
		return fmt.Errorf("error creating app client: %w", err)
	}

	a.logger.Info("successfully initialized github app client", "organization-id", a.organizationID, "installation-id", a.installationID, "expected-events", installation.Events)

	return nil
}

func (a *Github) VCS() config.VCSType {
	return config.Github
}

func (a *Github) Organization() string {
	return a.organizationID
}

func (a *Github) GetV3Client() *github.Client {
	return a.installationClient
}

func (a *Github) GetV3AppClient() *github.Client {
	return a.appClient
}

func (a *Github) GetGraphQLClient() *githubv4.Client {
	return githubv4.NewClient(&http.Client{Transport: a.itr})
}

func (a *Github) GitToken(ctx context.Context) (string, error) {
	t, _, err := a.GetV3AppClient().Apps.CreateInstallationToken(ctx, a.installationID, &github.InstallationTokenOptions{})
	if err != nil {
		return "", fmt.Errorf("error creating installation token %w", err)
	}
	return t.GetToken(), nil
}

func (a *Github) Owner() string {
	return a.owner
}
