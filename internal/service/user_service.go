package service

import (
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/emms-org/emms-server/internal/model"
	"github.com/emms-org/emms-server/internal/repository"
	jwtpkg "github.com/emms-org/emms-server/pkg/jwt"
)

var (
	ErrUserExists       = errors.New("user already exists")
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidPassword  = errors.New("invalid password")
	ErrInvalidToken     = errors.New("invalid token")
)

type UserService struct {
	repo       *repository.UserRepository
	jwtManager *jwtpkg.JWTManager
}

func NewUserService(repo *repository.UserRepository, jwtManager *jwtpkg.JWTManager) *UserService {
	return &UserService{
		repo:       repo,
		jwtManager: jwtManager,
	}
}

type RegisterReq struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=128"`
	Phone    string `json:"phone" binding:"omitempty"`
	Email    string `json:"email" binding:"omitempty"`
	Nickname string `json:"nickname" binding:"omitempty"`
}

type RegisterResp struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Token    string `json:"token"`
}

func (s *UserService) Register(req *RegisterReq) (*RegisterResp, error) {
	// check if username exists
	existing, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrUserExists
	}

	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Phone:    req.Phone,
		Email:    req.Email,
		Nickname: req.Nickname,
		Role:     "user",
		Status:   1,
	}
	if user.Nickname == "" {
		user.Nickname = user.Username
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	// generate token
	token, err := s.jwtManager.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return nil, err
	}

	return &RegisterResp{
		UserID:   user.ID,
		Username: user.Username,
		Token:    token,
	}, nil
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResp struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Role     string `json:"role"`
	Token    string `json:"token"`
}

func (s *UserService) Login(req *LoginReq) (*LoginResp, error) {
	user, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	if user.Status != 1 {
		return nil, errors.New("user is disabled")
	}

	// verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidPassword
	}

	// generate token
	token, err := s.jwtManager.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return nil, err
	}

	// update last login
	now := time.Now()
	_ = s.repo.UpdateFields(user.ID, map[string]interface{}{
		"last_login": now,
	})

	return &LoginResp{
		UserID:   user.ID,
		Username: user.Username,
		Nickname: user.Nickname,
		Role:     user.Role,
		Token:    token,
	}, nil
}

type ProfileResp struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	Avatar    string    `json:"avatar"`
	Gender    int8      `json:"gender"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *UserService) GetProfile(userID uint) (*ProfileResp, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	return &ProfileResp{
		ID:        user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Phone:     user.Phone,
		Email:     user.Email,
		Avatar:    user.Avatar,
		Gender:    user.Gender,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}, nil
}

type UpdateProfileReq struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Gender   int8   `json:"gender"`
	Email    string `json:"email"`
}

func (s *UserService) UpdateProfile(userID uint, req *UpdateProfileReq) error {
	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}
	if req.Gender != 0 {
		updates["gender"] = req.Gender
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if len(updates) == 0 {
		return nil
	}
	return s.repo.UpdateFields(userID, updates)
}
