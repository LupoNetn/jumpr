package deploy

import (
	"context"
	"fmt"

	"github.com/luponetn/jumpr/internal/config"
	"github.com/luponetn/jumpr/internal/db/sqlc"
)

type Service interface {
	CreateDeployment(ctx context.Context, userID, appID string, req CreateDeploymentRequest) (Deployment, error)
}

type service struct {
	queries *sqlc.Queries
	config  *config.Config
}

func New(queries *sqlc.Queries, cfg *config.Config) Service {
	return &service{
		queries: queries,
		config:  cfg,
	}
}

func (s *service) CreateDeployment(ctx context.Context, userID, appID string, req CreateDeploymentRequest) (Deployment, error) {
	ownerUUID, err := parseUUID(userID)
	if err != nil {
		return Deployment{}, err
	}
	appUUID, err := parseUUID(appID)
	if err != nil {
		return Deployment{}, err
	}

	app, err := s.queries.GetAppByIDAndOwner(ctx, sqlc.GetAppByIDAndOwnerParams{
		ID:      appUUID,
		OwnerID: ownerUUID,
	})
	if isNoRows(err) {
		return Deployment{}, ErrAppNotFound
	}
	if err != nil {
		return Deployment{}, fmt.Errorf("load app: %w", err)
	}

	if _, err := s.queries.GetActiveDeploymentByApp(ctx, app.ID); err == nil {
		return Deployment{}, ErrActiveDeployment
	} else if !isNoRows(err) {
		return Deployment{}, fmt.Errorf("check active deployment: %w", err)
	}

	deployID, err := newUUID()
	if err != nil {
		return Deployment{}, fmt.Errorf("generate deployment id: %w", err)
	}

	row, err := s.queries.CreateDeployment(ctx, sqlc.CreateDeploymentParams{
		ID:             deployID,
		AppID:          app.ID,
		TriggeredBy:    ownerUUID,
		Trigger:        "manual",
		GitBranch:      app.GitBranch,
		BuildCommand:   app.BuildCommand,
		StartCommand:   app.StartCommand,
		RootDir:        app.RootDir,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		if uniqueConstraint(err) == "one_active_deployment_per_app" {
			return Deployment{}, ErrActiveDeployment
		}
		return Deployment{}, fmt.Errorf("create deployment: %w", err)
	}

	if _, err := s.queries.SetAppStatus(ctx, sqlc.SetAppStatusParams{
		ID:     app.ID,
		Status: "building",
	}); err != nil {
		return Deployment{}, fmt.Errorf("update app status: %w", err)
	}

	return deploymentDTO(row), nil
}
