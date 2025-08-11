package category

type Service interface {
	Create(name string) (*Category, error)
	Get(id uint) (*Category, error)
	List() ([]Category, error)
	Update(id uint, name string) (*Category, error)
	Delete(id uint) error
}

type service struct{ repo Repository }
func NewService(r Repository) Service { return &service{repo: r} }

func (s *service) Create(name string) (*Category, error) {
	c := &Category{Name: name}
	return c, s.repo.Create(c)
}
func (s *service) Get(id uint) (*Category, error) { return s.repo.FindByID(id) }
func (s *service) List() ([]Category, error)       { return s.repo.List() }
func (s *service) Update(id uint, name string) (*Category, error) {
	c, err := s.repo.FindByID(id)
	if err != nil { return nil, err }
	if name != "" { c.Name = name }
	return c, s.repo.Update(c)
}
func (s *service) Delete(id uint) error { return s.repo.Delete(id) }
