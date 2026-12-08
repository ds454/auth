package grpcauth

import (
	"context"

	genauth "github.com/ds454/auth/src/generated/ds454/locomotive/auth/v0"
	"github.com/ds454/auth/src/log"
)

func (s *AuthServer) AuthDeleteUser(ctx context.Context, req *genauth.AuthDeleteUserRequest) (*genauth.AuthDeleteUserResponse, error) {
	log.Debug("Received AuthDeleteUser request")

	if problem := purgeUser(ctx, s, req.GetUserUuid()); problem != nil {
		return &genauth.AuthDeleteUserResponse{
			Problem: problem,
		}, nil
	}

	return &genauth.AuthDeleteUserResponse{}, nil
}
