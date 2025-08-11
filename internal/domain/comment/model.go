package comment

type Comment struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	Text   string `json:"text"`
	UserID uint   `json:"user_id"`
	PostID uint   `json:"post_id"`
}
