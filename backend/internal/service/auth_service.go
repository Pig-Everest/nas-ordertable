package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/nas-ordertable/backend/internal/config"
	"github.com/nas-ordertable/backend/internal/model"
	"github.com/nas-ordertable/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	cfg *config.Config
}

func NewAuthService(cfg *config.Config) *AuthService {
	return &AuthService{cfg: cfg}
}

func (s *AuthService) Register(req *model.RegisterRequest) (*model.User, error) {
	// Check if username exists
	existing, err := repository.GetUserByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("username already exists")
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := model.NowMs()
	user := &model.User{
		ID:           uuid.New().String(),
		Username:     req.Username,
		PasswordHash: string(hash),
		DisplayName:  req.DisplayName,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := repository.CreateUser(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) Login(req *model.LoginRequest) (*model.LoginResponse, error) {
	user, err := repository.GetUserByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("invalid username or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid username or password")
	}

	tokens, err := s.generateTokens(user.ID)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresIn:    s.cfg.JWTAccessExpiry(),
		User:         user,
	}, nil
}

func (s *AuthService) RefreshToken(refreshToken string) (*model.AuthTokens, error) {
	tokenID, tokenHash := hashToken(refreshToken)

	userID, storedHash, expiresAt, err := repository.GetRefreshToken(tokenID)
	if err != nil {
		return nil, err
	}
	if storedHash == "" {
		return nil, errors.New("invalid refresh token")
	}
	if time.Now().UnixMilli() > expiresAt {
		repository.DeleteRefreshToken(tokenID)
		return nil, errors.New("refresh token expired")
	}
	if storedHash != tokenHash {
		return nil, errors.New("invalid refresh token")
	}

	// Delete old token (rotation)
	repository.DeleteRefreshToken(tokenID)

	return s.generateTokens(userID)
}

func (s *AuthService) Logout(refreshToken string) error {
	tokenID, _ := hashToken(refreshToken)
	return repository.DeleteRefreshToken(tokenID)
}

func (s *AuthService) GetUser(userID string) (*model.User, error) {
	return repository.GetUserByID(userID)
}

func (s *AuthService) generateTokens(userID string) (*model.AuthTokens, error) {
	// Access token
	accessExpiry := time.Duration(s.cfg.JWTAccessExpiry()) * time.Second
	accessClaims := jwt.MapClaims{
		"sub": userID,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(accessExpiry).Unix(),
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return nil, err
	}

	// Refresh token
	refreshBytes := make([]byte, 32)
	rand.Read(refreshBytes)
	refreshToken := hex.EncodeToString(refreshBytes)
	tokenID, tokenHash := hashToken(refreshToken)

	refreshExpiry := time.Now().Add(time.Duration(s.cfg.JWTRefreshExpiry()) * time.Second)
	if err := repository.SaveRefreshToken(tokenID, userID, tokenHash, refreshExpiry.UnixMilli()); err != nil {
		return nil, err
	}

	return &model.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    s.cfg.JWTAccessExpiry(),
	}, nil
}

func (s *AuthService) ValidateToken(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return "", errors.New("invalid or expired token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("invalid token claims")
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return "", errors.New("invalid token subject")
	}

	return userID, nil
}

func hashToken(token string) (id, hash string) {
	h := sha256.Sum256([]byte(token))
	hexHash := hex.EncodeToString(h[:])
	// First 8 bytes as ID, full as hash
	return hexHash[:16], hexHash
}
