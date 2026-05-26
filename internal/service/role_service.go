package service

import (
	"go-web-demo/internal/model"
	"go-web-demo/internal/repository"
)

type RoleService struct {
	repo *repository.RoleRepository
}

func NewRoleService(repo *repository.RoleRepository) *RoleService {
	return &RoleService{repo: repo}
}

type CreateRoleRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Permissions []model.RolePermission `json:"permissions"`
}

type UpdateRoleRequest struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Permissions []model.RolePermission `json:"permissions"`
}

func (s *RoleService) Create(req *CreateRoleRequest) error {
	role := &model.Role{
		Name:        req.Name,
		Description: req.Description,
		Permissions: req.Permissions,
	}
	return s.repo.Create(role)
}

func (s *RoleService) GetByID(id uint) (*model.Role, error) {
	return s.repo.GetByID(id)
}

func (s *RoleService) Update(id uint, req *UpdateRoleRequest) error {
	role, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	role.Name = req.Name
	role.Description = req.Description
	role.Permissions = req.Permissions
	return s.repo.Update(role)
}

func (s *RoleService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *RoleService) List(page, pageSize int) ([]model.Role, int64, error) {
	return s.repo.List(page, pageSize)
}
