package service

import (
	"errors"
	"go-web-demo/internal/model"
	"go-web-demo/internal/repository"
	jwtpkg "go-web-demo/pkg/jwt"
	"go-web-demo/pkg/utils"
)

type UserService struct {
	repo    *repository.UserRepository
	jwtUtil *jwtpkg.JWTUtil
}

func NewUserService(repo *repository.UserRepository, jwtUtil *jwtpkg.JWTUtil) *UserService {
	return &UserService{repo: repo, jwtUtil: jwtUtil}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	RoleID   uint   `json:"role_id"`
}

type UpdateUserRequest struct {
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Avatar   string `json:"avatar"`
	RoleID   uint   `json:"role_id"`
	Status   int    `json:"status"`
}

func (s *UserService) Login(req *LoginRequest) (string, error) {
	user, err := s.repo.GetByUsername(req.Username)
	if err != nil {
		return "", errors.New("用户名或密码错误")
	}
	if !utils.CheckPassword(req.Password, user.Password) {
		return "", errors.New("用户名或密码错误")
	}
	if user.Status == 0 {
		return "", errors.New("账号已被禁用")
	}
	token, err := s.jwtUtil.GenerateToken(user.ID, user.Username, user.RoleID)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *UserService) Register(req *RegisterRequest) error {
	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		return err
	}
	user := &model.User{
		Username: req.Username,
		Password: hashed,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		RoleID:   req.RoleID,
		Status:   1,
	}
	return s.repo.Create(user)
}

func (s *UserService) GetByID(id uint) (*model.User, error) {
	return s.repo.GetByID(id)
}

func (s *UserService) Update(id uint, req *UpdateUserRequest) error {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	user.Nickname = req.Nickname
	user.Email = req.Email
	user.Phone = req.Phone
	user.Avatar = req.Avatar
	if req.RoleID > 0 {
		user.RoleID = req.RoleID
	}
	if req.Status == 0 || req.Status == 1 {
		user.Status = req.Status
	}
	return s.repo.Update(user)
}

func (s *UserService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *UserService) List(page, pageSize int) ([]model.User, int64, error) {
	return s.repo.List(page, pageSize)
}
