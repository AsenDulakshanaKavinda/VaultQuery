package services

import (
	"context"
)


type HealthService interface {
    CheckHealth(ctx context.Context) error
    CheckReadiness(ctx context.Context) error
}