package user

import (
	"e-com/internal/utilities"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserService interface {
	Register(req *RegisterRequest) error
	GetByEmail(email string) (*User, error)
	Login(req *LoginRequest) (*LoginResponse,error)
}

type Service struct {
	repo RepositoryInterface
}

func NewUserService(db *gorm.DB) UserService {
	return &Service{
		repo: NewRepository(db),
	}
}

func (s *Service) Register(req *RegisterRequest) error {
	if utilities.IsEmpty(&req.Email) {
		return fmt.Errorf("Email is required")
	}

	if utilities.IsEmpty(&req.Password) {
		return fmt.Errorf("Password is required")
	}

	if utilities.IsEmpty(&req.Email) {
		return fmt.Errorf("Name is required")
	}

	req.Password = utilities.EncryptPassword(req.Password)

	if err := s.repo.CreateUser(&User{
		Id:       uuid.New(),
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		IsSales:  req.IsSales,
		IsAdmin:  req.IsAdmin,
	}); err != nil {
		return err
	}

	return nil
}

func (s *Service) GetByEmail(email string) (*User, error) {
	return s.repo.FindByEmail(email)
}

func (s *Service) Login(req *LoginRequest) (*LoginResponse,error) {
	req.Password = utilities.EncryptPassword(req.Password)
	user,err := s.repo.Login(*req)
	if err != nil {
		return nil,fmt.Errorf("User not found")
	}
	if user == nil{
		return nil,fmt.Errorf("User not found")
	}
	token, _ := utilities.GenerateToken(user.Id)
	refreshToken, _ := utilities.GenerateToken(user.Id)
	return &LoginResponse{Id: user.Id,Email: user.Email,Name: user.Name,Token: token,RefreshToken: refreshToken},nil
}
