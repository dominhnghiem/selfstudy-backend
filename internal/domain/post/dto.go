package post

type CreateReq struct {
	Title      string `json:"title"      validate:"required,min=1,max=200"`
	Content    string `json:"content"    validate:"required"`
	UserID     uint   `json:"user_id"    validate:"required"`
	CategoryID uint   `json:"category_id" validate:"required"`
}

type UpdateReq struct {
	Title      string `json:"title"       validate:"omitempty,min=1,max=200"`
	Content    string `json:"content"     validate:"omitempty"`
	UserID     *uint  `json:"user_id"     validate:"omitempty"`
	CategoryID *uint  `json:"category_id" validate:"omitempty"`
}

type PostRes struct {
	ID         uint   `json:"id"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	UserID     uint   `json:"user_id"`
	CategoryID uint   `json:"category_id"`
}

func toRes(p *Post) PostRes {
	return PostRes{
		ID: p.ID, Title: p.Title, Content: p.Content,
		UserID: p.UserID, CategoryID: p.CategoryID,
	}
}
