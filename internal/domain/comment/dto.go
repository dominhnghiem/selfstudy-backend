package comment

type CreateReq struct {
	Text   string `json:"text" validate:"required,min=1"`
	UserID uint   `json:"user_id" validate:"required"`
	PostID uint   `json:"post_id" validate:"required"`
}

type UpdateReq struct {
	Text string `json:"text" validate:"omitempty,min=1"`
}

type CommentRes struct {
	ID     uint   `json:"id"`
	Text   string `json:"text"`
	UserID uint   `json:"user_id"`
	PostID uint   `json:"post_id"`
}

func toRes(c *Comment) CommentRes {
	return CommentRes{
		ID:     c.ID,
		Text:   c.Text,
		UserID: c.UserID,
		PostID: c.PostID,
	}
}
