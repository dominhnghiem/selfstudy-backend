package comment

type Service interface {
	Create(text string, userID, postID uint) (*Comment, error)
	Get(id uint) (*Comment, error)
	List() ([]Comment, error)
	Update(id uint, text string) (*Comment, error)
	Delete(id uint) error
}

type service struct{ repo Repository }

func NewService(r Repository) Service { return &service{repo: r} }

func (s *service) Create(text string, userID, postID uint) (*Comment, error) {
	c := &Comment{Text: text, UserID: userID, PostID: postID}
	return c, s.repo.Create(c)
}

func (s *service) Get(id uint) (*Comment, error) { return s.repo.FindByID(id) }

func (s *service) List() ([]Comment, error) { return s.repo.List() }

func (s *service) Update(id uint, text string) (*Comment, error) {
	c, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if text != "" {
		c.Text = text
	}
	return c, s.repo.Update(c)
}

func (s *service) Delete(id uint) error { return s.repo.Delete(id) }
