package user

import "errors"

type Service interface {
	Create(name, email string) (*User, error)
	Get(id uint) (*User, error)
	List() ([]User, error)
	Update(id uint, name, email string) (*User, error)
	Delete(id uint) error
}

type service struct{ repo Repository }

func NewService(r Repository) Service { return &service{repo: r} }

func (s *service) Create(name, email string) (*User, error) {
	if name == "" || email == "" {
		return nil, errors.New("name and email are required")
	}
	u := &User{Name: name, Email: email}
	return u, s.repo.Create(u)
}

func (s *service) Get(id uint) (*User, error) { return s.repo.FindByID(id) }

func (s *service) List() ([]User, error) { return s.repo.List() }

func (s *service) Update(id uint, name, email string) (*User, error) {
	u, err := s.repo.FindByID(id)
	if err != nil { return nil, err }
	if name != "" { u.Name = name }
	if email != "" { u.Email = email }
	return u, s.repo.Update(u)
}

func (s *service) Delete(id uint) error { return s.repo.Delete(id) }
