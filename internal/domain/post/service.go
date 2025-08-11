package post

type Service interface {
	Create(title, content string, userID, categoryID uint) (*Post, error)
	Get(id uint) (*Post, error)
	List() ([]Post, error)
	Update(id uint, title, content string, userID, categoryID *uint) (*Post, error)
	Delete(id uint) error
}

type service struct{ repo Repository }

func NewService(r Repository) Service { return &service{repo: r} }

func (s *service) Create(title, content string, userID, categoryID uint) (*Post, error) {
	p := &Post{Title: title, Content: content, UserID: userID, CategoryID: categoryID}
	return p, s.repo.Create(p)
}

func (s *service) Get(id uint) (*Post, error) { return s.repo.FindByID(id) }

func (s *service) List() ([]Post, error) { return s.repo.List() }

func (s *service) Update(id uint, title, content string, userID, categoryID *uint) (*Post, error) {
	p, err := s.repo.FindByID(id)
	if err != nil { return nil, err }
	if title != ""  { p.Title = title }
	if content != ""{ p.Content = content }
	if userID != nil { p.UserID = *userID }
	if categoryID != nil { p.CategoryID = *categoryID }
	return p, s.repo.Update(p)
}

func (s *service) Delete(id uint) error { return s.repo.Delete(id) }
