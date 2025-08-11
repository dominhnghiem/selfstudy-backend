package post

type Post struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	Title      string `gorm:"type:varchar(200)" json:"title"`
	Content    string `json:"content"`
	UserID     uint   `json:"user_id"`
	CategoryID uint   `json:"category_id"`
}
