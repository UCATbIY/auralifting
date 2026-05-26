package authgrpc

import (
	"AuraLift/internal/models"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	sso "gitlab.com/synnfluxx/protos/sso/gen"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var (
	ErrUserExists       = errors.New("user already exists")
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrBadRequest       = errors.New("bad request")
	ErrInternal         = errors.New("internal error")
)

type Auth struct {
	Conn   *grpc.ClientConn
	client sso.AuthClient
	log    *slog.Logger
	appID  int64
}

func New(log *slog.Logger, grpcAddr string, appID int64) (*Auth, error) {
	var opts []grpc.DialOption

	if os.Getenv("ENV") == "local" {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	} else if os.Getenv("ENV") == "" {
		return nil, errors.New("env variable \"ENV\" is not set")
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials())) 
	}

	conn, err := grpc.NewClient(grpcAddr, opts...)
	if err != nil {
		return nil, err
	}

	return &Auth{
		Conn:   conn,
		client: sso.NewAuthClient(conn),
		log:    log,
		appID:  appID,
	}, nil
}

func (a *Auth) Register(ctx context.Context, email, username, password string) (int64, error) {
	res, err := a.client.Register(ctx, &sso.RegisterRequest{
		Username: username,
		Email:    email,
		Password: password,
		AppId:    a.appID,
	})

	if err != nil {
		return 0, a.mapError(err)
	}

	return res.GetUserId(), nil
}

func (a *Auth) Login(ctx context.Context, userIdentifier models.UserIdentifier, password string) (string, string, error) {
	var req sso.LoginRequest
	req.Password = password
	req.AppId = a.appID

	switch v := userIdentifier.(type) {
	case models.EmailIdentifier:
		req.Identifier = &sso.LoginRequest_Email{Email: string(v)}
	case models.UsernameIdentifier:
		req.Identifier = &sso.LoginRequest_Username{Username: string(v)}
	default:
		return "", "", ErrBadRequest
	}

	res, err := a.client.Login(ctx, &req)
	if err != nil {
		return "", "", a.mapError(err)
	}

	return res.GetAccessToken(), res.GetRefreshToken(), nil
}

func (a *Auth) Logout(ctx context.Context, refreshToken string) error {
	adminToken := os.Getenv("GRPC_ADMIN_TOKEN")
	if adminToken == "" {
		a.log.Error("GRPC_ADMIN_TOKEN is not set")
		return ErrInternal
	}
	ctx = metadata.AppendToOutgoingContext(ctx, "x-admin-token", adminToken)

	_, err := a.client.Logout(ctx, &sso.LogoutRequest{
		RefreshToken: refreshToken,
	})
	
	return a.mapError(err)
}

func (a *Auth) Refresh(ctx context.Context, refreshToken string) (string, error) {
	res, err := a.client.RefreshAccessToken(ctx, &sso.RefreshTokenRequest{
		RefreshToken: refreshToken,
	})

	if err != nil {
		return "", a.mapError(err)
	}

	return res.GetNewToken(), nil
}

func (a *Auth) UpdateRefreshToken(ctx context.Context, oldRefresh string) (string, error) {
	adminToken := os.Getenv("GRPC_ADMIN_TOKEN")
	if adminToken == "" {
		a.log.Error("GRPC_ADMIN_TOKEN is not set")
		return "", ErrInternal
	}

	ctx = metadata.AppendToOutgoingContext(ctx, "x-admin-token", adminToken)
	res, err := a.client.UpdateRefreshToken(ctx, &sso.UpdateRefreshTokenRequst{
		RefreshToken: oldRefresh,
	})
	if err != nil {
		return "", a.mapError(err)
	}

	return res.GetRefreshToken(), nil
}

func (a *Auth) mapError(err error) error {
	if err == nil {
		return nil
	}

	st, ok := status.FromError(err)
	if !ok {
		return err
	}

	switch st.Code() {
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %w", ErrBadRequest, err)
	case codes.NotFound:
		return fmt.Errorf("%w: %w", ErrUserNotFound, err)
	case codes.AlreadyExists:
		return fmt.Errorf("%w: %w", ErrUserExists, err)
	case codes.Unauthenticated:
		return fmt.Errorf("%w: %w", ErrInvalidCredentials, err)
	case codes.Internal:
		return ErrInternal
	default:
		a.log.Error("unexpected gRPC error", "code", st.Code(), "message", st.Message())
		return err
	}
}

func (a *Auth) DeleteUser(ctx context.Context, userIdentifier models.UserIdentifier) error {
	adminToken := os.Getenv("GRPC_ADMIN_TOKEN")
	if adminToken == "" {
		a.log.Error("GRPC_ADMIN_TOKEN is not set")
		return ErrInternal
	}
	ctx = metadata.AppendToOutgoingContext(ctx, "x-admin-token", adminToken)

	var req sso.DeleteUserRequest
	
	switch v := userIdentifier.(type) {
	case models.EmailIdentifier:
		req.Identifier = &sso.DeleteUserRequest_Email{Email: string(v)}
	case models.UsernameIdentifier:
		req.Identifier = &sso.DeleteUserRequest_Username{Username: string(v)}
	default:
		return ErrBadRequest
	}
	
	_, err := a.client.DeleteUser(ctx, &req)
	if err != nil {
		return a.mapError(err)
	}

	return nil
}

func (a *Auth) Close() error {
	return a.Conn.Close()
}